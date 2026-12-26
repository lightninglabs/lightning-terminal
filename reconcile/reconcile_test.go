//go:build test_db_postgres || test_db_sqlite

package reconcile

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"testing"
	"time"

	"github.com/lightninglabs/lightning-terminal/accounts"
	"github.com/lightninglabs/lightning-terminal/firewalldb"
	litmac "github.com/lightninglabs/lightning-terminal/macaroons"
	"github.com/lightninglabs/lightning-terminal/session"
	"github.com/lightningnetwork/lnd/clock"
	"github.com/lightningnetwork/lnd/lnrpc"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

// errTest is the error returned by failing repairs in the tests.
var errTest = errors.New("test error")

// uintStr returns the decimal representation of the given root key ID.
func uintStr(id uint64) string {
	return strconv.FormatUint(id, 10)
}

// mockLnd is a mock of the lnd client used by the reconciler.
type mockLnd struct {
	rootKeys     map[uint64]bool
	lastAddIndex uint64
	deleted      []uint64
}

func newMockLnd() *mockLnd {
	return &mockLnd{rootKeys: make(map[uint64]bool)}
}

func (m *mockLnd) ListMacaroonIDs(_ context.Context,
	_ *lnrpc.ListMacaroonIDsRequest,
	_ ...grpc.CallOption) (*lnrpc.ListMacaroonIDsResponse, error) {

	// lnd always has the default root key.
	ids := []uint64{0}
	for id := range m.rootKeys {
		ids = append(ids, id)
	}

	return &lnrpc.ListMacaroonIDsResponse{RootKeyIds: ids}, nil
}

func (m *mockLnd) DeleteMacaroonID(_ context.Context,
	req *lnrpc.DeleteMacaroonIDRequest,
	_ ...grpc.CallOption) (*lnrpc.DeleteMacaroonIDResponse, error) {

	if !m.rootKeys[req.RootKeyId] {
		return &lnrpc.DeleteMacaroonIDResponse{}, nil
	}

	delete(m.rootKeys, req.RootKeyId)
	m.deleted = append(m.deleted, req.RootKeyId)

	return &lnrpc.DeleteMacaroonIDResponse{Deleted: true}, nil
}

func (m *mockLnd) ListInvoices(_ context.Context,
	_ *lnrpc.ListInvoiceRequest,
	_ ...grpc.CallOption) (*lnrpc.ListInvoiceResponse, error) {

	return &lnrpc.ListInvoiceResponse{
		LastIndexOffset: m.lastAddIndex,
	}, nil
}

// testHarness bundles the stores and the mock lnd used by the tests.
type testHarness struct {
	t        *testing.T
	ctx      context.Context
	clock    *clock.TestClock
	lnd      *mockLnd
	accounts accounts.Store
	sessions session.Store
	actions  firewalldb.FirewallDBs
	revoked  []session.ID
	r        *Reconciler
}

func newTestHarness(t *testing.T) *testHarness {
	ctx := context.Background()
	testClock := clock.NewTestClock(time.Unix(1000, 0))

	acctStore := accounts.NewTestDB(t, testClock)
	sessStore := session.NewTestDBWithAccounts(t, testClock, acctStore)
	actions := firewalldb.NewTestDBWithSessionsAndAccounts(
		t, sessStore, acctStore, testClock,
	)

	actionStore, ok := actions.(ActionStore)
	require.True(t, ok)

	h := &testHarness{
		t:        t,
		ctx:      ctx,
		clock:    testClock,
		lnd:      newMockLnd(),
		accounts: acctStore,
		sessions: sessStore,
		actions:  actions,
	}

	h.r = New(&Config{
		Lnd:      h.lnd,
		Sessions: sessStore,
		Accounts: acctStore,
		Actions:  actionStore,
		RevokeSession: func(ctx context.Context,
			sess *session.Session) error {

			h.revoked = append(h.revoked, sess.ID)

			return sessStore.ShiftState(
				ctx, sess.ID, session.StateRevoked,
			)
		},
		StartTime: time.Unix(2000, 0),
	})

	return h
}

// addSession adds a session of the given type in the given state. If
// inLnd is set, the session's root key is added to lnd.
func (h *testHarness) addSession(typ session.Type, state session.State,
	inLnd bool) *session.Session {

	sess, err := h.sessions.NewSession(
		h.ctx, "label", typ, time.Unix(100000, 0), "server",
	)
	require.NoError(h.t, err)

	require.NoError(h.t, h.sessions.ShiftState(
		h.ctx, sess.ID, session.StateCreated,
	))
	if state != session.StateCreated {
		require.NoError(h.t, h.sessions.ShiftState(
			h.ctx, sess.ID, state,
		))
	}

	if inLnd {
		h.lnd.rootKeys[sess.MacaroonRootKey] = true
	}

	sess, err = h.sessions.GetSession(h.ctx, sess.ID)
	require.NoError(h.t, err)

	return sess
}

