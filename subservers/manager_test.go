package subservers

import (
	"context"
	"errors"
	"sync"
	"testing"

	restProxy "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/lightninglabs/lightning-terminal/litrpc"
	"github.com/lightninglabs/lightning-terminal/status"
	"github.com/lightninglabs/lndclient"
	"github.com/lightninglabs/taproot-assets/fn"
	"github.com/lightningnetwork/lnd/lnrpc"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"gopkg.in/macaroon-bakery.v2/bakery"
)

// fakeSubServer is a minimal SubServer implementation that records whether it
// has been started.
type fakeSubServer struct {
	name            string
	remote          bool
	beforeChainSync bool

	mu         sync.Mutex
	started    bool
	startCount int
	startErr   error
}

func (f *fakeSubServer) Name() string {
	return f.name
}

func (f *fakeSubServer) Remote() bool {
	return f.remote
}

func (f *fakeSubServer) RemoteConfig() *RemoteDaemonConfig {
	return nil
}

func (f *fakeSubServer) Start(_ lnrpc.LightningClient,
	_ *lndclient.GrpcLndServices, _ bool) error {

	f.mu.Lock()
	defer f.mu.Unlock()

	f.startCount++
	if f.startErr != nil {
		return f.startErr
	}
	f.started = true

	return nil
}

func (f *fakeSubServer) Stop() error {
	return nil
}

func (f *fakeSubServer) RegisterGrpcService(grpc.ServiceRegistrar) {}

func (f *fakeSubServer) RegisterRestService(context.Context,
	*restProxy.ServeMux, string, []grpc.DialOption) error {

	return nil
}

func (f *fakeSubServer) ServerErrChan() chan error {
	return nil
}

func (f *fakeSubServer) MacPath() string {
	return ""
}

func (f *fakeSubServer) Permissions() map[string][]bakery.Op {
	return nil
}

func (f *fakeSubServer) WhiteListedURLs() map[string]struct{} {
	return nil
}

func (f *fakeSubServer) Impl() fn.Option[any] {
	return fn.None[any]()
}

func (f *fakeSubServer) StartBeforeLNDChainSync() bool {
	return f.beforeChainSync
}

func (f *fakeSubServer) ValidateMacaroon(context.Context, []bakery.Op,
	string) error {

	return nil
}

func (f *fakeSubServer) isStarted() bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.started
}

func (f *fakeSubServer) numStarts() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.startCount
}

// newTestManager returns a manager with one fake sub-server for each of the
// integrated daemons, along with the fakes so the test can inspect them.
func newTestManager(t *testing.T) (*Manager, map[string]*fakeSubServer) {
	t.Helper()

	fakes := map[string]*fakeSubServer{
		LOOP:    {name: LOOP},
		POOL:    {name: POOL},
		FARADAY: {name: FARADAY},
		TAP:     {name: TAP, beforeChainSync: true},
	}

	servers := make(map[string]*subServerWrapper, len(fakes))
	for name, fake := range fakes {
		servers[name] = &subServerWrapper{SubServer: fake}
	}

	mgr := &Manager{
		servers:      servers,
		statusServer: status.NewStatusManager(),
	}
	for name := range fakes {
		require.NoError(t, mgr.statusServer.RegisterAndEnableSubServer(
			name,
		))
	}

	return mgr, fakes
}

// TestHasServersToStartBeforeChainSync asserts that the manager reports
// sub-servers to start before lnd's chain sync only if one of them runs in
// integrated mode and needs it.
func TestHasServersToStartBeforeChainSync(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		modify func(map[string]*fakeSubServer, *Manager)
		want   bool
	}{
		{
			name: "integrated tapd",
			want: true,
		},
		{
			name: "tapd with remote lnd",
			modify: func(fakes map[string]*fakeSubServer,
				_ *Manager) {

				fakes[TAP].beforeChainSync = false
			},
		},
		{
			name: "remote tapd",
			modify: func(fakes map[string]*fakeSubServer,
				_ *Manager) {

				fakes[TAP].remote = true
			},
		},
		{
			name: "no tapd",
			modify: func(_ map[string]*fakeSubServer,
				mgr *Manager) {

				delete(mgr.servers, TAP)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			mgr, fakes := newTestManager(t)
			if test.modify != nil {
				test.modify(fakes, mgr)
			}

			require.Equal(
				t, test.want,
				mgr.HasServersToStartBeforeChainSync(),
			)
		})
	}
}

