package lp2p

import (
	"context"
	"testing"
	"time"

	"github.com/ipfs/boxo/bitswap"
	"github.com/ipfs/boxo/bitswap/network/bsnet"
	bstore "github.com/ipfs/boxo/blockstore"
	blocks "github.com/ipfs/go-block-format"
	ds "github.com/ipfs/go-datastore"
	dssync "github.com/ipfs/go-datastore/sync"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/protocol"
	rcmgr "github.com/libp2p/go-libp2p/p2p/host/resource-manager"
	mocknet "github.com/libp2p/go-libp2p/p2p/net/mock"
	ma "github.com/multiformats/go-multiaddr"
	"github.com/stretchr/testify/require"
)

func TestConnLimitOptions(t *testing.T) {
	repeat := func(addr string, n int) []string {
		addrs := make([]string, n)
		for i := range addrs {
			addrs[i] = addr
		}
		return addrs
	}

	// Each case stays below the resource manager's connection rate burst of 16 per IP.
	for _, tc := range []struct {
		name      string
		whitelist []string
		addrs     []string
		allowed   int
	}{
		{name: "ipv4", addrs: repeat("/ip4/1.2.3.4/tcp/1234", 5), allowed: 4},
		{name: "ipv4 outside whitelist", whitelist: []string{"5.6.7.0/24"}, addrs: repeat("/ip4/1.2.3.4/tcp/1234", 5), allowed: 4},
		{name: "ipv4 whitelisted", whitelist: []string{"1.2.3.4/24"}, addrs: repeat("/ip4/1.2.3.99/tcp/1234", 8), allowed: 8},
		{name: "ipv4 loopback", addrs: repeat("/ip4/127.0.0.1/tcp/1234", 8), allowed: 8},
		{
			name: "ipv6 /56",
			addrs: []string{
				"/ip6/2001:db8:0:1::1/tcp/1234",
				"/ip6/2001:db8:0:2::1/tcp/1234",
				"/ip6/2001:db8:0:3::1/tcp/1234",
				"/ip6/2001:db8:0:4::1/tcp/1234",
				"/ip6/2001:db8:0:5::1/tcp/1234",
			},
			allowed: 4,
		},
		{name: "ipv6 whitelisted", whitelist: []string{"2001:db8::/48"}, addrs: repeat("/ip6/2001:db8::1/tcp/1234", 8), allowed: 8},
		{name: "ipv6 loopback with whitelist", whitelist: []string{"2001:db8::/48"}, addrs: repeat("/ip6/::1/tcp/1234", 8), allowed: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := connLimitOptions(tc.whitelist)
			require.NoError(t, err)
			opts = append(opts, rcmgr.WithMetricsDisabled())
			mgr, err := rcmgr.NewResourceManager(rcmgr.NewFixedLimiter(rcmgr.InfiniteLimits), opts...)
			require.NoError(t, err)
			defer func() { require.NoError(t, mgr.Close()) }()

			for i, addr := range tc.addrs {
				scope, err := mgr.OpenConnection(network.DirInbound, true, ma.StringCast(addr))
				if i < tc.allowed {
					require.NoError(t, err)
					defer scope.Done()
				} else {
					require.ErrorContains(t, err, "connections per ip limit exceeded")
				}
			}
		})
	}
}

func TestConnLimitOptionsMalformedCIDR(t *testing.T) {
	_, err := connLimitOptions([]string{"1.2.3.4"})
	require.Error(t, err)
}

const chainBitswap120 protocol.ID = "/chain/ipfs/bitswap/1.2.0"

var chainBitswapOlder = []protocol.ID{"/chain/ipfs/bitswap", "/chain/ipfs/bitswap/1.0.0", "/chain/ipfs/bitswap/1.1.0"}

func newChainBitswap(t *testing.T, mn mocknet.Mocknet) (host.Host, bstore.Blockstore, *bitswap.Bitswap) {
	h, err := mn.GenPeer()
	require.NoError(t, err)
	bs := bstore.NewBlockstore(dssync.MutexWrap(ds.NewMapDatastore()))
	exch := bitswap.New(context.Background(), bsnet.NewFromIpfsHost(h, ChainBitswapNetOpts()...), nil, bs)
	t.Cleanup(func() { _ = exch.Close() })
	return h, bs, exch
}

func TestChainBitswapServedProtocols(t *testing.T) {
	mn := mocknet.New()
	t.Cleanup(func() { _ = mn.Close() })
	h, _, _ := newChainBitswap(t, mn)

	served := h.Mux().Protocols()
	require.Contains(t, served, chainBitswap120)
	for _, id := range chainBitswapOlder {
		require.NotContains(t, served, id)
	}
}

func TestChainBitswapExchange(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	mn := mocknet.New()
	t.Cleanup(func() { _ = mn.Close() })
	_, serverBs, _ := newChainBitswap(t, mn)
	_, _, client := newChainBitswap(t, mn)
	require.NoError(t, mn.LinkAll())
	require.NoError(t, mn.ConnectAllButSelf())

	blk := blocks.NewBlock([]byte("chain bitswap block"))
	require.NoError(t, serverBs.Put(ctx, blk))

	got, err := client.GetBlock(ctx, blk.Cid())
	require.NoError(t, err)
	require.Equal(t, blk.RawData(), got.RawData())
}
