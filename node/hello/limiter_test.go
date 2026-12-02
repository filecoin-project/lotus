package hello

import (
	"fmt"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/chain/types/mock"
)

func setForTest[T any](t *testing.T, v *T, val T) {
	old := *v
	*v = val
	t.Cleanup(func() { *v = old })
}

func requireAcquired(t *testing.T, l *peerLimiter, p peer.ID) {
	t.Helper()
	_, ok := l.acquire(p)
	require.True(t, ok)
}

func requireBusy(t *testing.T, l *peerLimiter, p peer.ID, want types.TipSetKey) {
	t.Helper()
	fetching, ok := l.acquire(p)
	require.False(t, ok)
	require.Equal(t, want, fetching)
}

func TestPeerLimiterInflight(t *testing.T) {
	l := newPeerLimiter()
	tsk := mock.TipSet(mock.MkBlock(nil, 1, 1)).Key()

	requireAcquired(t, l, "a")
	requireBusy(t, l, "a", types.EmptyTSK)
	requireAcquired(t, l, "b")

	require.True(t, l.startFetch("a", tsk))
	for range 10 * helloBurst {
		requireBusy(t, l, "a", tsk)
	}
	requireBusy(t, l, "b", types.EmptyTSK)

	l.release("a")
	requireAcquired(t, l, "a")
	requireBusy(t, l, "a", types.EmptyTSK)

	// The rest of the burst is still available after the in-flight rejections.
	for range helloBurst - 1 {
		require.True(t, l.startFetch("a", tsk))
	}
	require.False(t, l.startFetch("a", tsk))

	l.release("a")
	l.release("b")
	require.Empty(t, l.inflight)
}

func TestPeerLimiterRate(t *testing.T) {
	setForTest(t, &helloRefillInterval, time.Second)
	l := newPeerLimiter()

	requireAcquired(t, l, "a")
	requireAcquired(t, l, "b")
	for range helloBurst {
		require.True(t, l.startFetch("a", types.EmptyTSK))
	}
	require.False(t, l.startFetch("a", types.EmptyTSK))
	require.True(t, l.startFetch("b", types.EmptyTSK))

	time.Sleep(helloRefillInterval + 50*time.Millisecond)
	require.True(t, l.startFetch("a", types.EmptyTSK))
	require.False(t, l.startFetch("a", types.EmptyTSK))
}

func TestPeerLimiterTrackedPeers(t *testing.T) {
	l := newPeerLimiter()

	for i := range helloTrackedPeers + 10 {
		p := peer.ID(fmt.Sprintf("peer-%d", i))
		requireAcquired(t, l, p)
		require.True(t, l.startFetch(p, types.EmptyTSK))
		l.release(p)
		require.LessOrEqual(t, l.buckets.Len(), helloTrackedPeers)
	}
	require.Equal(t, helloTrackedPeers, l.buckets.Len())
}