// addAccount adds an account. If inLnd is set, the account's root key is added
// to lnd.
func (h *testHarness) addAccount(inLnd bool) *accounts.OffChainBalanceAccount {
	acct, err := h.accounts.NewAccount(
		h.ctx, 1000, time.Time{}, "",
	)
	require.NoError(h.t, err)

	if inLnd {
		h.lnd.rootKeys[accountRootKeyID(acct.ID)] = true
	}

	return acct
}

// addAction adds a firewall action at the given time in the given state.
func (h *testHarness) addAction(at time.Time, state firewalldb.ActionState) {
	h.clock.SetTime(at)

	locator, err := h.actions.AddAction(h.ctx, &firewalldb.AddActionReq{
		RPCMethod: "method",
	})
	require.NoError(h.t, err)

	if state != firewalldb.ActionStateInit {
		require.NoError(h.t, h.actions.SetActionState(
			h.ctx, locator, state, "",
		))
	}
}

// reconcile runs the reconciler and returns the findings sorted by subsystem,
// kind and ID.
func (h *testHarness) reconcile(apply bool,
	subsystems ...string) []*Finding {

	findings, err := h.r.Reconcile(h.ctx, subsystems, apply)
	require.NoError(h.t, err)

	sort.Slice(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Subsystem != b.Subsystem {
			return a.Subsystem < b.Subsystem
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}

		return a.ID < b.ID
	})

	return findings
}

// kinds returns the "subsystem/kind/id" of each finding.
func kinds(findings []*Finding) []string {
	res := make([]string, 0, len(findings))
	for _, f := range findings {
		res = append(res, f.Subsystem+"/"+f.Kind+"/"+f.ID)
	}

	return res
}

// TestReconcileInSync tests that no findings are reported if litd and lnd are
// in sync.
func TestReconcileInSync(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)

	// Internal super macaroon and a non super macaroon root key.
	h.lnd.rootKeys[internalSuperMacRootKeyID] = true
	h.lnd.rootKeys[12345] = true

	h.addSession(session.TypeMacaroonAdmin, session.StateCreated, true)
	h.addSession(session.TypeAutopilot, session.StateCreated, true)

	// UI password sessions never have a macaroon.
	h.addSession(session.TypeUIPassword, session.StateCreated, false)

	// A revoked session whose root key was already deleted.
	h.addSession(session.TypeMacaroonAdmin, session.StateRevoked, false)

	h.addAccount(true)
	require.NoError(t, h.accounts.StoreLastIndexes(h.ctx, 5, 3))
	h.lnd.lastAddIndex = 5

	// Completed actions and an init action that was created after the
	// start time aren't stale.
	h.addAction(time.Unix(1500, 0), firewalldb.ActionStateDone)
	h.addAction(time.Unix(1500, 0), firewalldb.ActionStateError)
	h.addAction(time.Unix(2500, 0), firewalldb.ActionStateInit)

	require.Empty(t, h.reconcile(false))
	require.Empty(t, h.reconcile(true))
	require.Empty(t, h.lnd.deleted)
	require.Empty(t, h.revoked)
}

