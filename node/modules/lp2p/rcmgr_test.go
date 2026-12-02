package lp2p

import (
	"testing"

	"github.com/libp2p/go-libp2p/core/network"
	rcmgr "github.com/libp2p/go-libp2p/p2p/host/resource-manager"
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
