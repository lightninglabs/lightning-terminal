package terminal

import (
	"context"
	"time"

	"github.com/lightningnetwork/lnd/lnrpc"
	grpcProxy "github.com/mwitkow/grpc-proxy/proxy"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

const (
	// lndSubscribeStateMethod is the URI of lnd's SubscribeState RPC.
	lndSubscribeStateMethod = "/lnrpc.State/SubscribeState"

	// lndGetStateMethod is the URI of lnd's GetState RPC.
	lndGetStateMethod = "/lnrpc.State/GetState"

	// stateReadyPollInterval is the interval at which a SubscribeState
	// stream that holds back lnd's SERVER_ACTIVE state checks whether litd
	// is ready to proxy calls to lnd.
	stateReadyPollInterval = 100 * time.Millisecond
)

// stateStream wraps the server stream of a proxied lnd State RPC. lnd reports
// SERVER_ACTIVE as soon as it is ready, but litd only starts to proxy other
// calls to lnd a bit later, once it has set up its own lnd connections. To
// make sure that a client that waits for SERVER_ACTIVE, such as
// `lndinit wait-ready`, can use lnd through litd as soon as it sees that
// state, the stream holds back SERVER_ACTIVE until litd is ready:
//
//   - For SubscribeState, the SERVER_ACTIVE update is only sent once litd is
//     ready. All other states are sent unchanged.
//   - For GetState, RPC_ACTIVE is returned instead of SERVER_ACTIVE until
//     litd is ready, since the call would otherwise block.
type stateStream struct {
	grpc.ServerStream

	// unary is true if the stream belongs to the unary GetState RPC.
	unary bool

	// isReady returns true once litd is ready to proxy calls to lnd.
	isReady func() bool

	// codec is used to access the raw messages of the proxied stream.
	codec grpc.Codec // nolint:staticcheck
}

// newStateStream wraps the given server stream if it belongs to one of lnd's
// State RPCs. Any other stream is returned unchanged.
func newStateStream(fullMethod string, ss grpc.ServerStream,
	isReady func() bool) grpc.ServerStream {

	switch fullMethod {
	case lndSubscribeStateMethod, lndGetStateMethod:

	default:
		return ss
	}

	return &stateStream{
		ServerStream: ss,
		unary:        fullMethod == lndGetStateMethod,
		isReady:      isReady,
		codec:        grpcProxy.Codec(),
	}
}

// SendMsg sends the given message to the client, unless it reports lnd's
// SERVER_ACTIVE state before litd is ready.
//
// NOTE: this is part of the grpc.ServerStream interface.
func (s *stateStream) SendMsg(m any) error {
	// The proxied messages are raw frames, so we marshal them to get the
	// encoded response. Both the GetState and SubscribeState responses
	// only have a single state field with the same field number, so we
	// can decode both as a SubscribeStateResponse.
	raw, err := s.codec.Marshal(m)
	if err != nil {
		return s.ServerStream.SendMsg(m)
	}

	var resp lnrpc.SubscribeStateResponse
	if err := proto.Unmarshal(raw, &resp); err != nil {
		return s.ServerStream.SendMsg(m)
	}

	if resp.State != lnrpc.WalletState_SERVER_ACTIVE || s.isReady() {
		return s.ServerStream.SendMsg(m)
	}

	if s.unary {
		resp.State = lnrpc.WalletState_RPC_ACTIVE

		raw, err := proto.Marshal(&resp)
		if err != nil {
			return err
		}

		if err := s.codec.Unmarshal(raw, m); err != nil {
			return err
		}

		return s.ServerStream.SendMsg(m)
	}

	log.Debugf("Holding back lnd's SERVER_ACTIVE state until litd is " +
		"ready to proxy calls to lnd")

	if err := s.waitUntilReady(s.Context()); err != nil {
		return err
	}

	return s.ServerStream.SendMsg(m)
}

// waitUntilReady blocks until litd is ready or the given context is canceled.
func (s *stateStream) waitUntilReady(ctx context.Context) error {
	ticker := time.NewTicker(stateReadyPollInterval)
	defer ticker.Stop()

	for !s.isReady() {
		select {
		case <-ticker.C:

		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}
