package full_test

import (
	"context"
	"testing"

	cbor "github.com/ipfs/go-ipld-cbor"
	mh "github.com/multiformats/go-multihash"
	"github.com/stretchr/testify/require"
	cbg "github.com/whyrusleeping/cbor-gen"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	actorstypes "github.com/filecoin-project/go-state-types/actors"
	"github.com/filecoin-project/go-state-types/big"
	builtintypes "github.com/filecoin-project/go-state-types/builtin"
	account20 "github.com/filecoin-project/go-state-types/builtin/v20/account"
	"github.com/filecoin-project/go-state-types/manifest"
	"github.com/filecoin-project/specs-actors/actors/util/adt"
	builtin7 "github.com/filecoin-project/specs-actors/v7/actors/builtin"

	"github.com/filecoin-project/lotus/blockstore"
	"github.com/filecoin-project/lotus/chain/actors"
	"github.com/filecoin-project/lotus/chain/consensus"
	"github.com/filecoin-project/lotus/chain/state"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/node/bundle"
	"github.com/filecoin-project/lotus/node/impl/full"
)

func TestChainGetNodeDoesNotWriteBlockstore(t *testing.T) {
	ctx := context.Background()
	bs := blockstore.NewMemory()

	m := adt.MakeEmptyMap(adt.WrapStore(ctx, cbor.NewCborStore(bs)))
	v := cbg.CborInt(42)
	require.NoError(t, m.Put(abi.IntKey(7), &v))
	root, err := m.Root()
	require.NoError(t, err)

	before := len(bs)
	a := &full.ChainAPI{ExposedBlockstore: bs}
	obj, err := a.ChainGetNode(ctx, "/ipfs/"+root.String()+"/@Hi:7")
	require.NoError(t, err)
	want, err := cbor.WrapObject(uint64(42), mh.SHA2_256, 32)
	require.NoError(t, err)
	require.Equal(t, want.Cid(), obj.Cid)
	require.Equal(t, want.RawData(), obj.RawData)
	require.Len(t, bs, before, "ChainGetNode must not write to the exposed blockstore")
}

// @state uses the V6 root's actors version even when its manifest is already
// known to Lotus. Historical records continue to supply their code CID directly.
func TestChainGetNodeActorStateVersions(t *testing.T) {
	ctx := t.Context()
	bs := blockstore.NewMemory()
	cst := cbor.NewCborStore(bs)
	require.NoError(t, bundle.LoadBundles(ctx, bs, actorstypes.Version19, actorstypes.Version20))
	owner, err := address.NewSecp256k1Address([]byte("actor state owner"))
	require.NoError(t, err)
	head, err := cst.Put(ctx, &account20.State{Address: owner})
	require.NoError(t, err)
	addr, err := address.NewIDAddress(101)
	require.NoError(t, err)
	a := &full.ChainAPI{ExposedBlockstore: bs, TsExec: consensus.NewTipSetExecutor(nil)}
	for _, version := range []types.StateTreeVersion{types.StateTreeVersion4, types.StateTreeVersion5, types.StateTreeVersion6} {
		var tree *state.StateTree
		code := builtin7.AccountActorCodeID
		if version == types.StateTreeVersion6 {
			manifestRoot, ok := actors.GetManifest(actorstypes.Version20)
			require.True(t, ok)
			tree, err = state.NewStateTreeV6(ctx, cst, builtintypes.ActorTypes{ActorsVersion: 20, Manifest: manifestRoot})
			code, ok = actors.GetActorCodeID(actorstypes.Version20, manifest.AccountKey)
			require.True(t, ok)
		} else {
			tree, err = state.NewStateTree(cst, version)
			if version == types.StateTreeVersion5 {
				var ok bool
				code, ok = actors.GetActorCodeID(actorstypes.Version19, manifest.AccountKey)
				require.True(t, ok)
			}
		}
		require.NoError(t, err)
		require.NoError(t, tree.SetActor(addr, &types.Actor{Code: code, Head: head, Balance: big.Zero()}))
		root, err := tree.Flush(ctx)
		require.NoError(t, err)
		before := len(bs)
		obj, err := a.ChainGetNode(ctx, "/ipfs/"+root.String()+"/1/@Ha:"+addr.String()+"/@state")
		require.NoError(t, err)
		var decoded map[string]interface{}
		require.NoError(t, cbor.DecodeInto(obj.RawData, &decoded))
		require.Equal(t, owner.String(), decoded["Address"])
		require.Len(t, bs, before)
		if version == types.StateTreeVersion6 {
			var stateRoot types.StateRoot
			require.NoError(t, cst.Get(ctx, root, &stateRoot))
			_, err = a.ChainGetNode(ctx, "/ipfs/"+stateRoot.Actors.String()+"/@Ha:"+addr.String()+"/@state")
			require.ErrorContains(t, err, "requires a path through the state root")

			var table builtintypes.ActorTypes
			require.NoError(t, cst.Get(ctx, stateRoot.Info, &table))
			table.ActorsVersion = uint64(actors.LatestVersion) + 1
			stateRoot.Info, err = cst.Put(ctx, &table)
			require.NoError(t, err)
			reusedRoot, err := cst.Put(ctx, &stateRoot)
			require.NoError(t, err)
			_, err = a.ChainGetNode(ctx, "/ipfs/"+reusedRoot.String()+"/1/@Ha:"+addr.String()+"/@state")
			require.ErrorContains(t, err, "unsupported actors version")
		}
	}
}
