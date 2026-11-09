package reconcile

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lightninglabs/lightning-terminal/accounts"
	"github.com/lightninglabs/lightning-terminal/firewalldb"
	litmac "github.com/lightninglabs/lightning-terminal/macaroons"
	"github.com/lightninglabs/lightning-terminal/session"
	"github.com/lightningnetwork/lnd/lnrpc"
	"google.golang.org/grpc"
)

const (
	// SubsystemAccounts is the name of the accounts subsystem.
	SubsystemAccounts = "accounts"

	// SubsystemSessions is the name of the sessions subsystem.
	SubsystemSessions = "sessions"

	// SubsystemMacaroons is the name of the macaroons subsystem, which
	// covers the super macaroon root keys stored in lnd.
	SubsystemMacaroons = "macaroons"

	// SubsystemFirewall is the name of the firewall subsystem.
	SubsystemFirewall = "firewall"
)

// AllSubsystems lists all the subsystems that can be reconciled, in the order
// in which they are checked.
var AllSubsystems = []string{
	SubsystemAccounts, SubsystemSessions, SubsystemMacaroons,
	SubsystemFirewall,
}

const (
	// KindRootKeyMissing is the kind of finding for a session or an
	// account whose macaroon root key no longer exists in lnd.
	KindRootKeyMissing = "root_key_missing"

	// KindInvoiceIndexAhead is the kind of finding for stored invoice
	// indexes of the accounts service that are higher than lnd's latest
	// invoice index.
	KindInvoiceIndexAhead = "invoice_index_ahead"

	// KindStaleRootKey is the kind of finding for a super macaroon root key
	// in lnd that only belongs to revoked or expired sessions.
	KindStaleRootKey = "stale_root_key"

	// KindUnknownRootKey is the kind of finding for a super macaroon root
	// key in lnd that doesn't belong to any session or account known to
	// litd.
	KindUnknownRootKey = "unknown_root_key"

	// KindStalePendingActions is the kind of finding for firewall actions
	// that were left in the init state by a previous litd run.
	KindStalePendingActions = "stale_pending_actions"
)

// StaleActionReason is the error reason set on the stale pending firewall
// actions when they are repaired.
const StaleActionReason = "reconciled: litd was restarted before a " +
	"response was received"

// internalSuperMacRootKeyID is the root key ID of litd's internal super
// macaroon, which is never reported.
var internalSuperMacRootKeyID = litmac.NewSuperMacaroonRootKeyID([4]byte{})

// LndClient is the subset of lnd's Lightning RPC client that the reconciler
// needs.
type LndClient interface {
	// ListMacaroonIDs returns all the macaroon root key IDs in use.
	ListMacaroonIDs(ctx context.Context,
		in *lnrpc.ListMacaroonIDsRequest,
		opts ...grpc.CallOption) (*lnrpc.ListMacaroonIDsResponse, error)

	// DeleteMacaroonID deletes the given macaroon root key ID.
	DeleteMacaroonID(ctx context.Context,
		in *lnrpc.DeleteMacaroonIDRequest,
		opts ...grpc.CallOption) (*lnrpc.DeleteMacaroonIDResponse,
		error)

	// ListInvoices returns a list of invoices.
	ListInvoices(ctx context.Context, in *lnrpc.ListInvoiceRequest,
		opts ...grpc.CallOption) (*lnrpc.ListInvoiceResponse, error)
}

// SessionStore is the subset of the session store that the reconciler needs.
type SessionStore interface {
	// ListAllSessions returns all sessions currently known to the store.
	ListAllSessions(ctx context.Context) ([]*session.Session, error)
}

// AccountStore is the subset of the accounts store that the reconciler needs.
type AccountStore interface {
	// Accounts returns all accounts from the store.
	Accounts(ctx context.Context) ([]*accounts.OffChainBalanceAccount,
		error)

	// LastIndexes returns the last invoice add and settle index or
	// accounts.ErrNoInvoiceIndexKnown if no indexes are known yet.
	LastIndexes(ctx context.Context) (uint64, uint64, error)
}

