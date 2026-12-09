package main

import (
	"slices"
	"testing"

	"github.com/ipfs/boxo/blockservice"
	offline "github.com/ipfs/boxo/exchange/offline"
	"github.com/ipfs/boxo/ipld/merkledag"
	"github.com/ipfs/go-cid"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-state-types/abi"
	"github.com/filecoin-project/go-state-types/builtin"
	power20 "github.com/filecoin-project/go-state-types/builtin/v20/power"
	"github.com/filecoin-project/go-state-types/manifest"

	"github.com/filecoin-project/lotus/blockstore"
	"github.com/filecoin-project/lotus/chain/state"
	"github.com/filecoin-project/lotus/chain/store"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/chain/vm"
)

// Both statistics commands must report Claims using the power decoder selected by the root.
func TestPowerActorStatsUseStateRoot(t *testing.T) {
	ctx := t.Context()
	bs := blockstore.NewMemorySync()
	cst := store.ActorStore(ctx, bs)
	var data manifest.ManifestData
	for _, name := range manifest.GetBuiltinActorsKeys(20) {
		code, err := abi.CidBuilder.WithCodec(cid.Raw).Sum([]byte(name))
		require.NoError(t, err)
		data.Entries = append(data.Entries, manifest.ManifestEntry{Name: name, Code: code})
	}
	dataCID, err := cst.Put(ctx, &data)
	require.NoError(t, err)
	root, err := cst.Put(ctx, &manifest.Manifest{Version: 1, Data: dataCID})
	require.NoError(t, err)
	tree, err := state.NewStateTreeV6(ctx, cst, builtin.ActorTypes{ActorsVersion: 20, Manifest: root})
	require.NoError(t, err)
	power, err := power20.ConstructState(cst)
	require.NoError(t, err)
	head, err := cst.Put(ctx, power)
	require.NoError(t, err)
	require.NoError(t, tree.SetActor(builtin.StoragePowerActorAddr, &types.Actor{
		Code: tree.ActorCodeIndex().ByName[manifest.PowerKey], Head: head, Balance: types.NewInt(0),
	}))

	jobs := make(chan job, 1)
	require.NoError(t, queueSnapshotActors(ctx, tree, "/statetree/latest/", nil, jobs))
	require.Len(t, jobs, 1)
	dag := merkledag.NewDAGService(blockservice.New(bs, offline.Exchange(bs)))
	actor, err := tree.GetActor(builtin.StoragePowerActorAddr)
	require.NoError(t, err)
	decode, err := vm.ActorStateDecoderForTree(tree, nil)
	require.NoError(t, err)
	single, err := collectStats(ctx, builtin.StoragePowerActorAddr, actor, dag, decode, true)
	require.NoError(t, err)
	require.True(t, slices.ContainsFunc(single.Fields, func(field fieldItem) bool {
		return field.Name == "Claims" && field.Stats.Size > 0
	}))

	stats, err := collectSnapshotJobStats(ctx, <-jobs, dag, func(cid.Cid) bool { return true }, nil)
	require.NoError(t, err)
	for _, stat := range stats {
		if stat.key == "/statetree/latest/storagepower/Claims" {
			require.Positive(t, stat.stats.Size)
			return
		}
	}
	t.Fatal("missing storagepower/Claims statistics")
}