// TestReconcile tests the detection and repair of all the finding kinds.
func TestReconcile(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)

	// An active session whose root key is missing in lnd.
	missingSess := h.addSession(
		session.TypeMacaroonReadonly, session.StateCreated, false,
	)
	missingSessID := sessionID(missingSess)

	// A revoked and an expired session whose root keys are still in lnd.
	revokedSess := h.addSession(
		session.TypeMacaroonAdmin, session.StateRevoked, true,
	)
	expiredSess := h.addSession(
		session.TypeMacaroonCustom, session.StateExpired, true,
	)

	// A root key in lnd that is unknown to litd.
	unknownRootKey := litmac.NewSuperMacaroonRootKeyID(
		[4]byte{1, 2, 3, 4},
	)
	h.lnd.rootKeys[unknownRootKey] = true

	// An account whose root key is missing in lnd.
	acct := h.addAccount(false)

	// Invoice indexes that are ahead of lnd.
	require.NoError(t, h.accounts.StoreLastIndexes(h.ctx, 10, 8))
	h.lnd.lastAddIndex = 2

	// Two stale init actions, and a few non stale ones.
	h.addAction(time.Unix(1500, 0), firewalldb.ActionStateInit)
	h.addAction(time.Unix(1600, 0), firewalldb.ActionStateInit)
	h.addAction(time.Unix(1500, 0), firewalldb.ActionStateDone)
	h.addAction(time.Unix(2500, 0), firewalldb.ActionStateInit)

	expected := []string{
		"accounts/invoice_index_ahead/",
		"accounts/root_key_missing/" + acct.ID.String(),
		"firewall/stale_pending_actions/",
		"macaroons/stale_root_key/" + uintStr(
			expiredSess.MacaroonRootKey,
		),
		"macaroons/stale_root_key/" + uintStr(
			revokedSess.MacaroonRootKey,
		),
		"macaroons/unknown_root_key/" + uintStr(unknownRootKey),
		"sessions/root_key_missing/" + missingSessID,
	}
	sort.Strings(expected[3:5])

	// A dry run reports everything, but doesn't change anything.
	findings := h.reconcile(false)
	require.Equal(t, expected, kinds(findings))
	for _, f := range findings {
		require.False(t, f.Repaired)
		require.Empty(t, f.RepairErr)
	}
	require.Empty(t, h.lnd.deleted)
	require.Empty(t, h.revoked)

	repairable := map[string]bool{
		KindStaleRootKey:        true,
		KindStalePendingActions: true,
	}
	for _, f := range findings {
		switch {
		case f.Subsystem == SubsystemSessions:
			require.True(t, f.Repairable)

		default:
			require.Equal(t, repairable[f.Kind], f.Repairable,
				f.Kind)
		}

		if f.Kind == KindStalePendingActions {
			require.EqualValues(t, 2, f.Count)
		}
	}

	// A second dry run reports the same.
	require.Equal(t, expected, kinds(h.reconcile(false)))

	// Only apply the firewall and sessions repairs.
	findings = h.reconcile(
		true, SubsystemFirewall, SubsystemSessions, SubsystemFirewall,
	)
	require.Equal(t, []string{
		"firewall/stale_pending_actions/",
		"sessions/root_key_missing/" + missingSessID,
	}, kinds(findings))
	for _, f := range findings {
		require.True(t, f.Repaired)
	}
	require.Equal(t, []session.ID{missingSess.ID}, h.revoked)
	require.Empty(t, h.lnd.deleted)

	sess, err := h.sessions.GetSession(h.ctx, missingSess.ID)
	require.NoError(t, err)
	require.Equal(t, session.StateRevoked, sess.State)

	actions, _, _, err := h.actions.ListActions(
		h.ctx, nil,
		firewalldb.WithActionState(firewalldb.ActionStateError),
	)
	require.NoError(t, err)
	require.Len(t, actions, 2)
	for _, a := range actions {
		require.Equal(t, StaleActionReason, a.ErrorReason)
	}

	// Now apply everything. The revoked session's root key was never in
	// lnd, so it isn't reported as stale.
	findings = h.reconcile(true)
	require.Equal(t, []string{
		"accounts/invoice_index_ahead/",
		"accounts/root_key_missing/" + acct.ID.String(),
		expected[3], expected[4],
		"macaroons/unknown_root_key/" + uintStr(unknownRootKey),
	}, kinds(findings))
	for _, f := range findings {
		require.Equal(t, f.Repairable, f.Repaired, f.Kind)
		require.Empty(t, f.RepairErr)
	}

	deleted := h.lnd.deleted
	sort.Slice(deleted, func(i, j int) bool {
		return deleted[i] < deleted[j]
	})
	expectedDeleted := []uint64{
		revokedSess.MacaroonRootKey, expiredSess.MacaroonRootKey,
	}
	sort.Slice(expectedDeleted, func(i, j int) bool {
		return expectedDeleted[i] < expectedDeleted[j]
	})
	require.Equal(t, expectedDeleted, deleted)

	// Only the detect-only findings are left.
	require.Equal(t, []string{
		"accounts/invoice_index_ahead/",
		"accounts/root_key_missing/" + acct.ID.String(),
		"macaroons/unknown_root_key/" + uintStr(unknownRootKey),
	}, kinds(h.reconcile(true)))
}

// TestReconcileRepairError tests that a failing repair is reported and doesn't
// stop the other repairs.
func TestReconcileRepairError(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)

	h.addSession(session.TypeMacaroonAdmin, session.StateCreated, false)
	h.addAction(time.Unix(1500, 0), firewalldb.ActionStateInit)

	h.r.cfg.RevokeSession = func(context.Context,
		*session.Session) error {

		return errTest
	}

	findings := h.reconcile(true)
	require.Len(t, findings, 2)

	require.Equal(t, SubsystemFirewall, findings[0].Subsystem)
	require.True(t, findings[0].Repaired)

	require.Equal(t, SubsystemSessions, findings[1].Subsystem)
	require.False(t, findings[1].Repaired)
	require.Equal(t, errTest.Error(), findings[1].RepairErr)
}

// TestReconcileSharedRootKey tests that a root key that is shared by a
// revoked session and an account is not reported as stale.
func TestReconcileSharedRootKey(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)

	acct := h.addAccount(true)
	sess := h.addSession(
		session.TypeMacaroonAdmin, session.StateRevoked, true,
	)

	// Pretend that the revoked session uses the same root key as the
	// account, which can happen since both only use 4 bytes of their ID.
	sess.MacaroonRootKey = accountRootKeyID(acct.ID)
	delete(h.lnd.rootKeys, litmac.NewSuperMacaroonRootKeyID(sess.ID))

	findings := h.r.checkMacaroons(&state{
		lndRootKeys: h.lnd.rootKeys,
		sessions:    []*session.Session{sess},
		accounts:    []*accounts.OffChainBalanceAccount{acct},
	})
	require.Empty(t, findings)
}
