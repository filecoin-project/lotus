package filter

import (
	"context"
	pseudo "math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-state-types/abi"
	"github.com/filecoin-project/go-state-types/crypto"

	"github.com/filecoin-project/lotus/chain/types"
)

// waitForClose fails the test if a filter operation has not finished, which is
// what a collector parked in a subscription send while holding the filter lock
// looks like.
func waitForClose(t *testing.T, done <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatalf("%s did not return", what)
	}
}

// parkInSubChannelSend returns a one-slot subscription channel that nothing
// reads, so the first collected item is buffered and the next one leaves the
// collector in the send.
func parkInSubChannelSend(t *testing.T, ch chan interface{}) {
	t.Helper()
	require.Eventually(t, func() bool { return len(ch) == 1 }, 30*time.Second, time.Millisecond,
		"collector did not deliver to the subscription channel")
	// The collector's next send has no slot left to take.
	time.Sleep(100 * time.Millisecond)
}

func TestEventFilterCollectEventsReleasedByClearSubChannel(t *testing.T) {
	rng := pseudo.New(pseudo.NewSource(299792458))
	a1 := randomF4Addr(t, rng)
	a1ID := abi.ActorID(1)
	addrMap := addressMap{}
	addrMap.add(a1ID, a1)

	events := []*types.Event{
		fakeEvent(a1ID, []kv{{k: "type", v: []byte("approval")}}, nil),
		fakeEvent(a1ID, []kv{{k: "type", v: []byte("approval")}}, nil),
	}
	em := executedMessage{
		msg: fakeMessage(randomF4Addr(t, rng), randomF4Addr(t, rng)),
		rct: fakeReceipt(t, rng, newStore(), events),
		evs: events,
	}
	te := buildTipSetEvents(t, rng, 14000, em)

	f := &eventFilter{minHeight: -1, maxHeight: -1}
	ch := make(chan interface{}, 1)
	f.SetSubChannel(ch)

	collected := make(chan struct{})
	var collectErr error
	go func() {
		defer close(collected)
		collectErr = f.CollectEvents(context.Background(), te, false, addrMap.ResolveAddress)
	}()
	parkInSubChannelSend(t, ch)

	cleared := make(chan struct{})
	go func() {
		defer close(cleared)
		f.ClearSubChannel()
	}()
	waitForClose(t, cleared, "ClearSubChannel")
	waitForClose(t, collected, "CollectEvents")
	require.NoError(t, collectErr)
}

func TestTipSetFilterCollectTipSetReleasedByClearSubChannel(t *testing.T) {
	rng := pseudo.New(pseudo.NewSource(299792458))
	ts := fakeTipSet(t, rng, 14000, nil)

	f := &TipSetFilter{maxResults: 10}
	ch := make(chan interface{}, 1)
	f.SetSubChannel(ch)

	collected := make(chan struct{})
	go func() {
		defer close(collected)
		f.CollectTipSet(context.Background(), ts)
		f.CollectTipSet(context.Background(), ts)
	}()
	parkInSubChannelSend(t, ch)

	cleared := make(chan struct{})
	go func() {
		defer close(cleared)
		f.ClearSubChannel()
	}()
	waitForClose(t, cleared, "ClearSubChannel")
	waitForClose(t, collected, "CollectTipSet")
}

func TestMemPoolFilterCollectMessageReleasedByClearSubChannel(t *testing.T) {
	rng := pseudo.New(pseudo.NewSource(299792458))
	msg := &types.SignedMessage{
		Message:   *fakeMessage(randomF4Addr(t, rng), randomF4Addr(t, rng)),
		Signature: crypto.Signature{Type: crypto.SigTypeBLS, Data: randomBytes(96, rng)},
	}

	f := &MemPoolFilter{maxResults: 10}
	ch := make(chan interface{}, 1)
	f.SetSubChannel(ch)

	collected := make(chan struct{})
	go func() {
		defer close(collected)
		f.CollectMessage(context.Background(), msg)
		f.CollectMessage(context.Background(), msg)
	}()
	parkInSubChannelSend(t, ch)

	cleared := make(chan struct{})
	go func() {
		defer close(cleared)
		f.ClearSubChannel()
	}()
	waitForClose(t, cleared, "ClearSubChannel")
	waitForClose(t, collected, "CollectMessage")
}
