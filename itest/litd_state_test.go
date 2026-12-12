package itest

import (
	"context"
	"time"

	"github.com/lightninglabs/lightning-terminal/litrpc"
	"github.com/lightninglabs/lightning-terminal/subservers"
	"github.com/lightningnetwork/lnd/lnrpc"
	"github.com/lightningnetwork/lnd/lntest/wait"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

// testSubscribeStateServerActive tests that a client that waits for lnd's
// SERVER_ACTIVE state through litd, like `lndinit wait-ready` does, can use
// lnd through litd as soon as it has seen that state.
func testSubscribeStateServerActive(ctx context.Context, net *NetworkHarness,
	t *harnessTest) {

	node, err := net.NewNode(t.t, "WaitReady", nil, false, true)
	require.NoError(t.t, err)
	defer func() {
		require.NoError(t.t, net.ShutdownNode(node))
	}()

	// Restart the node without waiting for it to be started, so that we
	// can subscribe to the state while it is starting up.
	err = net.RestartNodeNoUnlock(node, nil, false)
	require.NoError(t.t, err)

	cfg := node.Cfg

	// Wait for SERVER_ACTIVE through litd, without a macaroon, as
	// `lndinit wait-ready` does. Until litd is listening and lnd's wallet
	// is ready, the dial or the subscription fails, so we retry.
	var stateConn *grpc.ClientConn
	err = wait.NoError(func() error {
		dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		conn, err := connectLitRPC(
			dialCtx, cfg.LitAddr(), cfg.LitTLSCertPath, "",
		)
		if err != nil {
			return err
		}

		stream, err := lnrpc.NewStateClient(conn).SubscribeState(
			ctx, &lnrpc.SubscribeStateRequest{},
		)
		if err != nil {
			_ = conn.Close()
			return err
		}

		for {
			resp, err := stream.Recv()
			if err != nil {
				_ = conn.Close()
				return err
			}

			if resp.State == lnrpc.WalletState_SERVER_ACTIVE {
				stateConn = conn
				return nil
			}
		}
	}, 2*time.Minute)
	require.NoError(t.t, err)
	defer stateConn.Close()

	// Right after SERVER_ACTIVE was received, litd must already be ready
	// to proxy calls to lnd.
	status, err := litrpc.NewStatusClient(stateConn).SubServerStatus(
		ctx, &litrpc.SubServerStatusReq{},
	)
	require.NoError(t.t, err)
	require.True(t.t, status.SubServers[subservers.LND].Running)

	lndConn, err := connectLitRPC(
		ctx, cfg.LitAddr(), cfg.LitTLSCertPath, cfg.AdminMacPath,
	)
	require.NoError(t.t, err)
	defer lndConn.Close()

	_, err = lnrpc.NewLightningClient(lndConn).GetInfo(
		ctx, &lnrpc.GetInfoRequest{},
	)
	require.NoError(t.t, err)

	// GetState also reports SERVER_ACTIVE now.
	stateResp, err := lnrpc.NewStateClient(stateConn).GetState(
		ctx, &lnrpc.GetStateRequest{},
	)
	require.NoError(t.t, err)
	require.Equal(t.t, lnrpc.WalletState_SERVER_ACTIVE, stateResp.State)

	// Since we didn't wait for the node to start, we still need to set up
	// its lnd client, so that it can be shut down cleanly.
	conn, err := node.ConnectRPC(true)
	require.NoError(t.t, err)
	require.NoError(t.t, node.WaitUntilStarted(conn, defaultTimeout))
	require.NoError(t.t, node.initLightningClient(conn))
}
