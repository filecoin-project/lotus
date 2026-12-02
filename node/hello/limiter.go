package hello

import (
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/libp2p/go-libp2p/core/peer"
	"golang.org/x/time/rate"

	"github.com/filecoin-project/lotus/chain/types"
)

var (
	// helloBurst covers an honest peer that says Hello once per transport it connects over.
	helloBurst          = 2
	helloRefillInterval = 30 * time.Second
	helloTrackedPeers   = 1024
)

const (
	rejectInflight = "inflight"
	rejectRate     = "rate"
)

// peerLimiter allows each peer one Hello at a time, and bounds the rate of the fetches they trigger.
type peerLimiter struct {
	mu sync.Mutex
	// inflight maps a peer to the tipset its Hello asks for, EmptyTSK until that is known.
	inflight map[peer.ID]types.TipSetKey
	// buckets outlive connections, so reconnecting does not refill them. An evicted bucket comes
	// back full, which is what a new peer ID gets.
	buckets *lru.Cache[peer.ID, *rate.Limiter]
}

func newPeerLimiter() *peerLimiter {
	buckets, _ := lru.New[peer.ID, *rate.Limiter](helloTrackedPeers) // only errors on a non-positive size
	return &peerLimiter{
		inflight: make(map[peer.ID]types.TipSetKey),
		buckets:  buckets,
	}
}

// acquire takes the peer's single Hello slot, to be given back with release. If the slot is taken,
// it returns the tipset that the Hello holding it asks for.
func (l *peerLimiter) acquire(p peer.ID) (fetching types.TipSetKey, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if tsk, busy := l.inflight[p]; busy {
		return tsk, false
	}
	l.inflight[p] = types.EmptyTSK
	return types.EmptyTSK, true
}

// startFetch takes one of the peer's fetch tokens and records the tipset. The caller must hold the
// peer's slot.
func (l *peerLimiter) startFetch(p peer.ID, tsk types.TipSetKey) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	bucket, found := l.buckets.Get(p)
	if !found {
		bucket = rate.NewLimiter(rate.Every(helloRefillInterval), helloBurst)
		l.buckets.Add(p, bucket)
	}
	if !bucket.Allow() {
		return false
	}
	l.inflight[p] = tsk
	return true
}

func (l *peerLimiter) release(p peer.ID) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.inflight, p)
}