// TestStartBeforeChainSyncOnlyStartsTapd asserts that only the sub-servers
// that have to be started before lnd's chain sync are started in that phase.
func TestStartBeforeChainSyncOnlyStartsTapd(t *testing.T) {
	t.Parallel()

	mgr, fakes := newTestManager(t)

	mgr.StartIntegratedServersBeforeChainSync(nil, nil, false)

	for name, fake := range fakes {
		require.Equal(t, name == TAP, fake.isStarted(), name)
	}
}

// TestStartAfterChainSyncSkipsTapd asserts that the phase after lnd's chain
// sync starts every integrated sub-server except those started before it.
func TestStartAfterChainSyncSkipsTapd(t *testing.T) {
	t.Parallel()

	mgr, fakes := newTestManager(t)

	mgr.StartIntegratedServersAfterChainSync(nil, nil, false)

	for name, fake := range fakes {
		require.Equal(t, name != TAP, fake.isStarted(), name)
	}
}

// TestStartSkipsRemoteServers asserts that remote sub-servers are skipped in
// both phases.
func TestStartSkipsRemoteServers(t *testing.T) {
	t.Parallel()

	mgr, fakes := newTestManager(t)
	fakes[TAP].remote = true
	fakes[LOOP].remote = true

	mgr.StartIntegratedServersBeforeChainSync(nil, nil, false)
	mgr.StartIntegratedServersAfterChainSync(nil, nil, false)

	for name, fake := range fakes {
		require.Equal(t, !fake.remote, fake.isStarted(), name)
	}
}

// TestIntegratedStartupStartsOnce guards the two-phase startup contract.
func TestIntegratedStartupStartsOnce(t *testing.T) {
	t.Parallel()

	mgr, fakes := newTestManager(t)
	mgr.StartIntegratedServersBeforeChainSync(nil, nil, false)
	mgr.StartIntegratedServersAfterChainSync(nil, nil, false)

	for name, fake := range fakes {
		require.Equal(t, 1, fake.numStarts(), name)
	}
}

// TestIntegratedStartupFailure checks status reporting and sibling startup
// when a sub-server of either phase fails.
func TestIntegratedStartupFailure(t *testing.T) {
	t.Parallel()

	for _, failed := range []string{TAP, LOOP} {
		t.Run(failed, func(t *testing.T) {
			t.Parallel()

			mgr, fakes := newTestManager(t)
			startErr := errors.New("test startup failure")
			fakes[failed].startErr = startErr

			mgr.StartIntegratedServersBeforeChainSync(
				nil, nil, false,
			)
			mgr.StartIntegratedServersAfterChainSync(
				nil, nil, false,
			)

			resp, err := mgr.statusServer.SubServerStatus(
				context.Background(),
				&litrpc.SubServerStatusReq{},
			)
			require.NoError(t, err)

			for name, fake := range fakes {
				require.Equal(t, 1, fake.numStarts(), name)
				serverStatus := resp.SubServers[name]
				require.Equal(t, name != failed,
					serverStatus.Running, name)
				if name == failed {
					require.Equal(t, startErr.Error(),
						serverStatus.Error)
				} else {
					require.Empty(
						t, serverStatus.Error, name,
					)
				}
			}
		})
	}
}

// TestStartBeforeLNDChainSync asserts which of the actual sub-servers have to
// be started before lnd's chain sync.
func TestStartBeforeLNDChainSync(t *testing.T) {
	t.Parallel()

	require.True(t, (&taprootAssetsSubServer{}).StartBeforeLNDChainSync())
	require.False(t, (&taprootAssetsSubServer{
		lndRemote: true,
	}).StartBeforeLNDChainSync())

	require.False(t, (&loopSubServer{}).StartBeforeLNDChainSync())
	require.False(t, (&poolSubServer{}).StartBeforeLNDChainSync())
	require.False(t, (&faradaySubServer{}).StartBeforeLNDChainSync())
}
