package itests

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	carutil "github.com/ipld/go-car/util"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-address"

	"github.com/filecoin-project/lotus/chain/stmgr"
	"github.com/filecoin-project/lotus/chain/types/ethtypes"
	lotuscli "github.com/filecoin-project/lotus/cli/lotus"
	"github.com/filecoin-project/lotus/itests/kit"
	"github.com/filecoin-project/lotus/node"
	"github.com/filecoin-project/lotus/node/repo"
)

// TestFEVMEvents does a basic events smoke test.
func TestFEVMEvents(t *testing.T) {
	require := require.New(t)

	kit.QuietMiningLogs()

	blockTime := 100 * time.Millisecond
	client, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(), kit.ThroughRPC())
	ens.InterconnectAll().BeginMining(blockTime)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// install contract
	// See https://github.com/filecoin-project/builtin-actors/blob/next/actors/evm/tests/events.rs#L12
	contractHex, err := os.ReadFile("contracts/events.bin")
	require.NoError(err)

	contract, err := hex.DecodeString(string(contractHex))
	require.NoError(err)

	fromAddr, err := client.WalletDefaultAddress(ctx)
	require.NoError(err)

	result := client.EVM().DeployContract(ctx, fromAddr, contract)

	idAddr, err := address.NewIDAddress(result.ActorID)
	require.NoError(err)
	t.Logf("actor ID address is %s", idAddr)

	var (
		earliest = "earliest"
		latest   = "latest"
	)

	// Install a filter.
	filter, err := client.EthNewFilter(ctx, &ethtypes.EthFilterSpec{
		FromBlock: &earliest,
		ToBlock:   &latest,
	})
	require.NoError(err)

	// No logs yet.
	res, err := client.EthGetFilterLogs(ctx, filter)
	require.NoError(err)
	require.Empty(res.Results)

	// log a zero topic event with data
	ret, err := client.EVM().InvokeSolidity(ctx, fromAddr, idAddr, []byte{0x00, 0x00, 0x00, 0x00}, nil)
	require.NoError(err)
	require.True(ret.Receipt.ExitCode.IsSuccess(), "contract execution failed")
	require.NotNil(ret.Receipt.EventsRoot)

	// log a zero topic event with no data, which is an event with no entries
	ret, err = client.EVM().InvokeSolidity(ctx, fromAddr, idAddr, []byte{0x00, 0x00, 0x00, 0x01}, nil)
	require.NoError(err)
	require.True(ret.Receipt.ExitCode.IsSuccess(), "contract execution failed")
	events := client.EVM().LoadEvents(ctx, *ret.Receipt.EventsRoot)
	require.Len(events, 1)
	require.Empty(events[0].Entries)
	noDataMsg := ret.Message

	// log a four topic event with data
	ret, err = client.EVM().InvokeSolidity(ctx, fromAddr, idAddr, []byte{0x00, 0x00, 0x00, 0x02}, nil)
	require.NoError(err)
	require.True(ret.Receipt.ExitCode.IsSuccess(), "contract execution failed")

	// The no-data log is served from the chain index like any other, as a log
	// with no topics and empty data
	noDataHash, err := client.EthGetTransactionHashByCid(ctx, noDataMsg)
	require.NoError(err)
	require.NotNil(noDataHash)
	receipt, err := client.EthGetTransactionReceipt(ctx, *noDataHash)
	require.NoError(err)
	require.NotNil(receipt)
	require.Len(receipt.Logs, 1)
	require.Empty(receipt.Logs[0].Topics)
	require.Empty(receipt.Logs[0].Data)

	noDataBlock := receipt.BlockNumber.Hex()
	logs, err := client.EthGetLogs(ctx, &ethtypes.EthFilterSpec{FromBlock: &noDataBlock, ToBlock: &noDataBlock})
	require.NoError(err)
	require.Len(logs.Results, 1)
	logJSON, err := json.Marshal(logs.Results[0])
	require.NoError(err)
	var noDataLog ethtypes.EthLog
	require.NoError(json.Unmarshal(logJSON, &noDataLog))
	require.Equal(*noDataHash, noDataLog.TransactionHash)
	require.Empty(noDataLog.Topics)
	require.Empty(noDataLog.Data)
}

