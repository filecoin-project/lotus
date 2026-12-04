package itests

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ipfs/go-datastore"
	cbor "github.com/ipfs/go-ipld-cbor"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	actorstypes "github.com/filecoin-project/go-state-types/actors"
	"github.com/filecoin-project/go-state-types/big"
	init19 "github.com/filecoin-project/go-state-types/builtin/v19/init"
	init20 "github.com/filecoin-project/go-state-types/builtin/v20/init"
	paychtypes "github.com/filecoin-project/go-state-types/builtin/v8/paych"
	"github.com/filecoin-project/go-state-types/exitcode"
	"github.com/filecoin-project/go-state-types/network"

	"github.com/filecoin-project/lotus/api"
	"github.com/filecoin-project/lotus/blockstore"
	"github.com/filecoin-project/lotus/chain/actors"
	"github.com/filecoin-project/lotus/chain/actors/adt"
	"github.com/filecoin-project/lotus/chain/actors/builtin"
	"github.com/filecoin-project/lotus/chain/actors/builtin/paych"
	"github.com/filecoin-project/lotus/chain/consensus/filcns"
	"github.com/filecoin-project/lotus/chain/stmgr"
	"github.com/filecoin-project/lotus/chain/types"
	shedpaych "github.com/filecoin-project/lotus/cmd/lotus-shed/paych"
	"github.com/filecoin-project/lotus/cmd/lotus-shed/shedgen"
	"github.com/filecoin-project/lotus/itests/kit"
)

