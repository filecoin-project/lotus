package stmgr

import (
	"context"
	"testing"

	blocks "github.com/ipfs/go-block-format"
	"github.com/ipfs/go-cid"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-address"

	"github.com/filecoin-project/lotus/chain/types"
)

type replayExecutor struct {
	Executor
	state    cid.Cid
	receipts cid.Cid
	calls    int
}

func (e *replayExecutor) ExecuteTipSet(context.Context, *StateManager, *types.TipSet, ExecMonitor, bool) (cid.Cid, cid.Cid, error) {
	e.calls++
	return e.state, e.receipts, nil
}

func TestRecomputeTipSetStateBypassesCachedRoots(t *testing.T) {
	ctx := context.Background()
	state := blocks.NewBlock([]byte("state")).Cid()
	receipts := blocks.NewBlock([]byte("receipts")).Cid()
	miner, err := address.NewIDAddress(100)
	require.NoError(t, err)
	ts, err := types.NewTipSet([]*types.BlockHeader{{
		Miner:                 miner,
		Ticket:                &types.Ticket{},
		Height:                1,
		ParentStateRoot:       state,
		ParentMessageReceipts: receipts,
		Messages:              blocks.NewBlock([]byte("messages")).Cid(),
	}})
	require.NoError(t, err)
	executor := &replayExecutor{state: state, receipts: receipts}
	sm := &StateManager{
		tsExec:   executor,
		stCache:  map[string][]cid.Cid{cidsToKey(ts.Cids()): {state, receipts}},
		compWait: make(map[string]chan struct{}),
	}

	_, _, err = sm.TipSetState(ctx, ts)
	require.NoError(t, err)
	require.Zero(t, executor.calls)

	gotState, gotReceipts, err := sm.RecomputeTipSetState(ctx, ts)
	require.NoError(t, err)
	require.Equal(t, 1, executor.calls)
	require.Equal(t, state, gotState)
	require.Equal(t, receipts, gotReceipts)
}
