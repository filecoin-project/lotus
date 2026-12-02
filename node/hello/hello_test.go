package hello

import (
	"context"
	"testing"
	"time"

	"github.com/ipfs/go-cid"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	mocknet "github.com/libp2p/go-libp2p/p2p/net/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx/fxtest"

	cborutil "github.com/filecoin-project/go-cbor-util"

	"github.com/filecoin-project/lotus/chain"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/chain/types/mock"
	"github.com/filecoin-project/lotus/lib/peermgr"
)

// resetRecorder captures the code of a reset, which mocknet does not deliver to the remote side.
type resetRecorder struct {
	network.Stream
	resets chan<- network.StreamErrorCode
}

func (r resetRecorder) ResetWithError(code network.StreamErrorCode) error {
	r.resets <- code
	return r.Stream.ResetWithError(code)
}

type helloTest struct {
	mn             mocknet.Mocknet
	server, remote host.Host
	genesis        cid.Cid
	service        *Service
	resets         <-chan network.StreamErrorCode
}

// newHelloTest connects a peer to a host that serves Hello. The service has no chain store or
// exchange, so a Hello that reaches the fetch panics.
func newHelloTest(t *testing.T) *helloTest {
	mn, err := mocknet.FullMeshLinked(2)
	require.NoError(t, err)
	t.Cleanup(func() { _ = mn.Close() })
	server, remote := mn.Hosts()[0], mn.Hosts()[1]

	gen := mock.TipSet(mock.MkBlock(nil, 1, 1))
	hs := &Service{h: server, syncer: &chain.Syncer{Genesis: gen}, limiter: newPeerLimiter()}
	resets := make(chan network.StreamErrorCode, 1)
	server.SetStreamHandler(ProtocolID, func(s network.Stream) {
		hs.HandleStream(resetRecorder{Stream: s, resets: resets})
	})

	require.NoError(t, mn.ConnectAllButSelf())
	return &helloTest{mn: mn, server: server, remote: remote, genesis: gen.Cids()[0], service: hs, resets: resets}
}

func (ht *helloTest) newStream(ctx context.Context, t *testing.T) network.Stream {
	s, err := ht.remote.NewStream(ctx, ht.server.ID(), ProtocolID)
	require.NoError(t, err)
	return s
}

// startHello writes the first byte of a Hello, which starts the remote handler and leaves it reading
// the rest. Opening a stream is not enough: protocol negotiation is deferred to the first write.
func (ht *helloTest) startHello(ctx context.Context, t *testing.T) network.Stream {
	s := ht.newStream(ctx, t)
	_, err := s.Write([]byte{0x84})
	require.NoError(t, err)
	return s
}

func (ht *helloTest) sayHello(ctx context.Context, t *testing.T, genesis cid.Cid, tipset ...cid.Cid) network.Stream {
	s := ht.newStream(ctx, t)
	require.NoError(t, cborutil.WriteCborRPC(s, &HelloMessage{
		HeaviestTipSet:       tipset,
		HeaviestTipSetHeight: 1,
		HeaviestTipSetWeight: types.NewInt(1),
		GenesisHash:          genesis,
	}))
	return s
}

func (ht *helloTest) waitInflight(t *testing.T, n int) {
	require.Eventually(t, func() bool {
		ht.service.limiter.mu.Lock()
		defer ht.service.limiter.mu.Unlock()
		return len(ht.service.limiter.inflight) == n
	}, 5*time.Second, 10*time.Millisecond)
}

func (ht *helloTest) requireDisconnected(t *testing.T) {
	require.Eventually(t, func() bool {
		return len(ht.remote.Network().ConnsToPeer(ht.server.ID())) == 0 &&
			len(ht.server.Network().ConnsToPeer(ht.remote.ID())) == 0
	}, 5*time.Second, 10*time.Millisecond)
}

func (ht *helloTest) requireRateLimited(ctx context.Context, t *testing.T, s network.Stream) {
	select {
	case code := <-ht.resets:
		require.Equal(t, network.StreamRateLimited, code)
	case <-ctx.Done():
		require.FailNow(t, "stream was not reset")
	}
	_, err := s.Read(make([]byte, 1))
	require.ErrorIs(t, err, network.ErrReset)
	require.Never(t, func() bool {
		return len(ht.remote.Network().ConnsToPeer(ht.server.ID())) == 0
	}, 200*time.Millisecond, 10*time.Millisecond)
}

// TestHandleStreamRejectsInvalidTipSet checks that a hello carrying a malformed
// heaviest tipset key disconnects the peer before any fetch is attempted.
func TestHandleStreamRejectsInvalidTipSet(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ht := newHelloTest(t)

	ht.sayHello(ctx, t, ht.genesis, ht.genesis, ht.genesis)
	ht.requireDisconnected(t)
}

func TestHandleStreamRejectsConcurrentHello(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ht := newHelloTest(t)

	ht.startHello(ctx, t)

	ht.waitInflight(t, 1)

	ht.requireRateLimited(ctx, t, ht.startHello(ctx, t))
}

// A peer out of fetch tokens is not fetched from, but it is served and registered like any other,
// also after a reconnect.
func TestHandleStreamRateLimitedPeerStaysRegistered(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ht := newHelloTest(t)
	setForTest(t, &helloRefillInterval, time.Hour)

	lc := fxtest.NewLifecycle(t)
	pmgr, err := peermgr.NewPeerMgr(lc, ht.server, nil, nil)
	require.NoError(t, err)
	ht.service.pmgr = pmgr
	registered := func() bool {
		_, ok := pmgr.GetPeerLatency(ht.remote.ID())
		return ok
	}
	events, err := ht.server.EventBus().Subscribe(new(peermgr.FilPeerEvt))
	require.NoError(t, err)
	defer func() { _ = events.Close() }()

	for range helloBurst {
		require.True(t, ht.service.limiter.startFetch(ht.remote.ID(), types.EmptyTSK))
	}
	ht.service.limiter.release(ht.remote.ID())

	for range 2 {
		require.False(t, registered())
		for range 3 {
			s := ht.sayHello(ctx, t, ht.genesis, ht.genesis)
			require.NoError(t, cborutil.ReadCborRPC(s, &LatencyMessage{}))
			ht.waitInflight(t, 0)
			require.True(t, registered())
		}
		require.Len(t, events.Out(), 1)
		require.Equal(t, peermgr.FilPeerEvt{Type: peermgr.AddFilPeerEvt, ID: ht.remote.ID()}, <-events.Out())
		require.Empty(t, ht.resets)

		require.NoError(t, ht.server.Network().ClosePeer(ht.remote.ID()))
		ht.requireDisconnected(t)
		require.Equal(t, peermgr.FilPeerEvt{Type: peermgr.RemoveFilPeerEvt, ID: ht.remote.ID()}, <-events.Out())
		require.NoError(t, ht.mn.ConnectAllButSelf())
	}
}
