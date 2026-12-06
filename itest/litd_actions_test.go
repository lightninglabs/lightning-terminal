package itest

import (
	"bytes"
	"context"
	"os"
	"time"

	"github.com/lightninglabs/lightning-terminal/firewall"
	"github.com/lightninglabs/lightning-terminal/litrpc"
	"github.com/lightninglabs/lightning-terminal/rules"
	"github.com/lightningnetwork/lnd/lnrpc"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
)

// testDeleteActions tests that actions can be deleted with the DeleteActions
// RPC, and that the actions of an Autopilot session are never deleted so that
// the session's rate limit keeps being enforced.
func testDeleteActions(net *NetworkHarness, t *harnessTest) {
	ctx := context.Background()

	cfg := net.Alice.Cfg
	rawConn, err := connectRPC(ctx, cfg.LitAddr(), cfg.LitTLSCertPath)
	require.NoError(t.t, err)
	defer rawConn.Close()

	macBytes, err := os.ReadFile(cfg.LitMacPath)
	require.NoError(t.t, err)
	ctxm := macaroonContext(ctx, macBytes)

	fwClient := litrpc.NewFirewallClient(rawConn)
	autopilotClient := litrpc.NewAutopilotClient(rawConn)
	accountsClient := litrpc.NewAccountsClient(rawConn)

	// Add an Autopilot session with a read rate limit of two calls per
	// hour for its HealthCheck feature.
	net.autopilotServer.ResetDefaultFeatures()
	sessResp, err := autopilotClient.AddAutopilotSession(
		ctxm, &litrpc.AddAutopilotSessionRequest{
			Label: "delete-actions",
			ExpiryTimestampSeconds: uint64(
				time.Now().Add(5 * time.Minute).Unix(),
			),
			MailboxServerAddr: mailboxServerAddr,
			// nolint:ll
			Features: map[string]*litrpc.FeatureConfig{
				"HealthCheck": {
					Rules: &litrpc.RulesMap{
						Rules: map[string]*litrpc.RuleValue{
							rules.RateLimitName: {
								Value: rateLimit,
							},
						},
					},
				},
			},
		},
	)
	require.NoError(t.t, err)
	sessionID := sessResp.Session.Id

	lndConn, metaDataInjector, cleanup := newAutopilotLndConn(
		ctx, t.t, net, sessResp.Session,
	)
	t.t.Cleanup(func() { require.NoError(t.t, cleanup()) })

	metaInfo := &firewall.InterceptMetaInfo{
		ActorName: "Autopilot Server",
		Feature:   "HealthCheck",
	}
	caveat, err := metaInfo.ToCaveat()
	require.NoError(t.t, err)
	caveatCreds := metaDataInjector.addCaveat(caveat)

	// Use up the read rate limit of the Autopilot session.
	for i := 0; i < 2; i++ {
		_, err = lndConn.GetInfo(
			ctx, &lnrpc.GetInfoRequest{}, caveatCreds,
		)
		require.NoError(t.t, err)
	}
	_, err = lndConn.GetInfo(ctx, &lnrpc.GetInfoRequest{}, caveatCreds)
	assertStatusErr(t.t, err, codes.ResourceExhausted)

	// Make some calls with an account macaroon, which results in actions
	// that are not linked to an Autopilot session.
	acctResp, err := accountsClient.CreateAccount(
		ctxm, &litrpc.CreateAccountRequest{
			AccountBalance: 1_000,
			Label:          "delete-actions",
		},
	)
	require.NoError(t.t, err)

	lndAcctConn, err := connectRPC(ctx, cfg.RPCAddr(), cfg.TLSCertPath)
	require.NoError(t.t, err)
	defer lndAcctConn.Close()

	acctClient := lnrpc.NewLightningClient(lndAcctConn)
	ctxa := macaroonContext(ctx, acctResp.Macaroon)
	_, err = acctClient.GetInfo(ctxa, &lnrpc.GetInfoRequest{})
	require.NoError(t.t, err)
	_, err = acctClient.ListChannels(ctxa, &lnrpc.ListChannelsRequest{})
	require.NoError(t.t, err)

	const (
		getInfoURI      = "/lnrpc.Lightning/GetInfo"
		listChannelsURI = "/lnrpc.Lightning/ListChannels"
	)

	listActions := func(req *litrpc.ListActionsRequest) []*litrpc.Action {
		req.MaxNumActions = 1000
		resp, err := fwClient.ListActions(ctxm, req)
		require.NoError(t.t, err)

		return resp.Actions
	}

	sessionActions := listActions(&litrpc.ListActionsRequest{
		SessionId: sessionID,
	})
	require.NotEmpty(t.t, sessionActions)

	// Deleting the actions of the Autopilot session must not delete
	// anything.
	delResp, err := fwClient.DeleteActions(
		ctxm, &litrpc.DeleteActionsRequest{
			SessionId: sessionID,
		},
	)
	require.NoError(t.t, err)
	require.Zero(t.t, delResp.NumDeleted)

	// The GetInfo calls were made by both the Autopilot session and the
	// account. Deleting the GetInfo actions must only delete the one of
	// the account. Since the timestamps are in seconds while the SQL
	// backends store the creation time with sub-second precision, the end
	// timestamp is set one second in the future to include the actions
	// that were created within the current second.
	delResp, err = fwClient.DeleteActions(
		ctxm, &litrpc.DeleteActionsRequest{
			MethodName:   getInfoURI,
			EndTimestamp: uint64(time.Now().Unix() + 1),
		},
	)
	require.NoError(t.t, err)
	require.GreaterOrEqual(t.t, delResp.NumDeleted, uint64(1))

	for _, a := range listActions(&litrpc.ListActionsRequest{
		MethodName: getInfoURI,
	}) {
		require.NotEqual(t.t, make([]byte, 4), a.SessionId)
	}

	// The account's ListChannels action must not have been touched yet.
	require.NotEmpty(t.t, listActions(&litrpc.ListActionsRequest{
		MethodName: listChannelsURI,
	}))

	// Deleting without filters deletes every action that is not linked to
	// an Autopilot session, including the account's ListChannels action.
	delResp, err = fwClient.DeleteActions(
		ctxm, &litrpc.DeleteActionsRequest{},
	)
	require.NoError(t.t, err)
	require.GreaterOrEqual(t.t, delResp.NumDeleted, uint64(1))

	autopilotSessions, err := autopilotClient.ListAutopilotSessions(
		ctxm, &litrpc.ListAutopilotSessionsRequest{},
	)
	require.NoError(t.t, err)

	isAutopilotSession := func(id []byte) bool {
		for _, s := range autopilotSessions.Sessions {
			if bytes.Equal(s.Id, id) {
				return true
			}
		}

		return false
	}

	remaining := listActions(&litrpc.ListActionsRequest{})
	require.NotEmpty(t.t, remaining)
	for _, a := range remaining {
		require.Truef(
			t.t, isAutopilotSession(a.SessionId),
			"action %v of session %x was not deleted", a.RpcMethod,
			a.SessionId,
		)
	}

	// All the actions of the Autopilot session are still there.
	require.Len(t.t, listActions(&litrpc.ListActionsRequest{
		SessionId: sessionID,
	}), len(sessionActions))

	// And so the session's rate limit is still enforced.
	_, err = lndConn.GetInfo(ctx, &lnrpc.GetInfoRequest{}, caveatCreds)
	assertStatusErr(t.t, err, codes.ResourceExhausted)

	// Finally, a start timestamp after the end timestamp is rejected.
	_, err = fwClient.DeleteActions(
		ctxm, &litrpc.DeleteActionsRequest{
			StartTimestamp: 200,
			EndTimestamp:   100,
		},
	)
	require.ErrorContains(t.t, err, "must not be after end_timestamp")
}
