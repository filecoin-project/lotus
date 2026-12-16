package itests

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	dcommon "github.com/drand/drand/v2/common"
	dchain "github.com/drand/drand/v2/common/chain"
	dcrypto "github.com/drand/drand/v2/crypto"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	manet "github.com/multiformats/go-multiaddr/net"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/filecoin-project/lotus/api"
	"github.com/filecoin-project/lotus/build/buildconstants"
	"github.com/filecoin-project/lotus/chain/beacon"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/itests/kit"
	"github.com/filecoin-project/lotus/node"
	"github.com/filecoin-project/lotus/node/modules"
	"github.com/filecoin-project/lotus/node/modules/dtypes"
	"github.com/filecoin-project/lotus/node/modules/helpers"
)

func TestNonMiningNodeStartsWithoutDrandRelay(t *testing.T) {
	ctx := context.Background()
	config := buildconstants.DrandConfigs[buildconstants.DrandQuicknet]
	chainInfo, err := dchain.InfoFromJSON(bytes.NewBufferString(config.ChainInfoJSON))
	require.NoError(t, err)
	scheme, err := dcrypto.GetSchemeByID(chainInfo.Scheme)
	require.NoError(t, err)
	secret := scheme.KeyGroup.Scalar().SetInt64(1)
	chainInfo.PublicKey = scheme.KeyGroup.Point().Mul(secret, nil)
	var chainJSON bytes.Buffer
	require.NoError(t, chainInfo.ToJSON(&chainJSON, nil))
	config.ChainInfoJSON = chainJSON.String()

	signRound := func(round uint64) ([]byte, error) {
		return scheme.AuthScheme.Sign(secret, scheme.DigestBeacon(&dcommon.Beacon{Round: round}))
	}

	var requests atomic.Int64
	var available atomic.Bool
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if !available.Load() {
			http.Error(w, "relay unavailable", http.StatusServiceUnavailable)
			return
		}
		round, err := strconv.ParseUint(path.Base(r.URL.Path), 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		signature, err := signRound(round)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = fmt.Fprintf(w, `{"round":%d,"signature":"%x"}`, round, signature)
	}))
	t.Cleanup(relay.Close)
	config.Servers = []string{relay.URL}

	var schedule beacon.Schedule
	var full kit.TestFullNode
	ens := kit.NewEnsemble(t, kit.MockProofs()).FullNode(&full, kit.ConstructorOpts(
		node.Override(new(dtypes.DrandSchedule), dtypes.DrandSchedule{{Config: config}}),
		node.Override(new(beacon.Schedule), func(lc fx.Lifecycle, ctx helpers.MetricsCtx, p modules.RandomBeaconParams, ready dtypes.AfterGenesisSet) (beacon.Schedule, error) {
			var err error
			schedule, err = modules.RandomSchedule(lc, ctx, p, ready)
			return schedule, err
		}),
	))
	// Genesis needs a miner actor. Enroll it without starting a miner process.
	var genesisMiner kit.TestMiner
	ens.MinerEnroll(&genesisMiner, &full)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(genesisMiner.PresealDir)) })
	require.NoError(t, genesisMiner.RemoteListener.Close())
	ens.Start()

	head, err := full.ChainHead(ctx)
	require.NoError(t, err)
	require.Zero(t, head.Height())

	sig, err := signRound(1)
	require.NoError(t, err)
	verifier := schedule.BeaconForEpoch(head.Height())
	require.Error(t, verifier.VerifyEntry(types.BeaconEntry{Round: 2, Data: sig}, nil))
	require.NoError(t, verifier.VerifyEntry(types.BeaconEntry{Round: 1, Data: sig}, nil))
	require.Never(t, func() bool { return requests.Load() != 0 }, time.Second, 10*time.Millisecond, "startup and verification should make no drand HTTP requests")

	t.Run("mining can fetch after relay recovery", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		_, err := full.StateGetBeaconEntry(ctx, 1)
		require.Error(t, err)
		require.Positive(t, requests.Load())

		available.Store(true)
		entry, err := full.StateGetBeaconEntry(ctx, 1)
		require.NoError(t, err)

		nv, err := full.StateNetworkVersion(ctx, types.EmptyTSK)
		require.NoError(t, err)
		require.Equal(t, schedule.BeaconForEpoch(1).MaxBeaconRoundForEpoch(nv, 1), entry.Round)
		require.NoError(t, schedule.BeaconForEpoch(1).VerifyEntry(*entry, nil))

		entries, err := beacon.BeaconEntriesForBlock(ctx, schedule, nv, 2, 1, *entry)
		require.NoError(t, err)
		require.Len(t, entries, 1)
		require.Equal(t, schedule.BeaconForEpoch(2).MaxBeaconRoundForEpoch(nv, 2), entries[0].Round)
		require.NoError(t, schedule.BeaconForEpoch(2).VerifyEntry(entries[0], nil))
	})
}

