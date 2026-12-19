package terminal

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lightningnetwork/lnd/lnrpc"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

// mockServerStream is a grpc.ServerStream that records the sent messages.
type mockServerStream struct {
	grpc.ServerStream

	ctx context.Context

	// onSend is called for every sent message if set.
	onSend func(msg any)

	mu   sync.Mutex
	sent []lnrpc.WalletState
}

func (m *mockServerStream) Context() context.Context {
	return m.ctx
}

func (m *mockServerStream) SendMsg(msg any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.onSend != nil {
		m.onSend(msg)
	}

	switch r := msg.(type) {
	case *lnrpc.SubscribeStateResponse:
		m.sent = append(m.sent, r.State)

	case *lnrpc.GetStateResponse:
		m.sent = append(m.sent, r.State)
	}

	return nil
}

func (m *mockServerStream) sentStates() []lnrpc.WalletState {
	m.mu.Lock()
	defer m.mu.Unlock()

	return append([]lnrpc.WalletState(nil), m.sent...)
}

// TestNewStateStream tests that only the streams of lnd's State RPCs are
// wrapped.
func TestNewStateStream(t *testing.T) {
	t.Parallel()

	ss := &mockServerStream{ctx: context.Background()}
	isReady := func() bool { return true }

	require.Equal(
		t, grpc.ServerStream(ss),
		newStateStream("/lnrpc.Lightning/GetInfo", ss, isReady),
	)

	wrapped, ok := newStateStream(
		lndSubscribeStateMethod, ss, isReady,
	).(*stateStream)
	require.True(t, ok)
	require.False(t, wrapped.unary)

	wrapped, ok = newStateStream(
		lndGetStateMethod, ss, isReady,
	).(*stateStream)
	require.True(t, ok)
	require.True(t, wrapped.unary)
}

// TestSubscribeStateHoldsServerActive tests that a SubscribeState stream only
// sends lnd's SERVER_ACTIVE state once litd is ready, which is what a client
// like `lndinit wait-ready` waits for.
func TestSubscribeStateHoldsServerActive(t *testing.T) {
	t.Parallel()

	var ready atomic.Bool
	ss := &mockServerStream{ctx: context.Background()}
	stream := newStateStream(lndSubscribeStateMethod, ss, ready.Load)

	send := func(state lnrpc.WalletState) error {
		return stream.SendMsg(&lnrpc.SubscribeStateResponse{
			State: state,
		})
	}

	// All states before SERVER_ACTIVE are sent right away.
	require.NoError(t, send(lnrpc.WalletState_LOCKED))
	require.NoError(t, send(lnrpc.WalletState_UNLOCKED))
	require.NoError(t, send(lnrpc.WalletState_RPC_ACTIVE))
	require.Equal(t, []lnrpc.WalletState{
		lnrpc.WalletState_LOCKED, lnrpc.WalletState_UNLOCKED,
		lnrpc.WalletState_RPC_ACTIVE,
	}, ss.sentStates())

	// SERVER_ACTIVE is held back while litd isn't ready yet.
	errChan := make(chan error, 1)
	go func() {
		errChan <- send(lnrpc.WalletState_SERVER_ACTIVE)
	}()

	time.Sleep(5 * stateReadyPollInterval)
	require.Len(t, ss.sentStates(), 3)

	select {
	case err := <-errChan:
		t.Fatalf("SERVER_ACTIVE sent before litd was ready: %v", err)
	default:
	}

	// Once litd is ready, SERVER_ACTIVE is sent.
	ready.Store(true)

	select {
	case err := <-errChan:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("SERVER_ACTIVE was not sent")
	}
	require.Equal(
		t, lnrpc.WalletState_SERVER_ACTIVE, ss.sentStates()[3],
	)

	// If litd is already ready, SERVER_ACTIVE is sent right away.
	ss2 := &mockServerStream{ctx: context.Background()}
	stream = newStateStream(lndSubscribeStateMethod, ss2, ready.Load)
	require.NoError(t, stream.SendMsg(&lnrpc.SubscribeStateResponse{
		State: lnrpc.WalletState_SERVER_ACTIVE,
	}))
	require.Equal(t, []lnrpc.WalletState{
		lnrpc.WalletState_SERVER_ACTIVE,
	}, ss2.sentStates())
}

// TestSubscribeStateCanceled tests that a held back SERVER_ACTIVE state is
// dropped if the client goes away.
func TestSubscribeStateCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	ss := &mockServerStream{ctx: ctx}
	stream := newStateStream(
		lndSubscribeStateMethod, ss, func() bool { return false },
	)

	errChan := make(chan error, 1)
	go func() {
		errChan <- stream.SendMsg(&lnrpc.SubscribeStateResponse{
			State: lnrpc.WalletState_SERVER_ACTIVE,
		})
	}()

	cancel()

	select {
	case err := <-errChan:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("SendMsg did not return")
	}
	require.Empty(t, ss.sentStates())
}

// TestGetStateReportsRPCActive tests that GetState reports RPC_ACTIVE instead
// of SERVER_ACTIVE until litd is ready.
func TestGetStateReportsRPCActive(t *testing.T) {
	t.Parallel()

	var ready atomic.Bool
	ss := &mockServerStream{ctx: context.Background()}
	stream := newStateStream(lndGetStateMethod, ss, ready.Load)

	resp := &lnrpc.GetStateResponse{
		State: lnrpc.WalletState_SERVER_ACTIVE,
	}
	require.NoError(t, stream.SendMsg(resp))

	ready.Store(true)
	resp = &lnrpc.GetStateResponse{
		State: lnrpc.WalletState_SERVER_ACTIVE,
	}
	require.NoError(t, stream.SendMsg(resp))

	require.Equal(t, []lnrpc.WalletState{
		lnrpc.WalletState_RPC_ACTIVE, lnrpc.WalletState_SERVER_ACTIVE,
	}, ss.sentStates())
}

// TestStateStreamProxiedMessages tests that the stream also works with the
// messages of the gRPC proxy, which forwards the responses of proxied lnd calls
// as raw bytes in the unknown fields of an empty message.
func TestStateStreamProxiedMessages(t *testing.T) {
	t.Parallel()

	toProxied := func(state lnrpc.WalletState) *emptypb.Empty {
		raw, err := proto.Marshal(&lnrpc.GetStateResponse{
			State: state,
		})
		require.NoError(t, err)

		msg := &emptypb.Empty{}
		require.NoError(t, proto.Unmarshal(raw, msg))

		return msg
	}

	var sent []lnrpc.WalletState
	ss := &mockServerStream{
		ctx: context.Background(),
		onSend: func(m any) {
			raw, err := proto.Marshal(m.(proto.Message))
			require.NoError(t, err)

			var resp lnrpc.GetStateResponse
			require.NoError(t, proto.Unmarshal(raw, &resp))

			sent = append(sent, resp.State)
		},
	}

	stream := newStateStream(
		lndGetStateMethod, ss, func() bool { return false },
	)
	require.NoError(t, stream.SendMsg(
		toProxied(lnrpc.WalletState_SERVER_ACTIVE),
	))
	require.NoError(t, stream.SendMsg(
		toProxied(lnrpc.WalletState_UNLOCKED),
	))

	require.Equal(t, []lnrpc.WalletState{
		lnrpc.WalletState_RPC_ACTIVE, lnrpc.WalletState_UNLOCKED,
	}, sent)
}
