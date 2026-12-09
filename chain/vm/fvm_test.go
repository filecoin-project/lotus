package vm

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"
	"time"

	"github.com/ipfs/go-cid"
	cbor "github.com/ipfs/go-ipld-cbor"
	"github.com/stretchr/testify/require"

	ffi "github.com/filecoin-project/filecoin-ffi"
	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	actorstypes "github.com/filecoin-project/go-state-types/actors"
	"github.com/filecoin-project/go-state-types/big"
	builtintypes "github.com/filecoin-project/go-state-types/builtin"
	"github.com/filecoin-project/go-state-types/manifest"
	"github.com/filecoin-project/go-state-types/network"
	builtin0 "github.com/filecoin-project/specs-actors/actors/builtin"

	"github.com/filecoin-project/lotus/blockstore"
	"github.com/filecoin-project/lotus/chain/actors"
	"github.com/filecoin-project/lotus/chain/state"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/node/bundle"
)

func TestBuildApplyRetTrace(t *testing.T) {
	from, err := address.NewIDAddress(100)
	require.NoError(t, err)
	to, err := address.NewIDAddress(101)
	require.NoError(t, err)
	msg := &types.Message{From: from, To: to, Value: big.Zero(), GasFeeCap: big.Zero(), GasPremium: big.Zero()}

	var buf bytes.Buffer
	trace := types.ExecutionTrace{Msg: types.MessageTrace{From: from, To: to, Value: big.Zero(), Method: 2}}
	require.NoError(t, trace.MarshalCBOR(&buf))

	apply := func(t *testing.T, traceBytes []byte) *ApplyRet {
		ret, err := (&FVM{nv: network.Version28}).buildApplyRet(msg, &ffi.ApplyRet{
			Return:         []byte{0x42},
			GasUsed:        1234,
			ExecTraceBytes: traceBytes,
		}, time.Now(), false)
		require.NoError(t, err)
		require.Equal(t, []byte{0x42}, ret.Return)
		require.Equal(t, int64(1234), ret.GasUsed)
		return ret
	}

	t.Run("decodes the trace", func(t *testing.T) {
		ret := apply(t, buf.Bytes())
		require.Equal(t, to, ret.ExecutionTrace.Msg.To)
		require.Equal(t, abi.MethodNum(2), ret.ExecutionTrace.Msg.Method)
	})

	t.Run("drops a trace that fails to decode", func(t *testing.T) {
		ret := apply(t, buf.Bytes()[:buf.Len()-1])
		require.Equal(t, types.ExecutionTrace{}, ret.ExecutionTrace)
	})
}

// VM setup must retain the execution root's manifest even when it differs from
// the registered bundle. Nested trace calls must use their own actor codes.
func TestTraceNamesUseExecutionManifest(t *testing.T) {
	ctx := t.Context()
	bs := blockstore.NewMemorySync()
	cst := cbor.NewCborStore(bs)
	require.NoError(t, bundle.LoadBundles(ctx, bs, actorstypes.Version20))
	root, ok := actors.GetManifest(actorstypes.Version20)
	require.True(t, ok)
	var original manifest.Manifest
	require.NoError(t, cst.Get(ctx, root, &original))
	var data manifest.ManifestData
	require.NoError(t, cst.Get(ctx, original.Data, &data))
	accountCode := cid.MustParse("bafkqaalb")
	minerCode := cid.MustParse("bafkqaaln")
	for i := range data.Entries {
		switch data.Entries[i].Name {
		case manifest.AccountKey:
			data.Entries[i].Code = accountCode
		case manifest.MinerKey:
			data.Entries[i].Code = minerCode
		}
	}
	dataRoot, err := cst.Put(ctx, &data)
	require.NoError(t, err)
	customRoot, err := cst.Put(ctx, &manifest.Manifest{Version: 1, Data: dataRoot})
	require.NoError(t, err)
	tree, err := state.NewStateTreeV6(ctx, cst, builtintypes.ActorTypes{ActorsVersion: 20, Manifest: customRoot})
	require.NoError(t, err)
	stateRoot, err := tree.Flush(ctx)
	require.NoError(t, err)
	opts := &VMOpts{
		StateBase: stateRoot, Bstore: bs,
		CircSupplyCalc: func(context.Context, abi.ChainEpoch, *state.StateTree) (abi.TokenAmount, error) {
			return big.Zero(), nil
		},
	}
	_, err = defaultFVMOpts(ctx, opts)
	require.NoError(t, err)
	require.NotNil(t, opts.Manifest)
	// Fixed trace bytes keep the input independent of Lotus's actor encoder.
	// The first subcall invokes account 100, which calls miner 101.
	traceBytes, err := hex.DecodeString(
		"87884200004200004000400000f483004000f68081" +
			"87884200004200644000400000f48300400082186485d82a46000155000161d82a460001710001800040f68081" +
			"87884200644200654000400000f48300400082186585d82a4600015500016dd82a460001710001800040f680808080" +
			"80808080")
	require.NoError(t, err)
	vm := FVM{manifest: opts.Manifest}
	msg := &types.Message{From: builtintypes.SystemActorAddr, To: builtintypes.SystemActorAddr, Value: big.Zero(), GasFeeCap: big.Zero(), GasPremium: big.Zero()}
	ret, err := vm.buildApplyRet(msg, &ffi.ApplyRet{ExecTraceBytes: traceBytes}, time.Now(), false)
	require.NoError(t, err)
	require.Len(t, ret.ExecutionTrace.Subcalls, 1)
	account := ret.ExecutionTrace.Subcalls[0]
	require.NotNil(t, account.InvokedActor)
	require.Equal(t, abi.ActorID(100), account.InvokedActor.Id)
	require.Equal(t, accountCode, account.InvokedActor.State.Code)
	require.Equal(t, manifest.AccountKey, account.InvokedActor.State.Type)
	require.Len(t, account.Subcalls, 1)
	miner := account.Subcalls[0].InvokedActor
	require.NotNil(t, miner)
	require.Equal(t, abi.ActorID(101), miner.Id)
	require.Equal(t, minerCode, miner.State.Code)
	require.Equal(t, manifest.MinerKey, miner.State.Type)
}

// Historical trace records identify builtins through their stored code CID.
func TestTraceNamesForHistoricalActors(t *testing.T) {
	trace := types.ExecutionTrace{InvokedActor: &types.ActorTrace{State: types.Actor{Code: builtin0.AccountActorCodeID}}}
	addActorNameToTrace(nil, trace)
	require.Equal(t, manifest.AccountKey, trace.InvokedActor.State.Type)
}
