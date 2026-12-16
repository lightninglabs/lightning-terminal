package terminal

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/lightninglabs/lightning-terminal/perms"
	"github.com/lightninglabs/lightning-terminal/queue"
	"github.com/lightninglabs/lightning-terminal/status"
	"github.com/lightninglabs/lightning-terminal/subservers"
	"github.com/lightninglabs/lndclient"
	"github.com/lightningnetwork/lnd"
	"github.com/lightningnetwork/lnd/lnrpc"
	"github.com/stretchr/testify/require"
	"gopkg.in/macaroon-bakery.v2/bakery"
)

// startupSubServer supplies only the methods used during manager startup and
// records the lnd client it was started with.
type startupSubServer struct {
	subservers.SubServer

	name            string
	remote          bool
	beforeChainSync bool
	start           func(*lndclient.GrpcLndServices) error
}

func (s *startupSubServer) Name() string {
	return s.name
}

func (s *startupSubServer) Remote() bool {
	return s.remote
}

func (s *startupSubServer) Start(_ lnrpc.LightningClient,
	lndGrpc *lndclient.GrpcLndServices, _ bool) error {

	return s.start(lndGrpc)
}

func (s *startupSubServer) StartBeforeLNDChainSync() bool {
	return s.beforeChainSync
}

func (s *startupSubServer) Permissions() map[string][]bakery.Op {
	return nil
}

func (s *startupSubServer) WhiteListedURLs() map[string]struct{} {
	return nil
}

func (s *startupSubServer) ServerErrChan() chan error {
	return nil
}

// startupEvent records which sub-server was started with which lnd client.
type startupEvent struct {
	name   string
	client *lndclient.GrpcLndServices
}

// startupHarness wires a terminal with a tapd and a loop sub-server that
// record their startup in order.
type startupHarness struct {
	g         *LightningTerminal
	subStatus *status.Manager
	lndQuit   chan struct{}
	events    []startupEvent
}

func newStartupHarness(t *testing.T, remoteLND, remoteTapd,
	failTapd bool) *startupHarness {

	t.Helper()

	h := &startupHarness{
		subStatus: status.NewStatusManager(),
		lndQuit:   make(chan struct{}),
	}

	permsMgr, err := perms.NewManager(false)
	require.NoError(t, err)
	mgr := subservers.NewManager(permsMgr, h.subStatus)

	tapd := &startupSubServer{
		name:            subservers.TAP,
		remote:          remoteTapd,
		beforeChainSync: !remoteLND,
		start: func(c *lndclient.GrpcLndServices) error {
			h.events = append(h.events, startupEvent{"tapd", c})
			if failTapd {
				return errors.New("tapd startup failed")
			}

			return nil
		},
	}
	loop := &startupSubServer{
		name: subservers.LOOP,
		start: func(c *lndclient.GrpcLndServices) error {
			h.events = append(h.events, startupEvent{"loop", c})

			return nil
		},
	}
	require.NoError(t, mgr.AddServer(tapd, true))
	require.NoError(t, mgr.AddServer(loop, true))

	errQueue := queue.NewConcurrentQueue[error](1)
	errQueue.Start()
	t.Cleanup(errQueue.Stop)

	h.g = &LightningTerminal{
		cfg: &Config{
			LndMode:           ModeIntegrated,
			TaprootAssetsMode: ModeIntegrated,
			Lnd: &lnd.Config{
				RPCListeners: []net.Addr{&net.TCPAddr{
					IP:   net.IPv4(127, 0, 0, 1),
					Port: 10009,
				}},
			},
			LndRPCTimeout:      time.Second,
			LndConnectInterval: time.Millisecond,
		},
		subServerMgr: mgr,
		statusMgr:    status.NewStatusManager(),
		errQueue:     errQueue,
	}
	if remoteLND {
		h.g.cfg.LndMode = ModeRemote
		h.g.cfg.Remote = &subservers.RemoteConfig{
			Lnd: &subservers.RemoteDaemonConfig{},
		}
	}
	if remoteTapd {
		h.g.cfg.TaprootAssetsMode = ModeRemote
	}

	return h
}

// NOTE: The tests in this file don't run in parallel, as perms.NewManager
// isn't safe for concurrent use.

// TestStartIntegratedServersBeforeChainSync checks that the sub-servers that
// start before lnd's chain sync get an lnd client that doesn't wait for it,
// and that the full lnd client the rest of litd relies on is left untouched.
func TestStartIntegratedServersBeforeChainSync(t *testing.T) {
	tests := []struct {
		name     string
		failTapd bool
	}{
		{name: "tapd starts"},
		{name: "tapd fails", failTapd: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newStartupHarness(t, false, false, test.failTapd)

			unsyncedClient := &lndclient.GrpcLndServices{}
			var cfgs []*lndclient.LndServicesConfig
			h.g.newLndServices = func(
				cfg *lndclient.LndServicesConfig) (
				*lndclient.GrpcLndServices, error) {

				cfgs = append(cfgs, cfg)

				return unsyncedClient, nil
			}

			// A failed tapd must not abort the startup.
			err := h.g.startIntegratedServersBeforeChainSync(
				context.Background(), h.lndQuit,
			)
			require.NoError(t, err)

			require.Len(t, cfgs, 1)
			require.False(t, cfgs[0].BlockUntilChainSynced)
			require.True(t, cfgs[0].BlockUntilUnlocked)
			require.True(t, cfgs[0].BlockUntilChainNotifier)

			require.Same(t, unsyncedClient, h.g.unsyncedLndClient)
			require.Nil(t, h.g.lndClient)
			require.Equal(t, []startupEvent{
				{"tapd", unsyncedClient},
			}, h.events)

			resp, err := h.subStatus.SubServerStatus(
				context.Background(), nil,
			)
			require.NoError(t, err)
			tapdStatus := resp.SubServers[subservers.TAP]
			require.Equal(t, !test.failTapd, tapdStatus.Running)
			if test.failTapd {
				require.Contains(
					t, tapdStatus.Error,
					"tapd startup failed",
				)
			}
		})
	}
}