func TestFEVMEventsBackfillFromSnapshot(t *testing.T) {
	kit.QuietMiningLogs()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	source, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(), kit.ThroughRPC(), kit.WithEthRPC())
	miners := ens.InterconnectAll().BeginMining(100 * time.Millisecond)
	sender, contract := source.EVM().DeployContractFromFilename(ctx, "contracts/events.bin")
	event, err := source.EVM().InvokeSolidity(ctx, sender, contract, []byte{0, 0, 0, 2}, nil)
	require.NoError(t, err)
	require.True(t, event.Receipt.ExitCode.IsSuccess())
	require.NotNil(t, event.Receipt.EventsRoot)

	execution, err := source.ChainGetTipSet(ctx, event.TipSet)
	require.NoError(t, err)
	inclusion, err := source.ChainGetTipSet(ctx, execution.Parents())
	require.NoError(t, err)
	tipsetCID, err := inclusion.Key().Cid()
	require.NoError(t, err)
	blockHash, err := ethtypes.EthHashFromCid(tipsetCID)
	require.NoError(t, err)
	filter := &ethtypes.EthFilterSpec{BlockHash: &blockHash}
	want, err := source.EthGetLogs(ctx, filter)
	require.NoError(t, err)
	require.Len(t, want.Results, 1)

	head, err := source.ChainHead(ctx)
	require.NoError(t, err)
	snapshot, err := source.ChainExport(ctx, head.Height()-inclusion.Height()+1, true, head.Key())
	require.NoError(t, err)
	var car bytes.Buffer
	complete := false
	for chunk := range snapshot {
		if len(chunk) == 0 {
			complete = true
		}
		_, err := car.Write(chunk)
		require.NoError(t, err)
	}
	require.True(t, complete, "snapshot export did not complete")
	miners[0].Stop()

	repos := t.TempDir()
	for _, tc := range []struct {
		name         string
		withReceipts bool
	}{
		{name: "standard snapshot"},
		{name: "receipts without events and cached state", withReceipts: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := bytes.NewBuffer(bytes.Clone(car.Bytes()))
			if tc.withReceipts {
				receipts := execution.ParentMessageReceipts()
				raw, err := source.ChainReadObj(ctx, receipts)
				require.NoError(t, err)
				require.NoError(t, carutil.LdWrite(snapshot, receipts.Bytes(), raw))
			}

			path := filepath.Join(t.TempDir(), "snapshot.car")
			require.NoError(t, os.WriteFile(path, snapshot.Bytes(), 0600))
			repoDir, err := os.MkdirTemp(repos, "imported-")
			require.NoError(t, err)
			r, err := repo.NewFS(repoDir)
			require.NoError(t, err)
			require.NoError(t, r.Init(repo.FullNode))
			require.NoError(t, lotuscli.ImportChain(ctx, r, path, true))

			var imported kit.TestFullNode
			ens.FullNode(&imported, kit.WithFullNodeRepo(r), kit.ThroughRPC(), kit.WithEthRPC(), kit.ConstructorOpts(
				node.Override(node.WarmHeightIndexKey, func(sm *stmgr.StateManager) error {
					if tc.withReceipts {
						_, _, err := sm.TipSetState(ctx, inclusion)
						return err
					}
					return nil
				}),
			)).Start()

			_, err = imported.EthGetLogs(ctx, filter)
			require.ErrorContains(t, err, "not found in index")
			hasEvent, err := imported.ChainHasObj(ctx, *event.Receipt.EventsRoot)
			require.NoError(t, err)
			require.False(t, hasEvent)

			_, err = imported.ChainValidateIndex(ctx, inclusion.Height(), false)
			require.Error(t, err)
			hasEvent, err = imported.ChainHasObj(ctx, *event.Receipt.EventsRoot)
			require.NoError(t, err)
			require.False(t, hasEvent, "validation without backfill must not replay the snapshot tipset")

			result, err := imported.ChainValidateIndex(ctx, inclusion.Height(), true)
			require.NoError(t, err)
			require.True(t, result.Backfilled)
			require.EqualValues(t, 1, result.IndexedEventsCount)
			logs, err := imported.EthGetLogs(ctx, filter)
			require.NoError(t, err)
			require.Equal(t, want.Results, logs.Results)

			block := ethtypes.EthUint64(inclusion.Height()).Hex()
			logs, err = imported.EthGetLogs(ctx, &ethtypes.EthFilterSpec{FromBlock: &block, ToBlock: &block})
			require.NoError(t, err)
			require.Equal(t, want.Results, logs.Results)

			child := ethtypes.EthUint64(execution.Height()).Hex()
			_, err = imported.EthGetLogs(ctx, &ethtypes.EthFilterSpec{FromBlock: &block, ToBlock: &child})
			require.ErrorContains(t, err, "not found in index", "backfilling one epoch does not cover its execution epoch")

			result, err = imported.ChainValidateIndex(ctx, inclusion.Height(), true)
			require.NoError(t, err)
			require.False(t, result.Backfilled)
			require.EqualValues(t, 1, result.IndexedEventsCount)
		})
	}
}
