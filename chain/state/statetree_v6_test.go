package state

import (
	"fmt"
	"testing"

	"github.com/ipfs/go-cid"
	cbor "github.com/ipfs/go-ipld-cbor"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	"github.com/filecoin-project/go-state-types/builtin"
	gstcbor "github.com/filecoin-project/go-state-types/cbor"
	"github.com/filecoin-project/go-state-types/manifest"

	"github.com/filecoin-project/lotus/chain/actors/adt"
	"github.com/filecoin-project/lotus/chain/types"
)

func v6TestBundle(t *testing.T, store cbor.IpldStore, version uint64) (builtin.ActorTypes, cid.Cid) {
	t.Helper()
	var data manifest.ManifestData
	var miner cid.Cid
	for _, name := range manifest.GetBuiltinActorsKeys(20) {
		code, err := abi.CidBuilder.WithCodec(cid.Raw).Sum([]byte(fmt.Sprintf("%s/%d", name, version)))
		require.NoError(t, err)
		data.Entries = append(data.Entries, manifest.ManifestEntry{Name: name, Code: code})
		if name == manifest.MinerKey {
			miner = code
		}
	}
	dataCID, err := store.Put(t.Context(), &data)
	require.NoError(t, err)
	root, err := store.Put(t.Context(), &manifest.Manifest{Version: 1, Data: dataCID})
	require.NoError(t, err)
	return builtin.ActorTypes{ActorsVersion: version, Manifest: root}, miner
}

type countingActorMap struct {
	adt.Map
	walks int
}

func (m *countingActorMap) ForEach(value gstcbor.Unmarshaler, visit func(string) error) error {
	m.walks++
	return m.Map.ForEach(value, visit)
}

// The same on-chain miner must resolve through the manifest of the root being read.
// A bundle swap can be diffed without walking actors. A changed actor record must still be reported.
func TestV6ActorUsesStateRootManifest(t *testing.T) {
	ctx := t.Context()
	store := cbor.NewMemCborStore()
	firstBundle, firstCode := v6TestBundle(t, store, 20)
	tree, err := NewStateTreeV6(ctx, store, firstBundle)
	require.NoError(t, err)
	addr, err := address.NewIDAddress(101)
	require.NoError(t, err)
	delegated, err := address.NewDelegatedAddress(10, []byte{1})
	require.NoError(t, err)
	head, err := store.Put(ctx, &types.StateInfo0{})
	require.NoError(t, err)
	actor := types.Actor{Code: firstCode, Head: head, Nonce: 7, Balance: types.NewInt(31), DelegatedAddress: &delegated}
	require.NoError(t, tree.SetActor(addr, &actor))
	firstRoot, err := tree.Flush(ctx)
	require.NoError(t, err)

	var root types.StateRoot
	require.NoError(t, store.Get(ctx, firstRoot, &root))
	require.Equal(t, types.StateTreeVersion6, root.Version)
	hamt, err := builtin.LoadTree(adt.WrapStore(ctx, store), root.Actors)
	require.NoError(t, err)
	disk, found, err := hamt.GetActorV6(addr)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, &builtin.ActorV6{
		Type: manifest.MinerKey, Head: head, CallSeqNum: 7, Balance: actor.Balance, DelegatedAddress: &delegated,
	}, disk)

	secondBundle, secondCode := v6TestBundle(t, store, 21)
	root.Info, err = store.Put(ctx, &secondBundle)
	require.NoError(t, err)
	secondRoot, err := store.Put(ctx, &root)
	require.NoError(t, err)
	first, err := LoadStateTree(store, firstRoot)
	require.NoError(t, err)
	second, err := LoadStateTree(store, secondRoot)
	require.NoError(t, err)
	metadata, ok := second.ActorTypes()
	require.True(t, ok)
	require.Equal(t, secondBundle, metadata)
	var visited []cid.Cid
	require.NoError(t, second.ForEach(func(a address.Address, act *types.Actor) error {
		require.Equal(t, addr, a)
		visited = append(visited, act.Code)
		return nil
	}))
	require.Equal(t, []cid.Cid{secondCode}, visited)
	current, err := second.GetActor(addr)
	require.NoError(t, err)
	require.Equal(t, secondCode, current.Code)
	historical, err := first.GetActor(addr)
	require.NoError(t, err)
	require.Equal(t, firstCode, historical.Code)
	actorMap := &countingActorMap{Map: second.root}
	second.root = actorMap
	changes, err := Diff(ctx, first, second)
	require.NoError(t, err)
	require.Empty(t, changes)
	require.Zero(t, actorMap.walks)

	require.Error(t, second.SetActor(addr, historical))
	current.Nonce++
	require.NoError(t, second.SetActor(addr, current))
	_, err = second.Flush(ctx)
	require.NoError(t, err)
	changes, err = Diff(ctx, first, second)
	require.NoError(t, err)
	require.Len(t, changes, 1)
	require.Equal(t, secondCode, changes[addr.String()].Code)
	require.Equal(t, uint64(8), changes[addr.String()].Nonce)
}

// A V6 actor naming a type absent from its own manifest cannot be returned as an actor.
func TestV6ActorRejectsUnknownType(t *testing.T) {
	store := cbor.NewMemCborStore()
	bundle, code := v6TestBundle(t, store, 20)
	tree, err := NewStateTreeV6(t.Context(), store, bundle)
	require.NoError(t, err)
	addr, err := address.NewIDAddress(101)
	require.NoError(t, err)
	require.NoError(t, tree.root.Put(abi.AddrKey(addr), &builtin.ActorV6{
		Type: "unknown", Head: code, Balance: types.NewInt(0),
	}))
	_, err = tree.GetActor(addr)
	require.ErrorContains(t, err, "unknown")
}