func TestNetConn(t *testing.T) {
	ctx := context.Background()

	firstNode, secondNode, _, _ := kit.EnsembleTwoOne(t, kit.MockProofs())

	secondNodeID, err := secondNode.ID(ctx)
	require.NoError(t, err)

	connState := getConnState(ctx, t, firstNode, secondNodeID)

	if connState != network.NotConnected {
		t.Errorf("node should be not connected to peers. %s", err.Error())
	}

	addrInfo, err := secondNode.NetAddrsListen(ctx)
	require.NoError(t, err)

	err = firstNode.NetConnect(ctx, addrInfo)
	if err != nil {
		t.Errorf("nodes failed to connect. %s", err.Error())
	}

	netPeerInfo, err := firstNode.NetPeerInfo(ctx, secondNodeID)
	require.NoError(t, err)

	agent, err := firstNode.NetAgentVersion(ctx, secondNodeID)
	require.NoError(t, err)

	if netPeerInfo.Agent != agent {
		t.Errorf("agents not matching. %s", err.Error())
	}

	secondNodePeer, err := firstNode.NetFindPeer(ctx, secondNodeID)
	require.NoError(t, err)

	if secondNodePeer.ID != addrInfo.ID {
		t.Errorf("peer id doesn't match with listen address.")
	}

	connState = getConnState(ctx, t, firstNode, secondNodeID)

	if connState != network.Connected {
		t.Errorf("peer does not have connected state")
	}

	addrs, err := firstNode.NetPeers(ctx)
	require.NoError(t, err)
	require.NotEqual(t, 0, len(addrs))

	err = firstNode.NetDisconnect(ctx, secondNodeID)
	if err != nil {
		t.Errorf("nodes failed to disconnect. %s", err.Error())
	}

	connState = getConnState(ctx, t, firstNode, secondNodeID)

	if connState != network.NotConnected {
		t.Errorf("peer should have disconnected")
	}

	addrs, err = firstNode.NetPeers(ctx)
	require.NoError(t, err)

	if len(addrs) > 0 {
		t.Errorf("there should be no peers in network after disconnecting node")
	}

}

func TestNetStat(t *testing.T) {

	firstNode, secondNode, _, _ := kit.EnsembleTwoOne(t, kit.MockProofs())
	ctx := context.Background()

	sId, err := secondNode.ID(ctx)
	require.NoError(t, err)

	withScope := func(api interface{}, scope string) func(t *testing.T) {
		return func(t *testing.T) {

			stat, err := firstNode.NetStat(ctx, scope)
			require.NoError(t, err)

			switch scope {
			case "all":
				assert.NotNil(t, stat.System)
				assert.NotNil(t, stat.Transient)
			case "system":
				assert.NotNil(t, stat.System)
			case "transient":
				assert.NotNil(t, stat.Transient)
			}
		}
	}

	t.Run("all", withScope(t, "all"))
	t.Run("system", withScope(t, "system"))
	t.Run("transient", withScope(t, "transient"))
	t.Run("peer", withScope(t, fmt.Sprintf("peer:%s", sId)))
}