// ActionStore is the subset of the SQL firewall actions store that the
// reconciler needs.
type ActionStore interface {
	// ListActions returns a list of actions that match the given options.
	ListActions(ctx context.Context, query *firewalldb.ListActionsQuery,
		options ...firewalldb.ListActionOption) ([]*firewalldb.Action,
		uint64, uint64, error)

	// FailStaleActions moves all the actions that are in the init state
	// and were created before the given time to the error state.
	FailStaleActions(ctx context.Context, createdBefore time.Time,
		reason string) (uint64, error)
}

// Config holds the dependencies of the Reconciler.
type Config struct {
	// Lnd is the connection to lnd.
	Lnd LndClient

	// Sessions is the session store.
	Sessions SessionStore

	// Accounts is the accounts store.
	Accounts AccountStore

	// Actions is the firewall actions store.
	Actions ActionStore

	// RevokeSession revokes the given session, in the same way as the
	// RevokeSession RPC does.
	RevokeSession func(ctx context.Context, sess *session.Session) error

	// StartTime is the time at which the current litd process started.
	// Firewall actions that are still in the init state and were created
	// before this time will never be completed.
	StartTime time.Time
}

// Finding describes a single piece of litd state that is out of sync with lnd.
type Finding struct {
	// Subsystem is the subsystem the finding belongs to.
	Subsystem string

	// Kind is the kind of the finding.
	Kind string

	// ID identifies the affected object, e.g. a session's local public
	// key, an account ID or a root key ID. It is empty for findings that
	// cover multiple objects.
	ID string

	// Description is a human-readable description of the finding.
	Description string

	// Count is the number of affected objects for findings that cover
	// multiple objects.
	Count uint64

	// Repairable is true if the finding is repaired when the reconciler
	// is run with apply set.
	Repairable bool

	// Repaired is true if the finding was repaired.
	Repaired bool

	// RepairErr is set if repairing the finding failed.
	RepairErr string

	// repair repairs the finding. It is nil if the finding is not
	// repairable.
	repair func(ctx context.Context) error
}

// Reconciler finds, and optionally repairs, litd state that is out of sync
// with the state of the connected lnd node.
type Reconciler struct {
	cfg *Config

	// mu makes sure that only one reconciliation runs at a time.
	mu sync.Mutex
}

// New creates a new Reconciler.
func New(cfg *Config) *Reconciler {
	return &Reconciler{cfg: cfg}
}

// ParseSubsystems validates the given subsystem names and returns them in the
// canonical order without duplicates. If no subsystems are given, all
// subsystems are returned.
func ParseSubsystems(names []string) ([]string, error) {
	if len(names) == 0 {
		return AllSubsystems, nil
	}

	selected := make(map[string]bool, len(names))
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))

		var known bool
		for _, s := range AllSubsystems {
			if s == name {
				known = true
				break
			}
		}
		if !known {
			return nil, fmt.Errorf("unknown subsystem %q, valid "+
				"subsystems are: %s", name,
				strings.Join(AllSubsystems, ", "))
		}

		selected[name] = true
	}

	var subsystems []string
	for _, s := range AllSubsystems {
		if selected[s] {
			subsystems = append(subsystems, s)
		}
	}

	return subsystems, nil
}