// TestStartIntegratedServersBeforeChainSyncShutdown checks that we stop
// retrying to create the unsynced lnd client once lnd stops, and don't start
// any sub-server in that case.
func TestStartIntegratedServersBeforeChainSyncShutdown(t *testing.T) {
	h := newStartupHarness(t, false, false, false)
	h.g.cfg.LndConnectInterval = time.Hour

	calls := 0
	h.g.newLndServices = func(*lndclient.LndServicesConfig) (
		*lndclient.GrpcLndServices, error) {

		calls++
		close(h.lndQuit)

		return nil, errors.New("lnd not ready")
	}

	err := h.g.startIntegratedServersBeforeChainSync(
		context.Background(), h.lndQuit,
	)
	require.EqualError(t, err, "LND has stopped")
	require.Equal(t, 1, calls)
	require.Nil(t, h.g.unsyncedLndClient)
	require.Empty(t, h.events)
}

// TestNewFullLNDClient checks that the chain sync option is passed through and
// that transient errors are retried.
func TestNewFullLNDClient(t *testing.T) {
	for _, blockUntilChainSynced := range []bool{true, false} {
		h := newStartupHarness(t, false, false, false)

		client := &lndclient.GrpcLndServices{}
		var cfgs []*lndclient.LndServicesConfig
		h.g.newLndServices = func(cfg *lndclient.LndServicesConfig) (
			*lndclient.GrpcLndServices, error) {

			cfgs = append(cfgs, cfg)
			if len(cfgs) == 1 {
				return nil, errors.New("temporary error")
			}

			return client, nil
		}

		got, err := h.g.newFullLNDClient(
			context.Background(), h.lndQuit, blockUntilChainSynced,
		)
		require.NoError(t, err)
		require.Same(t, client, got)

		require.Len(t, cfgs, 2)
		for _, cfg := range cfgs {
			require.Equal(
				t, blockUntilChainSynced,
				cfg.BlockUntilChainSynced,
			)
			require.True(t, cfg.BlockUntilUnlocked)
			require.True(t, cfg.BlockUntilChainNotifier)
			require.True(t, cfg.Insecure)
			require.Equal(t, "127.0.0.1:10009", cfg.LndAddress)
		}
	}
}

// TestIntegratedStartupPhases runs both startup phases the way start() does,
// and checks which sub-servers are started before lnd's chain sync, and that
// only those get the unsynced lnd client.
func TestIntegratedStartupPhases(t *testing.T) {
	tests := []struct {
		name          string
		remoteLND     bool
		remoteTapd    bool
		wantUnsynced  []string
		wantAfterSync []string
	}{
		{
			name:          "integrated lnd and tapd",
			wantUnsynced:  []string{"tapd"},
			wantAfterSync: []string{"loop"},
		},
		{
			name:          "remote lnd",
			remoteLND:     true,
			wantAfterSync: []string{"tapd", "loop"},
		},
		{
			name:          "remote tapd",
			remoteTapd:    true,
			wantAfterSync: []string{"loop"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newStartupHarness(
				t, test.remoteLND, test.remoteTapd, false,
			)
			unsyncedClient := &lndclient.GrpcLndServices{}
			h.g.newLndServices = func(
				*lndclient.LndServicesConfig) (
				*lndclient.GrpcLndServices, error) {

				return unsyncedClient, nil
			}

			g, mgr := h.g, h.g.subServerMgr
			if mgr.HasServersToStartBeforeChainSync() {
				err := g.startIntegratedServersBeforeChainSync(
					context.Background(), h.lndQuit,
				)
				require.NoError(t, err)
			}

			// Stands in for setupFullLNDClient.
			h.g.lndClient = &lndclient.GrpcLndServices{}
			mgr.StartIntegratedServersAfterChainSync(
				nil, h.g.lndClient, false,
			)

			var unsynced, afterSync []string
			for _, e := range h.events {
				switch e.client {
				case unsyncedClient:
					unsynced = append(unsynced, e.name)

				case h.g.lndClient:
					afterSync = append(afterSync, e.name)

				default:
					t.Fatalf("%s started with unknown "+
						"client", e.name)
				}
			}
			// Sub-servers of the same phase start in any order.
			require.ElementsMatch(t, test.wantUnsynced, unsynced)
			require.ElementsMatch(t, test.wantAfterSync, afterSync)
		})
	}
}
