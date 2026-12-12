package itest

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"

	terminal "github.com/lightninglabs/lightning-terminal"
	"github.com/lightninglabs/lightning-terminal/litrpc"
	litmac "github.com/lightninglabs/lightning-terminal/macaroons"
	"github.com/lightningnetwork/lnd/lnrpc"
	"github.com/stretchr/testify/require"
)

// testReconcile tests the Reconcile RPC. It simulates a reset of lnd's
// macaroon database by deleting the root keys of an active session and an
// account in lnd, and checks that the dry run reports them without changing
// anything, and that only the findings of the given subsystems are repaired
// when applying.
func testReconcile(ctx context.Context, net *NetworkHarness, t *harnessTest) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	cfg := net.Alice.Cfg
	rawConn, err := connectLitRPC(
		ctx, cfg.LitAddr(), cfg.LitTLSCertPath, cfg.LitMacPath,
	)
	require.NoError(t.t, err)
	defer rawConn.Close()

	proxyClient := litrpc.NewProxyClient(rawConn)
	sessionsClient := litrpc.NewSessionsClient(rawConn)
	accountsClient := litrpc.NewAccountsClient(rawConn)

	// Reconciling is only supported for the SQL backends.
	if *litDBBackend == terminal.DatabaseBackendBbolt {
		_, err := proxyClient.Reconcile(ctx, &litrpc.ReconcileRequest{})
		require.ErrorContains(
			t.t, err, terminal.ErrReconcileBbolt.Error(),
		)

		return
	}

	const adminType = litrpc.SessionType_TYPE_MACAROON_ADMIN
	addSession := func(label string) *litrpc.Session {
		resp, err := sessionsClient.AddSession(
			ctx, &litrpc.AddSessionRequest{
				Label:       label,
				SessionType: adminType,
				ExpiryTimestampSeconds: uint64(
					time.Now().Add(time.Hour).Unix(),
				),
				MailboxServerAddr: mailboxServerAddr,
			},
		)
		require.NoError(t.t, err)

		return resp.Session
	}

	sessionRootKey := func(sess *litrpc.Session) uint64 {
		var id [4]byte
		copy(id[:], sess.Id)

		return litmac.NewSuperMacaroonRootKeyID(id)
	}

	lndRootKeys := func() map[uint64]bool {
		resp, err := net.Alice.ListMacaroonIDs(
			ctx, &lnrpc.ListMacaroonIDsRequest{},
		)
		require.NoError(t.t, err)

		ids := make(map[uint64]bool, len(resp.RootKeyIds))
		for _, id := range resp.RootKeyIds {
			ids[id] = true
		}

		return ids
	}

	deleteRootKey := func(rootKeyID uint64) {
		resp, err := net.Alice.DeleteMacaroonID(
			ctx, &lnrpc.DeleteMacaroonIDRequest{
				RootKeyId: rootKeyID,
			},
		)
		require.NoError(t.t, err)
		require.True(t.t, resp.Deleted)
	}

	// An active session whose root key we'll delete in lnd.
	activeSess := addSession("reconcile-active")
	activeRootKey := sessionRootKey(activeSess)

	// A revoked session whose root key stays in lnd.
	revokedSess := addSession("reconcile-revoked")
	revokedRootKey := sessionRootKey(revokedSess)
	_, err = sessionsClient.RevokeSession(
		ctx, &litrpc.RevokeSessionRequest{
			LocalPublicKey: revokedSess.LocalPublicKey,
		},
	)
	require.NoError(t.t, err)

	// An account whose root key we'll delete in lnd.
	acctResp, err := accountsClient.CreateAccount(
		ctx, &litrpc.CreateAccountRequest{
			AccountBalance: 1_000,
			Label:          "reconcile",
		},
	)
	require.NoError(t.t, err)
	acctIDBytes, err := hex.DecodeString(acctResp.Account.Id)
	require.NoError(t.t, err)
	var acctSuffix [4]byte
	copy(acctSuffix[:], acctIDBytes[:4])
	acctRootKey := litmac.NewSuperMacaroonRootKeyID(acctSuffix)

	// A super macaroon baked by the user, which litd doesn't know about.
	const userSuffix = 0x0badcafe
	_, err = proxyClient.BakeSuperMacaroon(
		ctx, &litrpc.BakeSuperMacaroonRequest{
			RootKeyIdSuffix: userSuffix,
		},
	)
	require.NoError(t.t, err)
	var userSuffixBytes [4]byte
	binary.BigEndian.PutUint32(userSuffixBytes[:], userSuffix)
	userRootKey := litmac.NewSuperMacaroonRootKeyID(userSuffixBytes)

	rootKeys := lndRootKeys()
	for _, id := range []uint64{
		activeRootKey, revokedRootKey, acctRootKey, userRootKey,
	} {
		require.True(t.t, rootKeys[id], "root key %d not in lnd", id)
	}

	// Simulate a reset of lnd's macaroon DB for the active session and the
	// account.
	deleteRootKey(activeRootKey)
	deleteRootKey(acctRootKey)

	var (
		activeSessKey = fmt.Sprintf(
			"sessions/root_key_missing/%x",
			activeSess.LocalPublicKey,
		)
		acctKey = "accounts/root_key_missing/" +
			acctResp.Account.Id
		revokedKey = fmt.Sprintf(
			"macaroons/stale_root_key/%d", revokedRootKey,
		)
		userKey = fmt.Sprintf(
			"macaroons/unknown_root_key/%d", userRootKey,
		)
	)

	reconcile := func(apply bool,
		subsystems ...string) map[string]*litrpc.ReconcileFinding {

		resp, err := proxyClient.Reconcile(
			ctx, &litrpc.ReconcileRequest{
				Subsystems: subsystems,
				Apply:      apply,
			},
		)
		require.NoError(t.t, err)
		require.Equal(t.t, apply, resp.Applied)

		findings := make(map[string]*litrpc.ReconcileFinding)
		for _, f := range resp.Findings {
			key := f.Subsystem + "/" + f.Kind + "/" + f.Id
			findings[key] = f
		}

		return findings
	}

	// The dry run reports all of them, but doesn't change anything.
	findings := reconcile(false)
	for key, repairable := range map[string]bool{
		activeSessKey: true,
		acctKey:       false,
		revokedKey:    true,
		userKey:       false,
	} {
		f, ok := findings[key]
		require.True(t.t, ok, "finding %s not found in %v", key,
			findings)
		require.Equal(t.t, repairable, f.Repairable, key)
		require.False(t.t, f.Repaired, key)
	}

	sessions, err := sessionsClient.ListSessions(
		ctx, &litrpc.ListSessionsRequest{},
	)
	require.NoError(t.t, err)
	assertSessionState := func(sessions []*litrpc.Session,
		sess *litrpc.Session, state litrpc.SessionState) {

		for _, s := range sessions {
			if hex.EncodeToString(s.Id) != hex.EncodeToString(
				sess.Id,
			) {

				continue
			}

			require.Equal(t.t, state, s.SessionState)

			return
		}

		t.Fatalf("session %x not found", sess.Id)
	}
	assertSessionState(
		sessions.Sessions, activeSess,
		litrpc.SessionState_STATE_CREATED,
	)
	require.True(t.t, lndRootKeys()[revokedRootKey])

	// Only apply the repairs of the sessions subsystem. The active session
	// is revoked, but the stale root key is kept.
	findings = reconcile(true, "sessions")
	require.Contains(t.t, findings, activeSessKey)
	require.True(t.t, findings[activeSessKey].Repaired)
	for key := range findings {
		require.Contains(t.t, key, "sessions/")
	}

	sessions, err = sessionsClient.ListSessions(
		ctx, &litrpc.ListSessionsRequest{},
	)
	require.NoError(t.t, err)
	assertSessionState(
		sessions.Sessions, activeSess,
		litrpc.SessionState_STATE_REVOKED,
	)
	require.True(t.t, lndRootKeys()[revokedRootKey])

	// Now apply the repairs of the macaroons subsystem. The stale root key
	// is deleted, but the user's super macaroon root key is kept.
	findings = reconcile(true, "macaroons")
	require.Contains(t.t, findings, revokedKey)
	require.True(t.t, findings[revokedKey].Repaired)
	require.Contains(t.t, findings, userKey)
	require.False(t.t, findings[userKey].Repaired)

	rootKeys = lndRootKeys()
	require.False(t.t, rootKeys[revokedRootKey])
	require.True(t.t, rootKeys[userRootKey])

	// Only the detect-only findings are left.
	findings = reconcile(false)
	require.NotContains(t.t, findings, activeSessKey)
	require.NotContains(t.t, findings, revokedKey)
	require.Contains(t.t, findings, acctKey)
	require.Contains(t.t, findings, userKey)

	// Unknown subsystems are rejected.
	_, err = proxyClient.Reconcile(ctx, &litrpc.ReconcileRequest{
		Subsystems: []string{"loop"},
	})
	require.ErrorContains(t.t, err, `unknown subsystem "loop"`)
}