// Reconcile checks the given subsystems for state that is out of sync with
// lnd and returns what it found. If apply is set, all repairable findings are
// repaired. A failing repair doesn't stop the other repairs, but is reported
// in the finding's RepairErr.
func (r *Reconciler) Reconcile(ctx context.Context, subsystems []string,
	apply bool) ([]*Finding, error) {

	subsystems, err := ParseSubsystems(subsystems)
	if err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	state, err := r.fetchState(ctx, subsystems)
	if err != nil {
		return nil, err
	}

	var findings []*Finding
	for _, subsystem := range subsystems {
		var (
			subFindings []*Finding
			err         error
		)
		switch subsystem {
		case SubsystemAccounts:
			subFindings, err = r.checkAccounts(ctx, state)

		case SubsystemSessions:
			subFindings = r.checkSessions(state)

		case SubsystemMacaroons:
			subFindings = r.checkMacaroons(state)

		case SubsystemFirewall:
			subFindings, err = r.checkFirewall(ctx)
		}
		if err != nil {
			return nil, fmt.Errorf("error checking %s: %w",
				subsystem, err)
		}

		findings = append(findings, subFindings...)
	}

	if !apply {
		return findings, nil
	}

	for _, f := range findings {
		if f.repair == nil {
			continue
		}

		if err := f.repair(ctx); err != nil {
			log.Errorf("Unable to repair %s finding %s %s: %v",
				f.Subsystem, f.Kind, f.ID, err)

			f.RepairErr = err.Error()

			continue
		}

		log.Infof("Repaired %s finding %s %s", f.Subsystem, f.Kind,
			f.ID)

		f.Repaired = true
	}

	return findings, nil
}

// state holds the state fetched from litd's stores and lnd that is shared
// between the checks of the different subsystems.
type state struct {
	// lndRootKeys is the set of super macaroon root key IDs known to lnd.
	lndRootKeys map[uint64]bool

	sessions []*session.Session
	accounts []*accounts.OffChainBalanceAccount
}

// fetchState fetches the state that is needed to check the given subsystems.
func (r *Reconciler) fetchState(ctx context.Context,
	subsystems []string) (*state, error) {

	var needsLnd bool
	for _, s := range subsystems {
		if s != SubsystemFirewall {
			needsLnd = true
		}
	}

	s := &state{}
	if !needsLnd {
		return s, nil
	}

	resp, err := r.cfg.Lnd.ListMacaroonIDs(
		ctx, &lnrpc.ListMacaroonIDsRequest{},
	)
	if err != nil {
		return nil, fmt.Errorf("error listing macaroon IDs in lnd: %w",
			err)
	}

	s.lndRootKeys = make(map[uint64]bool)
	for _, id := range resp.RootKeyIds {
		if litmac.IsSuperMacaroonRootKeyID(id) {
			s.lndRootKeys[id] = true
		}
	}

	s.sessions, err = r.cfg.Sessions.ListAllSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("error listing sessions: %w", err)
	}

	s.accounts, err = r.cfg.Accounts.Accounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("error listing accounts: %w", err)
	}

	return s, nil
}

// accountRootKeyID returns the macaroon root key ID of the given account.
func accountRootKeyID(id accounts.AccountID) uint64 {
	var suffix [4]byte
	copy(suffix[:], id[0:4])

	return litmac.NewSuperMacaroonRootKeyID(suffix)
}

// hasMacaroon returns true if a macaroon was baked for the given session.
func hasMacaroon(sess *session.Session) bool {
	return sess.Type != session.TypeUIPassword &&
		sess.State != session.StateReserved
}

// isActive returns true if the given session can still be used.
func isActive(sess *session.Session) bool {
	return !sess.State.Terminal()
}

// sessionID returns the identifier of the given session that is used in the
// findings, which is its local public key as that is what the sessions RPCs
// use to identify a session.
func sessionID(sess *session.Session) string {
	return hex.EncodeToString(sess.LocalPublicKey.SerializeCompressed())
}