func TestNetLimit(t *testing.T) {

	firstNode, secondNode, _, _ := kit.EnsembleTwoOne(t, kit.MockProofs())
	ctx := context.Background()

	sId, err := secondNode.ID(ctx)
	require.NoError(t, err)

	withScope := func(api interface{}, scope string) func(t *testing.T) {
		return func(t *testing.T) {
			_, err := firstNode.NetLimit(ctx, scope)
			require.NoError(t, err)
		}
	}

	t.Run("system", withScope(t, "system"))
	t.Run("transient", withScope(t, "transient"))
	t.Run("peer", withScope(t, fmt.Sprintf("peer:%s", sId)))
}

func TestNetBlockPeer(t *testing.T) {
	ctx := context.Background()

	firstNode, secondNode, _, _ := kit.EnsembleTwoOne(t, kit.MockProofs())

	firstAddrInfo, _ := firstNode.NetAddrsListen(ctx)
	firstNodeID, err := firstNode.ID(ctx)
	require.NoError(t, err)
	secondNodeID, err := secondNode.ID(ctx)
	require.NoError(t, err)

	// Sanity check that we're not already connected somehow
	connectedness, err := secondNode.NetConnectedness(ctx, firstNodeID)
	require.NoError(t, err, "failed to determine connectedness")
	require.NotEqual(t, connectedness, network.Connected, "shouldn't already be connected")

	err = firstNode.NetBlockAdd(ctx, api.NetBlockList{Peers: []peer.ID{secondNodeID}})
	require.NoError(t, err)

	list, err := firstNode.NetBlockList(ctx)
	require.NoError(t, err)

	if len(list.Peers) == 0 || list.Peers[0] != secondNodeID {
		t.Errorf("blocked peer not in blocked peer list")
	}

	err = secondNode.NetConnect(ctx, firstAddrInfo)
	// With early muxer selection, we'll only learn that the handshake failed
	// when we do something with the connection, for example when we open a stream.
	if err == nil {
		_, err = secondNode.NetPing(context.Background(), firstAddrInfo.ID)
	}
	require.Error(t, err, "shouldn't be able to connect to second node")
	connectedness, err = firstNode.NetConnectedness(ctx, secondNodeID)
	require.NoError(t, err, "failed to determine connectedness")
	require.NotEqual(t, connectedness, network.Connected)

	err = firstNode.NetBlockRemove(ctx, api.NetBlockList{Peers: []peer.ID{secondNodeID}})
	require.NoError(t, err)

	list, err = firstNode.NetBlockList(ctx)
	require.NoError(t, err)

	if len(list.Peers) > 0 {
		t.Errorf("failed to remove blocked peer from blocked peer list")
	}

	require.NoError(t, secondNode.NetConnect(ctx, firstAddrInfo), "failed to connect to second node")
	connectedness, err = secondNode.NetConnectedness(ctx, firstAddrInfo.ID)
	require.NoError(t, err, "failed to determine connectedness")
	require.Equal(t, connectedness, network.Connected)
}