// NV30 preserves channels already settling and lets holders redeem outstanding vouchers on existing channels.
func TestPaymentChannelsNV30(t *testing.T) {
	kit.QuietMiningLogs()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	const upgradeHeight abi.ChainEpoch = 500
	client, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(), kit.ThroughRPC(),
		kit.UpgradeSchedule(
			stmgr.Upgrade{Network: network.Version29, Height: -1},
			stmgr.Upgrade{Network: network.Version30, Height: upgradeHeight, Migration: filcns.UpgradeActorsV20},
		))
	ens.InterconnectAll().BeginMiningMustPost(20 * time.Millisecond)
	ctx = ens.FailureContext(ctx)
	from := client.DefaultKey.Address
	to, err := client.WalletNew(ctx, types.KTBLS)
	require.NoError(t, err)
	kit.SendFunds(ctx, t, client, to, abi.NewTokenAmount(1e18))
	push := func(msg *types.Message) *api.MsgLookup {
		t.Helper()
		signed, err := client.MpoolPushMessage(ctx, msg, nil)
		require.NoError(t, err)
		result, err := client.WaitMsgResult(ctx, signed.Cid(), 3)
		require.NoError(t, err)
		kit.RequireMessageSuccess(t, result)
		return result
	}
	v19 := paych.Message(actorstypes.Version19, from)
	createChannel := func() address.Address {
		t.Helper()
		msg, err := v19.Create(to, abi.NewTokenAmount(1000))
		require.NoError(t, err)
		var created init19.ExecReturn
		require.NoError(t, created.UnmarshalCBOR(bytes.NewReader(push(msg).Receipt.Return)))
		return created.RobustAddress
	}
	signVoucher := func(v *paychtypes.SignedVoucher) {
		t.Helper()
		payload, err := v.SigningBytes()
		require.NoError(t, err)
		v.Signature, err = client.WalletSign(ctx, from, payload)
		require.NoError(t, err)
	}

	channel := createChannel()
	voucher := &paychtypes.SignedVoucher{
		ChannelAddr: channel, Amount: abi.NewTokenAmount(300), Lane: 42, Nonce: 7,
		MinSettleHeight: upgradeHeight + 50,
	}
	signVoucher(voucher)
	update, err := paych.Message(actorstypes.Version19, to).Update(channel, voucher, nil)
	require.NoError(t, err)
	push(update)
	settle, err := v19.Settle(channel)
	require.NoError(t, err)
	push(settle)

	openChannel := createChannel()
	outstanding := &paychtypes.SignedVoucher{ChannelAddr: openChannel, Amount: abi.NewTokenAmount(450), Lane: 0, Nonce: 1}
	signVoucher(outstanding)
	record := shedgen.PaychChannelInfo{Channel: &openChannel, Vouchers: []*shedgen.PaychVoucherInfo{{Voucher: outstanding}}}
	var stored bytes.Buffer
	require.NoError(t, record.MarshalCBOR(&stored))
	metadata := datastore.NewMapDatastore()
	require.NoError(t, metadata.Put(ctx, datastore.NewKey("/paych/ChannelInfo/5b9dc5e8-5867-4b7a-a887-f6109df4f2d2"), stored.Bytes()))

	before, err := client.ChainHead(ctx)
	require.NoError(t, err)
	require.Less(t, before.Height(), upgradeHeight)
	oldActor, err := client.StateGetActor(ctx, channel, before.Key())
	require.NoError(t, err)
	store := adt.WrapStore(ctx, cbor.NewCborStore(blockstore.NewAPIBlockstore(client)))
	oldState, err := paych.Load(store, oldActor)
	require.NoError(t, err)
	settlingAt, err := oldState.SettlingAt()
	require.NoError(t, err)
	require.Greater(t, settlingAt, upgradeHeight)

	oldCreate, err := paych.Message(actorstypes.Version19, from).Create(to, abi.NewTokenAmount(1000))
	require.NoError(t, err)
	allowed, err := client.StateCall(ctx, oldCreate, before.Key())
	require.NoError(t, err)
	require.Equal(t, exitcode.Ok, allowed.MsgRct.ExitCode, allowed.Error)
	client.WaitTillChain(ctx, kit.HeightAtLeast(upgradeHeight+5))

	create, err := paych.Message(actorstypes.Version20, from).Create(to, abi.NewTokenAmount(1000))
	require.NoError(t, err)
	denied, err := client.StateCall(ctx, create, types.EmptyTSK)
	require.NoError(t, err)
	require.Equal(t, exitcode.ErrForbidden, denied.MsgRct.ExitCode, denied.Error)
	allowed, err = client.StateCall(ctx, oldCreate, before.Key())
	require.NoError(t, err)
	require.Equal(t, exitcode.Ok, allowed.MsgRct.ExitCode, allowed.Error)

	newActor, err := client.StateGetActor(ctx, channel, types.EmptyTSK)
	require.NoError(t, err)
	require.NotEqual(t, oldActor.Code, newActor.Code)
	require.Equal(t, oldActor.Head, newActor.Head)
	require.Equal(t, oldActor.Balance, newActor.Balance)
	newState, err := paych.Load(store, newActor)
	require.NoError(t, err)
	require.Equal(t, actorstypes.Version20, newState.ActorVersion())
	newSettlingAt, err := newState.SettlingAt()
	require.NoError(t, err)
	require.Equal(t, settlingAt, newSettlingAt)
	toSend, err := newState.ToSend()
	require.NoError(t, err)
	require.Equal(t, abi.NewTokenAmount(300), toSend)
	lanes, err := newState.LaneCount()
	require.NoError(t, err)
	require.EqualValues(t, 1, lanes)
	require.NoError(t, newState.ForEachLaneState(func(index uint64, lane paych.LaneState) error {
		require.EqualValues(t, 42, index)
		nonce, err := lane.Nonce()
		require.NoError(t, err)
		require.EqualValues(t, 7, nonce)
		redeemed, err := lane.Redeemed()
		require.NoError(t, err)
		require.Equal(t, abi.NewTokenAmount(300), redeemed)
		return nil
	}))

	initBefore, err := client.StateGetActor(ctx, builtin.InitActorAddr, types.EmptyTSK)
	require.NoError(t, err)
	for _, tc := range []struct {
		name      string
		value     abi.TokenAmount
		malformed bool
	}{{"funded", abi.NewTokenAmount(1000), false}, {"zero", big.Zero(), false}, {"malformed constructor", big.Zero(), true}} {
		t.Run(tc.name, func(t *testing.T) {
			message, err := paych.Message(actorstypes.Version20, from).Create(to, tc.value)
			require.NoError(t, err)
			if tc.malformed {
				code, ok := actors.GetActorCodeID(actorstypes.Version20, "paymentchannel")
				require.True(t, ok)
				message.Params, err = actors.SerializeParams(&init20.ExecParams{CodeCID: code, ConstructorParams: []byte{0xff}})
				require.NoError(t, err)
			}
			// Explicit gas bypasses estimation so rejection is checked in a mined receipt.
			message.GasLimit = 10_000_000
			signed, err := client.MpoolPushMessage(ctx, message, nil)
			require.NoError(t, err)
			result, err := client.WaitMsgResult(ctx, signed.Cid(), 3)
			require.NoError(t, err)
			require.Equal(t, exitcode.ErrForbidden, result.Receipt.ExitCode)
		})
	}
	initAfter, err := client.StateGetActor(ctx, builtin.InitActorAddr, types.EmptyTSK)
	require.NoError(t, err)
	require.Equal(t, initBefore.Head, initAfter.Head)
	require.Equal(t, initBefore.Balance, initAfter.Balance)

	var exported bytes.Buffer
	require.NoError(t, shedpaych.Export(ctx, metadata, openChannel, &exported))
	_, encoded, ok := strings.Cut(strings.TrimSpace(exported.String()), "; ")
	require.True(t, ok, exported.String())
	redeemCID, err := shedpaych.Redeem(ctx, client.FullNode, to, encoded, nil)
	require.NoError(t, err)
	redeemed, err := client.WaitMsgResult(ctx, redeemCID, 3)
	require.NoError(t, err)
	kit.RequireMessageSuccess(t, redeemed)

	v20 := paych.Message(actorstypes.Version20, from)
	settle, err = v20.Settle(openChannel)
	require.NoError(t, err)
	push(settle)
	openActor, err := client.StateGetActor(ctx, openChannel, types.EmptyTSK)
	require.NoError(t, err)
	openState, err := paych.Load(store, openActor)
	require.NoError(t, err)
	openSettlingAt, err := openState.SettlingAt()
	require.NoError(t, err)
	client.WaitTillChain(ctx, kit.HeightAtLeast(max(settlingAt, openSettlingAt)+1))

	for _, sv := range []*paychtypes.SignedVoucher{voucher, outstanding} {
		receiverBalance, err := client.WalletBalance(ctx, to)
		require.NoError(t, err)
		collect, err := v20.Collect(sv.ChannelAddr)
		require.NoError(t, err)
		push(collect)
		paidBalance, err := client.WalletBalance(ctx, to)
		require.NoError(t, err)
		require.Equal(t, sv.Amount, big.Sub(paidBalance, receiverBalance))
		_, err = client.StateGetActor(ctx, sv.ChannelAddr, types.EmptyTSK)
		require.ErrorContains(t, err, "actor not found")
	}
}