// checkAccounts checks the accounts subsystem.
func (r *Reconciler) checkAccounts(ctx context.Context,
	s *state) ([]*Finding, error) {

	var findings []*Finding
	for _, acct := range s.accounts {
		rootKeyID := accountRootKeyID(acct.ID)
		if s.lndRootKeys[rootKeyID] {
			continue
		}

		findings = append(findings, &Finding{
			Subsystem: SubsystemAccounts,
			Kind:      KindRootKeyMissing,
			ID:        acct.ID.String(),
			Description: fmt.Sprintf("The macaroon root key %d of "+
				"account %s (label %q) does not exist in "+
				"lnd, so the macaroons of this account are no "+
				"longer valid. A new account needs to be "+
				"created to get a working macaroon.",
				rootKeyID, acct.ID, acct.Label),
		})
	}

	addIndex, settleIndex, err := r.cfg.Accounts.LastIndexes(ctx)
	switch {
	// No indexes stored yet, nothing to compare.
	case errors.Is(err, accounts.ErrNoInvoiceIndexKnown):
		return findings, nil

	case err != nil:
		return nil, fmt.Errorf("error fetching last invoice indexes: "+
			"%w", err)
	}

	resp, err := r.cfg.Lnd.ListInvoices(ctx, &lnrpc.ListInvoiceRequest{
		Reversed:       true,
		NumMaxInvoices: 1,
	})
	if err != nil {
		return nil, fmt.Errorf("error listing invoices in lnd: %w", err)
	}

	// The settle index can never be higher than the add index of the
	// latest invoice, as every settled invoice was added before.
	lndAddIndex := resp.LastIndexOffset
	if addIndex > lndAddIndex || settleIndex > lndAddIndex {
		findings = append(findings, &Finding{
			Subsystem: SubsystemAccounts,
			Kind:      KindInvoiceIndexAhead,
			Description: fmt.Sprintf("The stored invoice add "+
				"index %d and settle index %d of the accounts "+
				"service are ahead of lnd's latest invoice "+
				"add index %d. This happens if lnd's "+
				"database was reset or restored from a "+
				"backup, or if lnd's latest invoices were "+
				"canceled and deleted. As lnd doesn't notify "+
				"litd about invoices with a lower index, "+
				"payments to accounts might not be credited. "+
				"This is not repaired automatically, since "+
				"replaying invoices could credit accounts "+
				"twice; the account balances need to be "+
				"checked by hand.", addIndex, settleIndex,
				lndAddIndex),
		})
	}

	return findings, nil
}

// checkSessions checks the sessions subsystem.
func (r *Reconciler) checkSessions(s *state) []*Finding {
	var findings []*Finding
	for _, sess := range s.sessions {
		if !hasMacaroon(sess) || !isActive(sess) {
			continue
		}

		if s.lndRootKeys[sess.MacaroonRootKey] {
			continue
		}

		sess := sess
		findings = append(findings, &Finding{
			Subsystem: SubsystemSessions,
			Kind:      KindRootKeyMissing,
			ID:        sessionID(sess),
			Description: fmt.Sprintf("The macaroon root key %d of "+
				"session %x (label %q) does not exist in "+
				"lnd, so the session's macaroon is no longer "+
				"valid. Applying revokes the session. "+
				"Alternatively, restarting litd bakes a new "+
				"macaroon for the session.",
				sess.MacaroonRootKey, sess.ID[:], sess.Label),
			Repairable: true,
			repair: func(ctx context.Context) error {
				return r.cfg.RevokeSession(ctx, sess)
			},
		})
	}

	return findings
}

