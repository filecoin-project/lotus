package exchange

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx/fxtest"

	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/chain/types/mock"
	"github.com/filecoin-project/lotus/lib/peermgr"
)

// The peer sends faster than ReadResMinSpeed, so only the context can end the request. Real hosts
// are needed because mocknet streams have no deadlines.
func TestClientContextInterruptsSlowResponse(t *testing.T) {
	newHost := func() host.Host {
		h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
		require.NoError(t, err)
		t.Cleanup(func() { _ = h.Close() })
		return h
	}
	local, remote := newHost(), newHost()

	msg := mock.UnsignedMessage(mock.Address(1), mock.Address(2), 0)
	msg.Params = make([]byte, 1<<20)
	var res bytes.Buffer
	require.NoError(t, (&Response{Chain: []*BSTipSet{{
		Messages: &CompactedMessages{Bls: []*types.Message{msg}, BlsIncludes: [][]uint64{{0}}},
	}}}).MarshalCBOR(&res))

	writeErr := make(chan error, 1)
	remote.SetStreamHandler(ChainExchangeProtocolID, func(s network.Stream) {
		defer s.Close() //nolint:errcheck
		for data := res.Bytes(); len(data) > 0; {
			n := min(len(data), 2*ReadResMinSpeed/10)
			if _, err := s.Write(data[:n]); err != nil {
				writeErr <- err
				return
			}
			data = data[n:]
			time.Sleep(100 * time.Millisecond)
		}
		writeErr <- nil
	})

	require.NoError(t, local.Connect(context.Background(), peer.AddrInfo{ID: remote.ID(), Addrs: remote.Addrs()}))
	require.Eventually(t, func() bool {
		protos, err := local.Peerstore().SupportsProtocols(remote.ID(), ChainExchangeProtocolID)
		return err == nil && len(protos) == 1
	}, 5*time.Second, 10*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	start := time.Now()
	c := NewClient(fxtest.NewLifecycle(t), local, peermgr.MaybePeerMgr{})
	_, err := c.GetFullTipSet(ctx, remote.ID(), mock.TipSet(mock.MkBlock(nil, 1, 1)).Key())
	elapsed := time.Since(start)

	require.Error(t, err)
	require.GreaterOrEqual(t, elapsed, 900*time.Millisecond, "request failed before the context ended")
	require.Less(t, elapsed, 4*time.Second)
	select {
	case err := <-writeErr:
		require.Error(t, err, "the remote was not interrupted")
	case <-time.After(5 * time.Second):
		require.FailNow(t, "the remote was not interrupted")
	}
}