func TestNetBlockIPAddr(t *testing.T) {
	ctx := context.Background()

	firstNode, secondNode, _, _ := kit.EnsembleTwoOne(t, kit.MockProofs())

	firstAddrInfo, _ := firstNode.NetAddrsListen(ctx)
	secondAddrInfo, _ := secondNode.NetAddrsListen(ctx)

	secondNodeIPsMap := map[string]struct{}{} // so we can deduplicate
	for _, addr := range secondAddrInfo.Addrs {
		ip, err := manet.ToIP(addr)
		if err != nil {
			continue
		}
		secondNodeIPsMap[ip.String()] = struct{}{}
	}
	var secondNodeIPs []string
	for s := range secondNodeIPsMap {
		secondNodeIPs = append(secondNodeIPs, s)
	}

	// Sanity check that we're not already connected somehow
	connectedness, err := secondNode.NetConnectedness(ctx, firstAddrInfo.ID)
	require.NoError(t, err, "failed to determine connectedness")
	require.NotEqual(t, connectedness, network.Connected, "shouldn't already be connected")

	require.NoError(t, firstNode.NetBlockAdd(ctx, api.NetBlockList{
		IPAddrs: secondNodeIPs}), "failed to add blocked IPs")

	list, err := firstNode.NetBlockList(ctx)
	require.NoError(t, err)

	fmt.Println(list.IPAddrs)
	fmt.Println(secondNodeIPs)
	require.Equal(t, len(list.IPAddrs), len(secondNodeIPs), "expected %d blocked IPs", len(secondNodeIPs))
	for _, blockedIP := range list.IPAddrs {
		found := false
		for _, secondNodeIP := range secondNodeIPs {
			if blockedIP == secondNodeIP {
				found = true
				break
			}
		}

		require.True(t, found, "blocked IP %s is not one of secondNodeIPs", blockedIP)
	}

	// a QUIC connection might still succeed when gated, but will be killed right after the handshake
	_ = secondNode.NetConnect(ctx, firstAddrInfo)

	require.Eventually(t, func() bool {
		connectedness, err = secondNode.NetConnectedness(ctx, firstAddrInfo.ID)
		require.NoError(t, err, "failed to determine connectedness")
		return connectedness != network.Connected
	}, time.Second*5, time.Millisecond*10)

	err = firstNode.NetBlockRemove(ctx, api.NetBlockList{IPAddrs: secondNodeIPs})
	require.NoError(t, err)

	list, err = firstNode.NetBlockList(ctx)
	require.NoError(t, err)

	if len(list.IPAddrs) > 0 {
		t.Errorf("failed to remove blocked ip from blocked ip list")
	}

	require.NoError(t, secondNode.NetConnect(ctx, firstAddrInfo), "failed to connect to second node")
	connectedness, err = secondNode.NetConnectedness(ctx, firstAddrInfo.ID)
	require.NoError(t, err, "failed to determine connectedness")
	require.Equal(t, connectedness, network.Connected)
}

func TestNetHelloSync(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	firstNode, secondNode, miner, ens := kit.EnsembleTwoOne(t, kit.MockProofs())

	// Every block is mined before the nodes connect, so only Hello can announce the head.
	bm := kit.NewBlockMiner(t, miner)
	for range 3 {
		bm.MineUntilBlock(ctx, firstNode, nil)
	}
	head, err := firstNode.ChainHead(ctx)
	require.NoError(t, err)

	ens.Connect(firstNode, secondNode)
	synced := secondNode.WaitTillChain(ctx, kit.HeightAtLeast(head.Height()))
	require.Equal(t, head.Key(), synced.Key())

	firstNodeID, err := firstNode.ID(ctx)
	require.NoError(t, err)
	secondNodeID, err := secondNode.ID(ctx)
	require.NoError(t, err)

	// Each connection triggers at least one Hello, so reconnecting this often goes over the Hello rate limit.
	for range 3 {
		require.NoError(t, firstNode.NetDisconnect(ctx, secondNodeID))
		require.Eventually(t, func() bool {
			return getConnState(ctx, t, firstNode, secondNodeID) == network.NotConnected &&
				getConnState(ctx, t, secondNode, firstNodeID) == network.NotConnected
		}, 5*time.Second, 10*time.Millisecond)

		ens.Connect(firstNode, secondNode)
		require.Never(t, func() bool {
			return getConnState(ctx, t, firstNode, secondNodeID) != network.Connected ||
				getConnState(ctx, t, secondNode, firstNodeID) != network.Connected
		}, time.Second, 50*time.Millisecond)
	}
}

func getConnState(ctx context.Context, t *testing.T, node *kit.TestFullNode, peer peer.ID) network.Connectedness {
	connState, err := node.NetConnectedness(ctx, peer)
	require.NoError(t, err)

	return connState
}