// checkMacaroons checks the super macaroon root keys in lnd.
func (r *Reconciler) checkMacaroons(s *state) []*Finding {
	// Collect the root keys that are in use by an active session or an
	// account, and the root keys of revoked and expired sessions.
	var (
		inUse    = make(map[uint64]bool)
		inactive = make(map[uint64]*session.Session)
	)
	for _, sess := range s.sessions {
		if isActive(sess) {
			inUse[sess.MacaroonRootKey] = true
			continue
		}

		inactive[sess.MacaroonRootKey] = sess
	}
	for _, acct := range s.accounts {
		inUse[accountRootKeyID(acct.ID)] = true
	}

	var findings []*Finding
	for rootKeyID := range s.lndRootKeys {
		if rootKeyID == internalSuperMacRootKeyID || inUse[rootKeyID] {
			continue
		}

		rootKeyID := rootKeyID
		id := fmt.Sprintf("%d", rootKeyID)

		sess, ok := inactive[rootKeyID]
		if !ok {
			var suffix [4]byte
			binary.BigEndian.PutUint32(suffix[:], uint32(rootKeyID))

			findings = append(findings, &Finding{
				Subsystem: SubsystemMacaroons,
				Kind:      KindUnknownRootKey,
				ID:        id,
				Description: fmt.Sprintf("The super macaroon "+
					"root key %d (suffix %x) in lnd does "+
					"not belong to any session or "+
					"account known to litd. It might "+
					"belong to a super macaroon baked "+
					"with 'litcli bakesupermacaroon' or "+
					"to a removed account, so it is not "+
					"deleted automatically. Use 'lncli "+
					"deletemacaroonid' to delete it if it "+
					"is no longer needed.", rootKeyID,
					suffix[:]),
			})

			continue
		}

		findings = append(findings, &Finding{
			Subsystem: SubsystemMacaroons,
			Kind:      KindStaleRootKey,
			ID:        id,
			Description: fmt.Sprintf("The super macaroon root key "+
				"%d in lnd belongs to session %x (label %q) "+
				"which is %s. Applying deletes the root key "+
				"in lnd so that the session's macaroon can "+
				"no longer be used directly against lnd.",
				rootKeyID, sess.ID[:], sess.Label,
				stateName(sess.State)),
			Repairable: true,
			repair: func(ctx context.Context) error {
				return r.deleteRootKey(ctx, rootKeyID)
			},
		})
	}

	return findings
}

// deleteRootKey deletes the given root key ID in lnd.
func (r *Reconciler) deleteRootKey(ctx context.Context,
	rootKeyID uint64) error {

	resp, err := r.cfg.Lnd.DeleteMacaroonID(
		ctx, &lnrpc.DeleteMacaroonIDRequest{RootKeyId: rootKeyID},
	)
	if err != nil {
		return fmt.Errorf("error deleting root key %d in lnd: %w",
			rootKeyID, err)
	}

	if !resp.Deleted {
		return fmt.Errorf("root key %d was not found in lnd",
			rootKeyID)
	}

	return nil
}

// checkFirewall checks the firewall subsystem.
func (r *Reconciler) checkFirewall(ctx context.Context) ([]*Finding, error) {
	// Before the current litd process started, the request logger could
	// not have seen the response of any request, so actions in the init
	// state that are older than that will never be completed.
	cutoff := r.cfg.StartTime.UTC()

	_, _, numStale, err := r.cfg.Actions.ListActions(
		ctx, &firewalldb.ListActionsQuery{
			MaxNum:   1,
			CountAll: true,
		},
		firewalldb.WithActionState(firewalldb.ActionStateInit),
		firewalldb.WithActionEndTime(cutoff),
	)
	if err != nil {
		return nil, fmt.Errorf("error listing actions: %w", err)
	}

	if numStale == 0 {
		return nil, nil
	}

	return []*Finding{{
		Subsystem: SubsystemFirewall,
		Kind:      KindStalePendingActions,
		Count:     numStale,
		Description: fmt.Sprintf("%d firewall action(s) are still "+
			"in the init state but were created before litd "+
			"was started at %v, so they will never be "+
			"completed. Applying marks them as errored.",
			numStale, cutoff.Format(time.RFC3339)),
		Repairable: true,
		repair: func(ctx context.Context) error {
			_, err := r.cfg.Actions.FailStaleActions(
				ctx, cutoff, StaleActionReason,
			)

			return err
		},
	}}, nil
}

// stateName returns a human-readable name of the given terminal session
// state.
func stateName(state session.State) string {
	switch state {
	case session.StateRevoked:
		return "revoked"

	case session.StateExpired:
		return "expired"

	default:
		return fmt.Sprintf("in state %d", state)
	}
}
