package itests

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ipfs/go-cid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	cbg "github.com/whyrusleeping/cbor-gen"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-bitfield"
	"github.com/filecoin-project/go-state-types/abi"
	actorstypes "github.com/filecoin-project/go-state-types/actors"
	"github.com/filecoin-project/go-state-types/big"
	"github.com/filecoin-project/go-state-types/builtin"
	miner11 "github.com/filecoin-project/go-state-types/builtin/v11/miner"
	power11 "github.com/filecoin-project/go-state-types/builtin/v11/power"
	adt11 "github.com/filecoin-project/go-state-types/builtin/v11/util/adt"
	account14 "github.com/filecoin-project/go-state-types/builtin/v14/account"
	miner14 "github.com/filecoin-project/go-state-types/builtin/v14/miner"
	smoothing14 "github.com/filecoin-project/go-state-types/builtin/v14/util/smoothing"
	miner15 "github.com/filecoin-project/go-state-types/builtin/v15/miner"
	init19 "github.com/filecoin-project/go-state-types/builtin/v19/init"
	miner19 "github.com/filecoin-project/go-state-types/builtin/v19/miner"
	smoothing19 "github.com/filecoin-project/go-state-types/builtin/v19/util/smoothing"
	markettypes "github.com/filecoin-project/go-state-types/builtin/v9/market"
	migration "github.com/filecoin-project/go-state-types/builtin/v9/migration/test"
	miner9 "github.com/filecoin-project/go-state-types/builtin/v9/miner"
	verifregst "github.com/filecoin-project/go-state-types/builtin/v9/verifreg"
	"github.com/filecoin-project/go-state-types/crypto"
	"github.com/filecoin-project/go-state-types/exitcode"
	"github.com/filecoin-project/go-state-types/manifest"
	"github.com/filecoin-project/go-state-types/network"
	gstStore "github.com/filecoin-project/go-state-types/store"
	power6 "github.com/filecoin-project/specs-actors/v6/actors/builtin/power"

	"github.com/filecoin-project/lotus/api"
	"github.com/filecoin-project/lotus/blockstore"
	"github.com/filecoin-project/lotus/build"
	"github.com/filecoin-project/lotus/build/buildconstants"
	"github.com/filecoin-project/lotus/chain/actors"
	builtin2 "github.com/filecoin-project/lotus/chain/actors/builtin"
	"github.com/filecoin-project/lotus/chain/actors/builtin/datacap"
	"github.com/filecoin-project/lotus/chain/actors/builtin/market"
	"github.com/filecoin-project/lotus/chain/actors/builtin/miner"
	"github.com/filecoin-project/lotus/chain/actors/builtin/power"
	"github.com/filecoin-project/lotus/chain/actors/builtin/reward"
	"github.com/filecoin-project/lotus/chain/actors/builtin/system"
	"github.com/filecoin-project/lotus/chain/actors/builtin/verifreg"
	"github.com/filecoin-project/lotus/chain/actors/policy"
	"github.com/filecoin-project/lotus/chain/consensus/filcns"
	"github.com/filecoin-project/lotus/chain/state"
	"github.com/filecoin-project/lotus/chain/stmgr"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/chain/types/ethtypes"
	"github.com/filecoin-project/lotus/chain/vm"
	"github.com/filecoin-project/lotus/chain/wallet/key"
	"github.com/filecoin-project/lotus/conformance"
	"github.com/filecoin-project/lotus/itests/kit"
	"github.com/filecoin-project/lotus/node/impl"
)

func TestMigrationNV17(t *testing.T) {
	kit.QuietMiningLogs()

	rootKey, err := key.GenerateKey(types.KTSecp256k1)
	require.NoError(t, err)

	verifier1Key, err := key.GenerateKey(types.KTSecp256k1)
	require.NoError(t, err)

	verifier2Key, err := key.GenerateKey(types.KTSecp256k1)
	require.NoError(t, err)

	verifiedClientKey, err := key.GenerateKey(types.KTBLS)
	require.NoError(t, err)

	bal, err := types.ParseFIL("100fil")
	require.NoError(t, err)

	nv17epoch := abi.ChainEpoch(1000)
	testClient, testMiner, ens := kit.EnsembleMinimal(t, kit.MockProofs(),
		kit.RootVerifier(rootKey, abi.NewTokenAmount(bal.Int64())),
		kit.Account(verifier1Key, abi.NewTokenAmount(bal.Int64())),
		kit.Account(verifier2Key, abi.NewTokenAmount(bal.Int64())),
		kit.Account(verifiedClientKey, abi.NewTokenAmount(bal.Int64())),
		kit.UpgradeSchedule(stmgr.Upgrade{
			Network: network.Version16,
			Height:  -1,
		}, stmgr.Upgrade{
			Network:   network.Version17,
			Height:    nv17epoch,
			Migration: filcns.UpgradeActorsV9,
		},
		))

	ens.InterconnectAll().BeginMining(10 * time.Millisecond)

	clientApi := testClient.FullNode.(*impl.FullNodeAPI)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Before the upgrade, we need to:
	// Setup a verified client
	// Publish (but NOT activate) a verified storage deal from that clien

	// get VRH
	vrh, err := clientApi.StateVerifiedRegistryRootKey(ctx, types.TipSetKey{})
	fmt.Println(vrh.String())
	require.NoError(t, err)

	// import the root key.
	rootAddr, err := clientApi.WalletImport(ctx, &rootKey.KeyInfo)
	require.NoError(t, err)

	// import the verifier's key.
	verifier1Addr, err := clientApi.WalletImport(ctx, &verifier1Key.KeyInfo)
	require.NoError(t, err)

	verifier1IDAddr, err := clientApi.StateLookupID(ctx, verifier1Addr, types.EmptyTSK)
	require.NoError(t, err)

	verifier2Addr, err := clientApi.WalletImport(ctx, &verifier2Key.KeyInfo)
	require.NoError(t, err)

	verifier2IDAddr, err := clientApi.StateLookupID(ctx, verifier2Addr, types.EmptyTSK)
	require.NoError(t, err)

	// import the verified client's key.
	verifiedClientAddr, err := clientApi.WalletImport(ctx, &verifiedClientKey.KeyInfo)
	require.NoError(t, err)

	verifiedClientIDAddr, err := clientApi.StateLookupID(ctx, verifiedClientAddr, types.EmptyTSK)
	require.NoError(t, err)

	params, err := actors.SerializeParams(&verifregst.AddVerifierParams{Address: verifier1Addr, Allowance: big.NewInt(100000000000)})
	require.NoError(t, err)

	msg := &types.Message{
		From:   rootAddr,
		To:     verifreg.Address,
		Method: verifreg.Methods.AddVerifier,
		Params: params,
		Value:  big.Zero(),
	}

	sm, err := clientApi.MpoolPushMessage(ctx, msg, nil)
	require.NoError(t, err, "AddVerifier failed")

	res, err := clientApi.StateWaitMsg(ctx, sm.Cid(), 1, api.LookbackNoLimit, true)
	require.NoError(t, err)
	require.True(t, res.Receipt.ExitCode.IsSuccess())

	params, err = actors.SerializeParams(&verifregst.AddVerifierParams{Address: verifier2Addr, Allowance: big.NewInt(100000000000)})
	require.NoError(t, err)

	msg = &types.Message{
		From:   rootAddr,
		To:     verifreg.Address,
		Method: verifreg.Methods.AddVerifier,
		Params: params,
		Value:  big.Zero(),
	}

	sm, err = clientApi.MpoolPushMessage(ctx, msg, nil)
	require.NoError(t, err, "AddVerifier failed")

	res, err = clientApi.StateWaitMsg(ctx, sm.Cid(), 1, api.LookbackNoLimit, true)
	require.NoError(t, err)
	require.True(t, res.Receipt.ExitCode.IsSuccess())

	// assign datacap to a client
	datacapToAssign := big.NewInt(10000)

	params, err = actors.SerializeParams(&verifregst.AddVerifiedClientParams{Address: verifiedClientAddr, Allowance: datacapToAssign})
	require.NoError(t, err)

	msg = &types.Message{
		From:   verifier1Addr,
		To:     verifreg.Address,
		Method: verifreg.Methods.AddVerifiedClient,
		Params: params,
		Value:  big.Zero(),
	}

	sm, err = clientApi.MpoolPushMessage(ctx, msg, nil)
	require.NoError(t, err)

	res, err = clientApi.StateWaitMsg(ctx, sm.Cid(), 1, api.LookbackNoLimit, true)
	require.NoError(t, err)
	require.True(t, res.Receipt.ExitCode.IsSuccess())

	// check datacap balance
	dc, err := clientApi.StateVerifiedClientStatus(ctx, verifiedClientAddr, types.EmptyTSK)
	require.NoError(t, err)
	require.Equal(t, *dc, datacapToAssign)

	label, err := markettypes.NewLabelFromString("")
	require.NoError(t, err)

	dealProposal := markettypes.DealProposal{
		PieceCID:             migration.MakeCID("1", &markettypes.PieceCIDPrefix),
		PieceSize:            1024,
		Client:               verifiedClientAddr,
		Provider:             testMiner.ActorAddr,
		Label:                label,
		StartEpoch:           nv17epoch + 500,
		EndEpoch:             abi.ChainEpoch(1000_000),
		StoragePricePerEpoch: big.Zero(),
		ProviderCollateral:   big.Zero(),
		ClientCollateral:     big.Zero(),
		VerifiedDeal:         true,
	}

	serializedProposal := new(bytes.Buffer)
	err = dealProposal.MarshalCBOR(serializedProposal)
	require.NoError(t, err)

	sig, err := clientApi.WalletSign(ctx, verifiedClientAddr, serializedProposal.Bytes())
	require.NoError(t, err)

	publishDealParams := markettypes.PublishStorageDealsParams{
		Deals: []markettypes.ClientDealProposal{{
			Proposal: dealProposal,
			ClientSignature: crypto.Signature{
				Type: crypto.SigTypeBLS,
				Data: sig.Data,
			},
		}},
	}

	serializedParams := new(bytes.Buffer)
	require.NoError(t, publishDealParams.MarshalCBOR(serializedParams))

	m, err := clientApi.MpoolPushMessage(ctx, &types.Message{
		To:     builtin.StorageMarketActorAddr,
		From:   testMiner.OwnerKey.Address,
		Value:  types.FromFil(0),
		Method: builtin.MethodsMarket.PublishStorageDeals,
		Params: serializedParams.Bytes(),
	}, nil)
	require.NoError(t, err)

	r, err := clientApi.StateWaitMsg(ctx, m.Cid(), 2, api.LookbackNoLimit, true)
	require.NoError(t, err)
	require.True(t, r.Receipt.ExitCode.IsSuccess())

	ret, err := market.DecodePublishStorageDealsReturn(r.Receipt.Return, network.Version16)
	require.NoError(t, err)
	valid, _, err := ret.IsDealValid(0)
	require.NoError(t, err)
	require.True(t, valid)
	dealIds, err := ret.DealIDs()
	require.NoError(t, err)

	currNV, err := clientApi.StateNetworkVersion(ctx, types.EmptyTSK)
	require.NoError(t, err)
	if currNV >= network.Version17 {
		// if we moved too slowly and are already at v17, abort the test here with "success"
		// it's not actually gonna test what we want, but the alternative is flakiness...
		fmt.Println("early termination -- test reached the migration too quickly!")
		return
	}

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv17epoch+5))

	// Now that we have upgraded, we need to:
	// - confirm that the pending deal state is correct (allocation, entry in market pending allocations, etc.)
	// - activate the deal, confirm it succeeds, and has a corresponding claim

	bs := blockstore.NewAPIBlockstore(testClient)
	ctxStore := gstStore.WrapBlockStore(ctx, bs)

	currTs, err := clientApi.ChainHead(ctx)
	require.NoError(t, err)

	newStateTree, err := state.LoadStateTree(ctxStore, currTs.Blocks()[0].ParentStateRoot)
	require.NoError(t, err)

	datacapAct, err := newStateTree.GetActor(builtin.DatacapActorAddr)
	require.NoError(t, err)

	datacapSt, err := datacap.Load(ctxStore, datacapAct)
	require.NoError(t, err)

	ok, dcap, err := datacapSt.VerifiedClientDataCap(verifiedClientIDAddr)
	require.NoError(t, err)

	require.True(t, ok)
	// The client has already spent datacap equal to the deal's size -- this will be found in the VerifiedRegistryActor
	require.Equal(t, big.Sub(datacapToAssign, big.NewIntUnsigned(uint64(dealProposal.PieceSize))), dcap)

	ok, dcap, err = datacapSt.VerifiedClientDataCap(builtin.VerifiedRegistryActorAddr)
	require.NoError(t, err)

	require.True(t, ok)
	require.Equal(t, big.NewIntUnsigned(uint64(dealProposal.PieceSize)), dcap)

	// The deal has a pending allocation
	marketAct, err := newStateTree.GetActor(builtin.StorageMarketActorAddr)
	require.NoError(t, err)

	marketSt, err := market.Load(ctxStore, marketAct)
	require.NoError(t, err)

	allocationId, err := marketSt.GetAllocationIdForPendingDeal(dealIds[0])
	require.NoError(t, err)
	require.Equal(t, verifregst.AllocationId(1), allocationId)

	minerInfo, err := testClient.StateMinerInfo(ctx, testMiner.ActorAddr, types.EmptyTSK)
	require.NoError(t, err)

	spt, err := miner.SealProofTypeFromSectorSize(minerInfo.SectorSize, network.Version17, miner.SealProofVariant_Standard)
	require.NoError(t, err)

	preCommitParams := miner9.PreCommitSectorParams{
		SealProof:     spt,
		SectorNumber:  1000,
		SealedCID:     migration.MakeCID("sector", &miner9.SealedCIDPrefix),
		SealRandEpoch: nv17epoch,
		DealIDs:       dealIds,
		Expiration:    dealProposal.EndEpoch,
	}

	serializedParams = new(bytes.Buffer)
	require.NoError(t, preCommitParams.MarshalCBOR(serializedParams))

	m, err = clientApi.MpoolPushMessage(ctx, &types.Message{
		To:     testMiner.ActorAddr,
		From:   testMiner.OwnerKey.Address,
		Value:  types.FromFil(0),
		Method: builtin.MethodsMiner.PreCommitSector,
		Params: serializedParams.Bytes(),
	}, nil)
	require.NoError(t, err)

	r, err = clientApi.StateWaitMsg(ctx, m.Cid(), 2, api.LookbackNoLimit, true)
	require.NoError(t, err)
	require.True(t, r.Receipt.ExitCode.IsSuccess())

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(r.Height+miner9.PreCommitChallengeDelay+5))

	proveCommitParams := miner9.ProveCommitSectorParams{
		SectorNumber: preCommitParams.SectorNumber,
		Proof:        []byte{0xde, 0xad, 0xbe, 0xef},
	}

	serializedParams = new(bytes.Buffer)
	require.NoError(t, proveCommitParams.MarshalCBOR(serializedParams))

	m, err = clientApi.MpoolPushMessage(ctx, &types.Message{
		To:     testMiner.ActorAddr,
		From:   testMiner.OwnerKey.Address,
		Value:  types.FromFil(0),
		Method: builtin.MethodsMiner.ProveCommitSector,
		Params: serializedParams.Bytes(),
	}, nil)
	require.NoError(t, err)

	r, err = clientApi.StateWaitMsg(ctx, m.Cid(), 2, api.LookbackNoLimit, true)
	require.NoError(t, err)
	require.True(t, r.Receipt.ExitCode.IsSuccess())

	// Yay, the deal has been activated! Let's assert that it has a claim.

	currTs, err = clientApi.ChainHead(ctx)
	require.NoError(t, err)

	newStateTree, err = state.LoadStateTree(ctxStore, currTs.Blocks()[0].ParentStateRoot)
	require.NoError(t, err)

	verifregAct, err := newStateTree.GetActor(builtin.VerifiedRegistryActorAddr)
	require.NoError(t, err)

	verifregSt, err := verifreg.Load(ctxStore, verifregAct)
	require.NoError(t, err)

	claims, err := verifregSt.GetClaims(testMiner.ActorAddr)
	require.NoError(t, err)

	require.Equal(t, len(claims), 1)
	claim, ok := claims[1]
	require.True(t, ok)

	claimerIdAddr, err := address.NewIDAddress(uint64(claim.Client))
	require.NoError(t, err)

	require.Equal(t, verifiedClientIDAddr, claimerIdAddr)

	// And that the deal no longer has a pending allocation

	marketAct, err = newStateTree.GetActor(builtin.StorageMarketActorAddr)
	require.NoError(t, err)

	marketSt, err = market.Load(ctxStore, marketAct)
	require.NoError(t, err)

	allocationId, err = marketSt.GetAllocationIdForPendingDeal(dealIds[0])
	require.NoError(t, err)
	require.Equal(t, verifregst.NoAllocationID, allocationId)

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(dealProposal.StartEpoch+5))

	currTs, err = clientApi.ChainHead(ctx)
	require.NoError(t, err)

	cso, err := clientApi.StateCompute(ctx, currTs.Height(), nil, currTs.Key())
	require.NoError(t, err)

	// cso.Trace[len(cso.Trace) - 1] because Cron is always the last entry in an InvocResult
	// Subcalls [1] because Cron calls Power before Market
	marketCronTrace := cso.Trace[len(cso.Trace)-1].ExecutionTrace.Subcalls[1]
	require.Equal(t, builtin.CronActorAddr, marketCronTrace.Msg.From)
	require.Equal(t, builtin.StorageMarketActorAddr, marketCronTrace.Msg.To)
	require.True(t, marketCronTrace.MsgRct.ExitCode.IsSuccess())

	// Now let's make sure the verified client can still use its balance for new deals

	dealProposal.PieceCID = migration.MakeCID("2", &markettypes.PieceCIDPrefix)
	dealProposal.StartEpoch = currTs.Height() + 1000

	serializedProposal = new(bytes.Buffer)
	err = dealProposal.MarshalCBOR(serializedProposal)
	require.NoError(t, err)

	sig, err = clientApi.WalletSign(ctx, verifiedClientAddr, serializedProposal.Bytes())
	require.NoError(t, err)

	publishDealParams = markettypes.PublishStorageDealsParams{
		Deals: []markettypes.ClientDealProposal{{
			Proposal: dealProposal,
			ClientSignature: crypto.Signature{
				Type: crypto.SigTypeBLS,
				Data: sig.Data,
			},
		}},
	}

	serializedParams = new(bytes.Buffer)
	require.NoError(t, publishDealParams.MarshalCBOR(serializedParams))

	m, err = clientApi.MpoolPushMessage(ctx, &types.Message{
		To:     builtin.StorageMarketActorAddr,
		From:   testMiner.OwnerKey.Address,
		Value:  types.FromFil(0),
		Method: builtin.MethodsMarket.PublishStorageDeals,
		Params: serializedParams.Bytes(),
	}, nil)
	require.NoError(t, err)

	r, err = clientApi.StateWaitMsg(ctx, m.Cid(), 2, api.LookbackNoLimit, true)
	require.NoError(t, err)
	require.True(t, r.Receipt.ExitCode.IsSuccess())

	// Confirm balance was used

	currTs, err = clientApi.ChainHead(ctx)
	require.NoError(t, err)

	newStateTree, err = state.LoadStateTree(ctxStore, currTs.Blocks()[0].ParentStateRoot)
	require.NoError(t, err)

	datacapAct, err = newStateTree.GetActor(builtin.DatacapActorAddr)
	require.NoError(t, err)

	datacapSt, err = datacap.Load(ctxStore, datacapAct)
	require.NoError(t, err)

	ok, dcap, err = datacapSt.VerifiedClientDataCap(verifiedClientIDAddr)
	require.NoError(t, err)

	require.True(t, ok)
	require.Equal(t, big.Sub(datacapToAssign, big.NewIntUnsigned(uint64(dealProposal.PieceSize)*2)), dcap)

	// The new deal's datacap now belongs to the verifreg
	ok, dcap, err = datacapSt.VerifiedClientDataCap(builtin.VerifiedRegistryActorAddr)
	require.NoError(t, err)

	require.True(t, ok)
	require.Equal(t, big.NewIntUnsigned(uint64(dealProposal.PieceSize)), dcap)

	// now let's make sure we can still remove datacap

	removeProposal := verifregst.RemoveDataCapProposal{
		VerifiedClient: verifiedClientIDAddr,
		// TAKE IT ALL AWAY!
		DataCapAmount:     datacapToAssign,
		RemovalProposalID: verifregst.RmDcProposalID{ProposalID: 0},
	}

	buf := bytes.Buffer{}
	buf.WriteString(verifregst.SignatureDomainSeparation_RemoveDataCap)
	require.NoError(t, removeProposal.MarshalCBOR(&buf), "failed to marshal proposal")

	removeProposalSer := buf.Bytes()

	verifier1Sig, err := clientApi.WalletSign(ctx, verifier1Addr, removeProposalSer)
	require.NoError(t, err, "failed to sign proposal")

	removeRequest1 := verifregst.RemoveDataCapRequest{
		Verifier:          verifier1IDAddr,
		VerifierSignature: *verifier1Sig,
	}

	verifier2Sig, err := clientApi.WalletSign(ctx, verifier2Addr, removeProposalSer)
	require.NoError(t, err, "failed to sign proposal")

	removeRequest2 := verifregst.RemoveDataCapRequest{
		Verifier:          verifier2IDAddr,
		VerifierSignature: *verifier2Sig,
	}

	removeDataCapParams := verifregst.RemoveDataCapParams{
		VerifiedClientToRemove: verifiedClientIDAddr,
		DataCapAmountToRemove:  datacapToAssign,
		VerifierRequest1:       removeRequest1,
		VerifierRequest2:       removeRequest2,
	}

	params, aerr := actors.SerializeParams(&removeDataCapParams)
	require.NoError(t, aerr)

	m, err = clientApi.MpoolPushMessage(ctx, &types.Message{
		From:   rootAddr,
		To:     verifreg.Address,
		Method: verifreg.Methods.RemoveVerifiedClientDataCap,
		Params: params,
		Value:  big.Zero(),
	}, nil)
	require.NoError(t, err)

	r, err = clientApi.StateWaitMsg(ctx, m.Cid(), 2, api.LookbackNoLimit, true)
	require.NoError(t, err)
	require.True(t, r.Receipt.ExitCode.IsSuccess())

	dc, err = clientApi.StateVerifiedClientStatus(ctx, verifiedClientIDAddr, types.EmptyTSK)
	require.NoError(t, err)

	require.Nil(t, dc)
}

func TestMigrationNV18(t *testing.T) {
	kit.QuietMiningLogs()

	nv18epoch := abi.ChainEpoch(100)
	testClient, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(),
		kit.UpgradeSchedule(stmgr.Upgrade{
			Network: network.Version17,
			Height:  -1,
		}, stmgr.Upgrade{
			Network:   network.Version18,
			Height:    nv18epoch,
			Migration: filcns.UpgradeActorsV10,
		},
		))

	ens.InterconnectAll().BeginMining(10 * time.Millisecond)

	clientApi := testClient.FullNode.(*impl.FullNodeAPI)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv18epoch+5))

	// Now that we have upgraded, we need to:
	// - the EAM exists, has "empty" state
	// - the EthZeroAddress exists
	// - all actors have nil Address fields

	bs := blockstore.NewAPIBlockstore(testClient)
	ctxStore := gstStore.WrapBlockStore(ctx, bs)

	currTs, err := clientApi.ChainHead(ctx)
	require.NoError(t, err)

	newStateTree, err := state.LoadStateTree(ctxStore, currTs.Blocks()[0].ParentStateRoot)
	require.NoError(t, err)

	require.Equal(t, types.StateTreeVersion5, newStateTree.Version())

	codeIDsv10, ok := actors.GetActorCodeIDsFromManifest(actorstypes.Version10)
	require.True(t, ok)

	// check the EAM actor
	EAMActor, err := newStateTree.GetActor(builtin.EthereumAddressManagerActorAddr)
	require.NoError(t, err)
	require.Equal(t, vm.EmptyObjectCid, EAMActor.Head)
	EAMCodeID, ok := codeIDsv10[manifest.EamKey]
	require.True(t, ok)
	require.Equal(t, EAMCodeID, EAMActor.Code)

	// check the EthZeroAddress
	ethZeroAddr, err := (ethtypes.EthAddress{}).ToFilecoinAddress()
	require.NoError(t, err)
	ethZeroAddrID, err := newStateTree.LookupIDAddress(ethZeroAddr)
	require.NoError(t, err)
	ethZeroActor, err := newStateTree.GetActor(ethZeroAddrID)
	require.NoError(t, err)
	require.True(t, builtin2.IsEthAccountActor(ethZeroActor.Code))
	require.Equal(t, vm.EmptyObjectCid, ethZeroActor.Head)

	// check all actor's Address fields
	require.NoError(t, newStateTree.ForEach(func(address address.Address, actor *types.Actor) error {
		if address != ethZeroAddrID {
			require.Nil(t, actor.DelegatedAddress)
		}
		return nil
	}))
}

func TestMigrationNV19(t *testing.T) {
	kit.QuietMiningLogs()

	blockTime := 5 * time.Millisecond
	nv19epoch := abi.ChainEpoch(100)
	nv20epoch := nv19epoch + builtin.EpochsInDay
	testClient, testMiner, ens := kit.EnsembleMinimal(t, kit.MockProofs(),
		kit.UpgradeSchedule(stmgr.Upgrade{
			Network: network.Version18,
			Height:  -1,
		}, stmgr.Upgrade{
			Network:   network.Version19,
			Height:    nv19epoch,
			Migration: filcns.UpgradeActorsV11,
		}, stmgr.Upgrade{
			Network:   network.Version20,
			Height:    nv20epoch,
			Migration: nil,
		},
		))

	ens.InterconnectAll().BeginMining(blockTime)

	clientApi := testClient.FullNode.(*impl.FullNodeAPI)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv19epoch+5))

	bs := blockstore.NewAPIBlockstore(testClient)
	ctxStore := gstStore.WrapBlockStore(ctx, bs)

	postMigrationTs, err := clientApi.ChainHead(ctx)
	require.NoError(t, err)

	newStateTree, err := state.LoadStateTree(ctxStore, postMigrationTs.Blocks()[0].ParentStateRoot)
	require.NoError(t, err)

	require.Equal(t, types.StateTreeVersion5, newStateTree.Version())

	// Now that we have upgraded, we need to check that:

	// - a PoSt is successfully submitted in nv19
	// - a PoSt is successfully submitted in nv20
	// - all claims in the Power actor are of v1_1 type
	// - the miner's info has been updated to the v1_1 type

	// Wait for an nv19 PoSt

	mi, err := testClient.StateMinerInfo(ctx, testMiner.ActorAddr, types.EmptyTSK)
	require.NoError(t, err)

	wact19, err := testClient.StateGetActor(ctx, mi.Worker, types.EmptyTSK)
	require.NoError(t, err)
	en19 := wact19.Nonce

	// wait for a new message to be sent from worker address, it will be a PoSt

waitForProof19:
	for {
		wact, err := testClient.StateGetActor(ctx, mi.Worker, types.EmptyTSK)
		require.NoError(t, err)
		if wact.Nonce > en19 {
			break waitForProof19
		}

		build.Clock.Sleep(blockTime)
	}

	slm19, err := testClient.StateListMessages(ctx, &api.MessageMatch{To: testMiner.ActorAddr}, types.EmptyTSK, 0)
	require.NoError(t, err)

	pmr19, err := testClient.StateSearchMsg(ctx, types.EmptyTSK, slm19[0], -1, false)
	require.NoError(t, err)

	nv19, err := testClient.StateNetworkVersion(ctx, pmr19.TipSet)
	require.NoError(t, err)
	require.Equal(t, network.Version19, nv19)

	require.True(t, pmr19.Receipt.ExitCode.IsSuccess())

	slmsg19, err := testClient.ChainGetMessage(ctx, slm19[0])
	require.NoError(t, err)

	var params19 miner11.SubmitWindowedPoStParams
	require.NoError(t, params19.UnmarshalCBOR(bytes.NewBuffer(slmsg19.Params)))
	require.Equal(t, abi.RegisteredPoStProof_StackedDrgWindow2KiBV1_1, params19.Proofs[0].PoStProof)

	// Wait for nv20

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv20epoch+5))

	// Wait for an nv20 PoSt

	wact20, err := testClient.StateGetActor(ctx, mi.Worker, types.EmptyTSK)
	require.NoError(t, err)
	en20 := wact20.Nonce

	// wait for a new message to be sent from worker address, it will be a PoSt

waitForProof20:
	for {
		wact, err := testClient.StateGetActor(ctx, mi.Worker, types.EmptyTSK)
		require.NoError(t, err)
		if wact.Nonce > en20 {
			break waitForProof20
		}

		build.Clock.Sleep(blockTime)
	}

	slm20, err := testClient.StateListMessages(ctx, &api.MessageMatch{To: testMiner.ActorAddr}, types.EmptyTSK, 0)
	require.NoError(t, err)

	pmr20, err := testClient.StateSearchMsg(ctx, types.EmptyTSK, slm20[0], -1, false)
	require.NoError(t, err)

	nv20, err := testClient.StateNetworkVersion(ctx, pmr20.TipSet)
	require.NoError(t, err)
	require.Equal(t, network.Version20, nv20)

	require.True(t, pmr20.Receipt.ExitCode.IsSuccess())

	slmsg20, err := testClient.ChainGetMessage(ctx, slm20[0])
	require.NoError(t, err)

	var params20 miner11.SubmitWindowedPoStParams
	require.NoError(t, params20.UnmarshalCBOR(bytes.NewBuffer(slmsg20.Params)))
	require.Equal(t, abi.RegisteredPoStProof_StackedDrgWindow2KiBV1_1, params20.Proofs[0].PoStProof)

	// check claims in the Power actor

	powerActor, err := newStateTree.GetActor(builtin.StoragePowerActorAddr)
	require.NoError(t, err)

	var powerSt power11.State
	require.NoError(t, ctxStore.Get(ctx, powerActor.Head, &powerSt))

	powerClaims, err := adt11.AsMap(ctxStore, powerSt.Claims, builtin.DefaultHamtBitwidth)
	require.NoError(t, err)

	var claim power11.Claim
	require.NoError(t, powerClaims.ForEach(&claim, func(key string) error {
		v1proof, err := claim.WindowPoStProofType.ToV1_1PostProof()
		require.NoError(t, err)

		require.Equal(t, v1proof, claim.WindowPoStProofType)
		return nil
	}))

	// check MinerInfo

	minerInfo, err := testClient.StateMinerInfo(ctx, testMiner.ActorAddr, types.EmptyTSK)
	require.NoError(t, err)

	v1proof, err := minerInfo.WindowPoStProofType.ToV1_1PostProof()
	require.NoError(t, err)

	require.Equal(t, v1proof, minerInfo.WindowPoStProofType)

}

func TestMigrationNV21(t *testing.T) {
	kit.QuietMiningLogs()

	nv21epoch := abi.ChainEpoch(100)
	testClient, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(),
		kit.UpgradeSchedule(stmgr.Upgrade{
			Network: network.Version20,
			Height:  -1,
		}, stmgr.Upgrade{
			Network:   network.Version21,
			Height:    nv21epoch,
			Migration: filcns.UpgradeActorsV12,
		},
		))

	ens.InterconnectAll().BeginMining(10 * time.Millisecond)

	clientApi := testClient.FullNode.(*impl.FullNodeAPI)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv21epoch+5))

	// Now that we have upgraded, we need to verify:
	// - Sector info changes executed successfully
	// - Direct data onboarding correct

	bs := blockstore.NewAPIBlockstore(testClient)
	ctxStore := gstStore.WrapBlockStore(ctx, bs)

	currTs, err := clientApi.ChainHead(ctx)
	require.NoError(t, err)

	newStateTree, err := state.LoadStateTree(ctxStore, currTs.Blocks()[0].ParentStateRoot)
	require.NoError(t, err)

	require.Equal(t, types.StateTreeVersion5, newStateTree.Version())

	// check the system actor
	systemAct, err := newStateTree.GetActor(builtin.SystemActorAddr)
	require.NoError(t, err)

	systemCode, ok := actors.GetActorCodeID(actorstypes.Version12, manifest.SystemKey)
	require.True(t, ok)

	require.Equal(t, systemCode, systemAct.Code)

	systemSt, err := system.Load(ctxStore, systemAct)
	require.NoError(t, err)

	manifest12Cid, ok := actors.GetManifest(actorstypes.Version12)
	require.True(t, ok)

	manifest12, err := actors.LoadManifest(ctx, manifest12Cid, ctxStore)
	require.NoError(t, err)
	require.Equal(t, manifest12.Data, systemSt.GetBuiltinActors())

	// start post migration checks

	//todo @aayush sector info changes

	//todo @zen Direct data onboarding tests

}

func TestMigrationNV23(t *testing.T) {
	kit.QuietMiningLogs()
	f090Addr, err := address.NewIDAddress(90)
	require.NoError(t, err)
	nv23epoch := abi.ChainEpoch(100)
	testClient, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(),
		kit.UpgradeSchedule(stmgr.Upgrade{
			Network: network.Version22,
			Height:  -1,
		}, stmgr.Upgrade{
			Network:   network.Version23,
			Height:    nv23epoch,
			Migration: filcns.UpgradeActorsV14,
		},
		))

	ens.InterconnectAll().BeginMining(10 * time.Millisecond)

	clientApi := testClient.FullNode.(*impl.FullNodeAPI)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv23epoch+5))

	bs := blockstore.NewAPIBlockstore(testClient)
	ctxStore := gstStore.WrapBlockStore(ctx, bs)

	preMigrationTs, err := clientApi.ChainGetTipSetByHeight(ctx, nv23epoch-1, types.EmptyTSK)
	require.NoError(t, err)

	root := preMigrationTs.Blocks()[0].ParentStateRoot
	preStateTree, err := state.LoadStateTree(ctxStore, root)
	require.NoError(t, err)
	require.Equal(t, types.StateTreeVersion5, preStateTree.Version())

	// Check f090 actor before migration
	msigCodeNv22, ok := actors.GetActorCodeID(actorstypes.Version13, manifest.MultisigKey)
	assert.True(t, ok)
	f090ActorPre, err := preStateTree.GetActor(f090Addr)
	require.NoError(t, err)
	require.True(t, f090ActorPre.Code.Equals(msigCodeNv22))

	// Get state after the migration
	postMigrationTs, err := clientApi.ChainHead(ctx)
	require.NoError(t, err)
	postStateTree, err := state.LoadStateTree(ctxStore, postMigrationTs.Blocks()[0].ParentStateRoot)
	require.NoError(t, err)

	// Check the new system actor
	systemAct, err := postStateTree.GetActor(builtin.SystemActorAddr)
	require.NoError(t, err)
	systemCode, ok := actors.GetActorCodeID(actorstypes.Version14, manifest.SystemKey)
	require.True(t, ok)
	require.Equal(t, systemCode, systemAct.Code)

	// Check f090 actor after migration
	f090ActorPost, err := postStateTree.GetActor(f090Addr)
	require.NoError(t, err)
	accountNV23, ok := actors.GetActorCodeID(actorstypes.Version14, manifest.AccountKey)
	assert.True(t, ok)
	require.True(t, f090ActorPost.Code.Equals(accountNV23))
	f090StatePost, err := clientApi.StateReadState(ctx, f090Addr, types.EmptyTSK)
	require.NoError(t, err)
	state := f090StatePost.State.(*account14.State)
	require.Equal(t, state.Address, f090Addr)
}

// NV29 sectors can reach ten years after migration, including one already at its five-year limit.
func TestMigrationNV30SectorLifetime(t *testing.T) {
	const (
		actorYear    abi.ChainEpoch = 1_051_897
		fiveYears                   = 5 * actorYear
		tenYears                    = 10 * actorYear
		upgradeEpoch                = 2 * actorYear
	)
	ctx := t.Context()
	client, provider, _ := kit.EnsembleMinimal(t, kit.MockProofs(), kit.PresealSectors(2), kit.UpgradeSchedule(
		stmgr.Upgrade{Network: network.Version29, Height: -1},
		stmgr.Upgrade{Network: network.Version30, Height: upgradeEpoch, Migration: filcns.UpgradeActorsV20},
	))
	genesis, err := client.ChainGetGenesis(ctx)
	require.NoError(t, err)
	sectors, err := client.StateMinerActiveSectors(ctx, provider.ActorAddr, genesis.Key())
	require.NoError(t, err)
	require.Len(t, sectors, 2)
	a, b := sectors[0], sectors[1]

	sm := client.FullNode.(*impl.FullNodeAPI).StateManager
	root := genesis.ParentState()
	loadMiner := func() miner.State {
		t.Helper()
		act, err := sm.LoadActorRaw(ctx, provider.ActorAddr, root)
		require.NoError(t, err)
		st, err := miner.Load(sm.ChainStore().ActorStore(ctx), act)
		require.NoError(t, err)
		return st
	}
	expirationOf := func(sector *miner.SectorOnChainInfo) abi.ChainEpoch {
		t.Helper()
		stored, err := loadMiner().GetSector(sector.SectorNumber)
		require.NoError(t, err)
		require.NotNil(t, stored)
		return stored.Expiration
	}

	// Execute only the extension messages, treating both sectors as continuously proven between them.
	driver := conformance.NewDriver(ctx, nil, conformance.DriverOpts{})
	extend := func(sector *miner.SectorOnChainInfo, epoch, expiration abi.ChainEpoch) *vm.ApplyRet {
		t.Helper()
		loc, err := loadMiner().FindSector(sector.SectorNumber)
		require.NoError(t, err)
		params, err := actors.SerializeParams(&miner.ExtendSectorExpiration2Params{
			Extensions: []miner.ExpirationExtension2{{
				Deadline:      loc.Deadline,
				Partition:     loc.Partition,
				Sectors:       bitfield.NewFromSet([]uint64{uint64(sector.SectorNumber)}),
				NewExpiration: expiration,
			}},
		})
		require.NoError(t, err)
		owner, err := sm.LoadActorRaw(ctx, provider.OwnerKey.Address, root)
		require.NoError(t, err)
		result, nextRoot, err := driver.ExecuteMessage(sm.ChainStore().StateBlockstore(), conformance.ExecuteMessageParams{
			Preroot:        root,
			Epoch:          epoch,
			NetworkVersion: sm.GetNetworkVersion(ctx, epoch),
			Timestamp:      genesis.MinTimestamp() + uint64(epoch)*buildconstants.BlockDelaySecs,
			CircSupply:     conformance.DefaultCirculatingSupply,
			BaseFee:        conformance.DefaultBaseFee,
			Message: &types.Message{
				From:       provider.OwnerKey.Address,
				To:         provider.ActorAddr,
				Nonce:      owner.Nonce,
				Method:     builtin.MethodsMiner.ExtendSectorExpiration2,
				Params:     params,
				Value:      big.Zero(),
				GasLimit:   buildconstants.BlockGasLimit,
				GasFeeCap:  conformance.DefaultBaseFee,
				GasPremium: big.Zero(),
			},
		})
		require.NoError(t, err)
		root = nextRoot
		return result
	}

	require.NoError(t, extend(a, upgradeEpoch, a.Activation+fiveYears).ActorErr)
	rejected := extend(b, upgradeEpoch, b.Activation+fiveYears+builtin.EpochsInDay)
	require.Equal(t, exitcode.ErrIllegalArgument, rejected.ExitCode)
	require.ErrorContains(t, rejected.ActorErr, fmt.Sprintf("cannot exceed %d after activation", fiveYears))
	require.Equal(t, b.Expiration, expirationOf(b))

	root, err = sm.HandleStateForks(ctx, root, upgradeEpoch, nil, nil)
	require.NoError(t, err)
	require.Equal(t, a.Activation+fiveYears, expirationOf(a))
	require.Equal(t, b.Expiration, expirationOf(b))

	maxExtension, err := policy.GetMaxSectorExpirationExtension(network.Version30)
	require.NoError(t, err)
	for _, sector := range []*miner.SectorOnChainInfo{b, a} {
		epoch := expirationOf(sector) - builtin.EpochsInDay
		require.NoError(t, extend(sector, epoch, epoch+maxExtension).ActorErr)
		require.Equal(t, epoch+1278*builtin.EpochsInDay, expirationOf(sector))
	}

	// At this age even ten years plus a day is within the 1,278-day extension window.
	epoch := b.Activation + 27*actorYear/4
	rejected = extend(b, epoch, b.Activation+tenYears+builtin.EpochsInDay)
	require.Equal(t, exitcode.ErrIllegalArgument, rejected.ExitCode)
	require.ErrorContains(t, rejected.ActorErr, fmt.Sprintf("cannot exceed %d after activation", tenYears))
	for _, sector := range sectors {
		target := sector.Activation + policy.GetSectorMaxLifetime(sector.SealProof, sm.GetNetworkVersion(ctx, epoch))
		require.NoError(t, extend(sector, epoch, target).ActorErr)
		require.Equal(t, sector.Activation+tenYears, expirationOf(sector))
	}
}

func TestMigrationNV30PledgeRampCleanup(t *testing.T) {
	kit.QuietMiningLogs()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	const upgradeEpoch = abi.ChainEpoch(30)
	client, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(), kit.ThroughRPC(),
		kit.UpgradeSchedule(
			stmgr.Upgrade{Network: network.Version29, Height: -1},
			stmgr.Upgrade{
				Network:   network.Version30,
				Height:    upgradeEpoch,
				Migration: filcns.UpgradeActorsV20,
			},
		),
	)
	ens.InterconnectAll().BeginMining(100 * time.Millisecond)

	client.WaitTillChain(ctx, kit.HeightAtLeast(upgradeEpoch+5))
	firstAfter := kit.TipsetAtOrAfter(ctx, t, client, upgradeEpoch+1)
	// A child's parent state includes execution and migrations through its parent tipset.
	post := client.WaitTillChain(ctx, kit.HeightAtLeast(firstAfter.Height()+1))
	pre, err := client.ChainGetTipSetByHeight(ctx, upgradeEpoch-1, post.Key())
	require.NoError(t, err)

	for _, tc := range []struct {
		name         string
		tipset       *types.TipSet
		version      actorstypes.Version
		returnFields uint64
	}{
		{name: "historical v19", tipset: pre, version: actorstypes.Version19, returnFields: 6},
		{name: "migrated v20", tipset: post, version: actorstypes.Version20, returnFields: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decoded, err := client.StateReadState(ctx, power.Address, tc.tipset.Key())
			require.NoError(t, err)
			code, ok := actors.GetActorCodeID(tc.version, manifest.PowerKey)
			require.True(t, ok)
			require.Equal(t, code, decoded.Code)
			fields, ok := decoded.State.(map[string]interface{})
			require.True(t, ok)
			for _, field := range []string{"RampStartEpoch", "RampDurationEpochs"} {
				if tc.version == actorstypes.Version19 {
					require.Contains(t, fields, field)
				} else {
					require.NotContains(t, fields, field)
				}
			}

			result, err := client.StateCall(ctx, &types.Message{
				From:     client.DefaultKey.Address,
				To:       power.Address,
				Method:   power.Methods.CurrentTotalPower,
				Value:    big.Zero(),
				GasLimit: buildconstants.BlockGasLimit,
			}, tc.tipset.Key())
			require.NoError(t, err)
			require.Equal(t, exitcode.Ok, result.MsgRct.ExitCode, result.Error)
			majorType, fieldsCount, err := cbg.CborReadHeader(bytes.NewReader(result.MsgRct.Return))
			require.NoError(t, err)
			require.Equal(t, byte(cbg.MajArray), majorType)
			require.Equal(t, tc.returnFields, fieldsCount)
			requireCompletedRampPledge(ctx, t, client, tc.tipset.Key())
		})
	}
}

func TestGenesisNV30PledgeRampCleanup(t *testing.T) {
	kit.QuietMiningLogs()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	client, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(), kit.ThroughRPC(),
		kit.UpgradeSchedule(stmgr.Upgrade{Network: network.Version30, Height: -1}),
	)
	ens.InterconnectAll().BeginMining(100 * time.Millisecond)
	head := client.WaitTillChain(ctx, kit.HeightAtLeast(5))
	requireCompletedRampPledge(ctx, t, client, head.Key())
}

func requireCompletedRampPledge(ctx context.Context, t *testing.T, client *kit.TestFullNode, tsk types.TipSetKey) {
	t.Helper()
	store := client.Store(ctx)
	powerActor, err := client.StateGetActor(ctx, power.Address, tsk)
	require.NoError(t, err)
	powerState, err := power.Load(store, powerActor)
	require.NoError(t, err)
	powerEstimate, err := powerState.TotalPowerSmoothed()
	require.NoError(t, err)
	rewardActor, err := client.StateGetActor(ctx, reward.Address, tsk)
	require.NoError(t, err)
	rewardState, err := reward.Load(store, rewardActor)
	require.NoError(t, err)
	baselinePower, err := rewardState.ThisEpochBaselinePower()
	require.NoError(t, err)
	rewardEstimate, err := rewardState.ThisEpochRewardSmoothed()
	require.NoError(t, err)
	circulating, err := client.StateVMCirculatingSupplyInternal(ctx, tsk)
	require.NoError(t, err)

	// The v19 implementation at the end of its ramp is an independent reference for v20.
	expectedPledge := func(qaPower abi.StoragePower) abi.TokenAmount {
		return miner19.InitialPledgeForPower(qaPower, baselinePower,
			smoothing19.FilterEstimate(rewardEstimate), smoothing19.FilterEstimate(powerEstimate),
			circulating.FilCirculating, 0, 0)
	}
	const sectorSize = abi.SectorSize(2 << 10)
	pledge, err := client.StateMinerInitialPledgeForSector(ctx, builtin.EpochsInYear, sectorSize, uint64(sectorSize), tsk)
	require.NoError(t, err)
	sectorPledge := expectedPledge(big.NewIntUnsigned(uint64(sectorSize) * 10))
	require.Equal(t, big.Div(big.Mul(sectorPledge, big.NewInt(110)), big.NewInt(100)), pledge)

	params, err := client.StateGetNetworkParams(ctx)
	require.NoError(t, err)
	deposit, err := client.StateMinerCreationDeposit(ctx, tsk)
	require.NoError(t, err)
	require.Equal(t, expectedPledge(big.Div(params.ConsensusMinerMinPower, big.NewInt(10))), deposit)
}

func TestMigrationNV30FilPlusRemoval(t *testing.T) {
	kit.QuietMiningLogs()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const upgradeEpoch abi.ChainEpoch = 100
	client, testMiner, ens := kit.EnsembleMinimal(t, kit.MockProofs(), kit.ThroughRPC(),
		kit.UpgradeSchedule(
			stmgr.Upgrade{Network: network.Version29, Height: -1},
			stmgr.Upgrade{Network: network.Version30, Height: upgradeEpoch, Migration: filcns.UpgradeActorsV20},
		),
	)
	ens.InterconnectAll().BeginMining(100 * time.Millisecond)

	var removed []address.Address
	for _, id := range []uint64{6, 7, 80, 81} {
		addr, err := address.NewIDAddress(id)
		require.NoError(t, err)
		removed = append(removed, addr)
		kit.SendFunds(ctx, t, client, addr, types.FromFil(1))
	}

	deployer, contract, deployerKey := deployFilPlusRemovalContract(ctx, t, client)
	requireFilPlusRemovalContractBalance(ctx, t, client, deployer, contract)
	placeholderKey, _, placeholder := client.EVM().NewAccount()
	kit.SendFunds(ctx, t, client, placeholder, types.FromFil(10))
	client.AssertActorType(ctx, placeholder, manifest.PlaceholderKey)

	proposal, err := client.MsigCreate(ctx, 1, []address.Address{client.DefaultKey.Address}, 0,
		big.Zero(), client.DefaultKey.Address, big.Zero())
	require.NoError(t, err)
	message, err := client.MpoolPushMessage(ctx, &proposal.Message, nil)
	require.NoError(t, err)
	lookup, err := client.WaitMsgResult(ctx, message.Cid(), 3)
	require.NoError(t, err)
	kit.RequireMessageSuccess(t, lookup)
	var multisig init19.ExecReturn
	require.NoError(t, multisig.UnmarshalCBOR(bytes.NewReader(lookup.Receipt.Return)))

	before, err := client.ChainHead(ctx)
	require.NoError(t, err)
	require.Less(t, before.Height(), upgradeEpoch)
	burntBefore, err := client.StateGetActor(ctx, builtin.BurntFundsActorAddr, before.Key())
	require.NoError(t, err)
	removedBalance := big.Zero()
	for _, addr := range removed {
		actor, err := client.StateGetActor(ctx, addr, before.Key())
		require.NoError(t, err)
		require.True(t, actor.Balance.GreaterThanEqual(types.FromFil(1)))
		removedBalance = big.Add(removedBalance, actor.Balance)
	}
	powerBefore, err := client.StateMinerPower(ctx, testMiner.ActorAddr, before.Key())
	require.NoError(t, err)

	client.WaitTillChain(ctx, kit.HeightAtLeast(upgradeEpoch+5))
	after := kit.TipsetAtOrAfter(ctx, t, client, upgradeEpoch+2)
	for _, addr := range removed {
		_, err := client.StateGetActor(ctx, addr, after.Key())
		require.ErrorContains(t, err, "actor not found")
		_, err = client.StateGetActor(ctx, addr, before.Key())
		require.NoError(t, err)
	}
	burntAfter, err := client.StateGetActor(ctx, builtin.BurntFundsActorAddr, after.Key())
	require.NoError(t, err)
	require.Equal(t, big.Add(burntBefore.Balance, removedBalance), burntAfter.Balance)
	powerAfter, err := client.StateMinerPower(ctx, testMiner.ActorAddr, after.Key())
	require.NoError(t, err)
	require.Equal(t, powerBefore.MinerPower, powerAfter.MinerPower)

	for _, addr := range removed {
		result, err := client.StateCall(ctx, &types.Message{
			From: client.DefaultKey.Address, To: addr, Value: big.Zero(), Method: builtin.MethodSend,
		}, after.Key())
		require.NoError(t, err)
		require.Equal(t, exitcode.SysErrInvalidReceiver, result.MsgRct.ExitCode)
	}
	for _, check := range []struct {
		tipset *types.TipSet
		exit   exitcode.ExitCode
	}{
		{before, exitcode.ErrSerialization},
		{after, exitcode.Ok},
	} {
		result, err := client.StateCall(ctx, &types.Message{
			From: client.DefaultKey.Address, To: multisig.IDAddress, Value: big.Zero(),
			Method: builtin.MustGenerateFRCMethodNum("Receive"), Params: []byte{0x80},
		}, check.tipset.Key())
		require.NoError(t, err)
		require.Equal(t, check.exit, result.MsgRct.ExitCode)
	}

	_, err = client.StateVerifiedRegistryRootKey(ctx, before.Key())
	require.NoError(t, err)
	_, err = client.StateVerifiedRegistryRootKey(ctx, after.Key())
	require.ErrorContains(t, err, "actor not found")
	_, err = client.StateGetAllocations(ctx, client.DefaultKey.Address, before.Key())
	require.NoError(t, err)
	_, err = client.StateGetAllocations(ctx, client.DefaultKey.Address, after.Key())
	require.ErrorContains(t, err, "actor not found")
	_, err = client.StateGetClaims(ctx, testMiner.ActorAddr, before.Key())
	require.NoError(t, err)
	_, err = client.StateGetClaims(ctx, testMiner.ActorAddr, after.Key())
	require.ErrorContains(t, err, "actor not found")

	requireFilPlusRemovalContractBalance(ctx, t, client, deployer, contract)
	requireFilPlusRemovalEthSend(ctx, t, client, deployerKey, deployer, 1)
	client.AssertActorType(ctx, placeholder, manifest.PlaceholderKey)
	requireFilPlusRemovalEthSend(ctx, t, client, placeholderKey, placeholder, 0)
	deployer, contract, _ = deployFilPlusRemovalContract(ctx, t, client)
	requireFilPlusRemovalContractBalance(ctx, t, client, deployer, contract)
}

func TestGenesisNV30FilPlusRemoval(t *testing.T) {
	kit.QuietMiningLogs()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rootKey, err := key.GenerateKey(types.KTSecp256k1)
	require.NoError(t, err)
	client, testMiner, ens := kit.EnsembleMinimal(t, kit.MockProofs(), kit.ThroughRPC(),
		kit.RootVerifier(rootKey, big.Zero()), kit.GenesisNetworkVersion(network.Version30))
	ens.InterconnectAll().BeginMining(100 * time.Millisecond)
	client.WaitTillChain(ctx, kit.HeightAtLeast(5))

	for _, id := range []uint64{6, 7, 80, 81} {
		addr, err := address.NewIDAddress(id)
		require.NoError(t, err)
		_, err = client.StateGetActor(ctx, addr, types.EmptyTSK)
		require.ErrorContains(t, err, "actor not found")
	}
	_, err = client.StateLookupID(ctx, rootKey.Address, types.EmptyTSK)
	require.ErrorIs(t, err, &api.ErrActorNotFound{})
	power, err := client.StateMinerPower(ctx, testMiner.ActorAddr, types.EmptyTSK)
	require.NoError(t, err)
	require.True(t, power.MinerPower.RawBytePower.GreaterThan(big.Zero()))
	require.Equal(t, big.Mul(power.MinerPower.RawBytePower, big.NewInt(10)), power.MinerPower.QualityAdjPower)
	pledge, err := client.StateMinerInitialPledgeForSector(ctx, builtin.EpochsInYear, 2<<10, 2<<10, types.EmptyTSK)
	require.NoError(t, err)
	require.True(t, pledge.GreaterThan(big.Zero()))
	deposit, err := client.StateMinerCreationDeposit(ctx, types.EmptyTSK)
	require.NoError(t, err)
	require.True(t, deposit.GreaterThan(big.Zero()))

	deployer, contract, _ := deployFilPlusRemovalContract(ctx, t, client)
	requireFilPlusRemovalContractBalance(ctx, t, client, deployer, contract)
}

func deployFilPlusRemovalContract(ctx context.Context, t *testing.T, client *kit.TestFullNode) (address.Address, address.Address, *key.Key) {
	t.Helper()
	key, ethAddr, deployer := client.EVM().NewAccount()
	kit.SendFunds(ctx, t, client, deployer, types.FromFil(10))
	client.AssertActorType(ctx, deployer, manifest.PlaceholderKey)

	tx := client.EVM().BuildDeployContractTx(ctx, ethAddr, "contracts/SimpleCoin.hex")
	client.EVM().SignTransaction(tx, key.PrivateKey)
	hash := client.EVM().SubmitTransaction(ctx, tx)
	receipt, err := client.EVM().WaitTransaction(ctx, hash)
	require.NoError(t, err)
	require.NotNil(t, receipt)
	require.EqualValues(t, 1, receipt.Status)
	require.NotNil(t, receipt.ContractAddress)
	contract, err := receipt.ContractAddress.ToFilecoinAddress()
	require.NoError(t, err)
	client.AssertActorType(ctx, deployer, manifest.EthAccountKey)
	client.AssertActorType(ctx, builtin.EthereumAddressManagerActorAddr, manifest.EamKey)
	client.AssertActorType(ctx, contract, manifest.EvmKey)
	return deployer, contract, key
}

func requireFilPlusRemovalEthSend(ctx context.Context, t *testing.T, client *kit.TestFullNode, senderKey *key.Key, sender address.Address, nonce uint64) {
	t.Helper()
	ethAddr, err := ethtypes.EthAddressFromFilecoinAddress(sender)
	require.NoError(t, err)
	tx := ethtypes.Eth1559TxArgs{
		ChainID: buildconstants.Eip155ChainId, Nonce: int(nonce), To: &ethAddr,
		Value: big.Zero(), MaxFeePerGas: types.NanoFil, MaxPriorityFeePerGas: big.Zero(), GasLimit: 10_000_000,
		V: big.Zero(), R: big.Zero(), S: big.Zero(),
	}
	client.EVM().SignTransaction(&tx, senderKey.PrivateKey)
	hash := client.EVM().SubmitTransaction(ctx, &tx)
	receipt, err := client.EVM().WaitTransaction(ctx, hash)
	require.NoError(t, err)
	require.NotNil(t, receipt)
	require.EqualValues(t, 1, receipt.Status)
	client.AssertActorType(ctx, sender, manifest.EthAccountKey)
	actor, err := client.StateGetActor(ctx, sender, types.EmptyTSK)
	require.NoError(t, err)
	require.Equal(t, nonce+1, actor.Nonce)
}

func requireFilPlusRemovalContractBalance(ctx context.Context, t *testing.T, client *kit.TestFullNode, deployer, contract address.Address) {
	t.Helper()
	ethAddr, err := ethtypes.EthAddressFromFilecoinAddress(deployer)
	require.NoError(t, err)
	result, _, err := client.EVM().InvokeContractByFuncName(ctx, client.DefaultKey.Address, contract,
		"getBalance(address)", kit.EvmWordBytes(ethAddr[:]))
	require.NoError(t, err)
	require.Equal(t, kit.EvmWordUint64(10000), result)
}

func TestMigrationNV24(t *testing.T) {
	req := require.New(t)

	kit.QuietMiningLogs()

	const (
		nv24epoch               abi.ChainEpoch = 100
		powerRampDurationEpochs uint64         = 200
		blockTime                              = 10 * time.Millisecond
	)
	buildconstants.UpgradeTuktukPowerRampDurationEpochs = powerRampDurationEpochs
	buildconstants.UpgradeTuktukHeight = nv24epoch
	// Pretend that the reserve account started with 1B FIL, so that when calculating the
	// circulating supply we find that the reserve account only has ~300M FIL so there must be ~700M
	// FIL in circulation, which is close to current mainnet supply.
	buildconstants.InitialFilReserved = types.MustParseFIL("1000000000 FIL").Int

	// InitialPledgeMaxPerByte is a little too low for an itest environment so gets in the way of
	// testing the underlying calculation, so we bump it up here so it doesn't interfere.
	miner14.InitialPledgeMaxPerByte = big.Mul(miner14.InitialPledgeMaxPerByte, big.NewInt(10)) // pre migration
	miner15.InitialPledgeMaxPerByte = big.Mul(miner15.InitialPledgeMaxPerByte, big.NewInt(10)) // post migration

	// Observe the rate of change of the pledge calculation during and after the power ramp; change
	// is measured as a difference between the pre-FIP-0081 pledge calculation and the calculation
	// after FIP-0081 has been applied.
	var (
		rateOfChangeDuringRamp []float64
		rateOfChangeAfterRamp  []float64
	)

	testClient, _, ens := kit.EnsembleMinimal(
		t,
		kit.MockProofs(),
		kit.UpgradeSchedule(
			stmgr.Upgrade{
				Network: network.Version23,
				Height:  -1,
			},
			stmgr.Upgrade{
				Network:   network.Version24,
				Height:    nv24epoch,
				Migration: filcns.UpgradeActorsV15,
				PreMigrations: []stmgr.PreMigration{{ // should have no effect on measurements
					PreMigration:    filcns.PreUpgradeActorsV15,
					StartWithin:     nv24epoch / 2,
					DontStartWithin: 2,
					StopWithin:      2,
				}},
				Expensive: true,
			},
		))

	ens.InterconnectAll().BeginMining(blockTime)

	clientApi := testClient.FullNode.(*impl.FullNodeAPI)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Watch the chain and capture the pledge every ~5 epochs to observe the rate of change before,
	// during, and after the FIP-0081 pledge ramp.
	doneCh := make(chan struct{})
	go func() {
		var lastRelativeChange float64
		var lastEpoch abi.ChainEpoch

		start, err := clientApi.ChainHead(ctx)
		assert.NoError(t, err)

		for i := 0; ; i++ {
			head := testClient.WaitTillChain(ctx, kit.HeightAtLeast(start.Height()+abi.ChainEpoch(i*5)))
			if i > 0 && head.Height() == lastEpoch {
				t.Logf("skipping duplicate pledge calculation @%d, slow test runner?", head.Height())
				continue
			}
			lastEpoch = head.Height()

			pledge, err := clientApi.StateMinerInitialPledgeForSector(ctx, abi.ChainEpoch(builtin.EpochsInYear), abi.SectorSize(2<<10), 0, head.Key())
			if err != nil {
				t.Errorf("failed to calculate pledge %d: %s", head.Height(), err)
				break
			}
			preFip0081Pledge := preFip0081StateMinerInitialPledgeForSector(ctx, t, clientApi, abi.ChainEpoch(builtin.EpochsInYear), abi.SectorSize(2<<10), 0, head.Key())

			relativeChange := float64(pledge.Uint64()-preFip0081Pledge.Uint64()) / float64(preFip0081Pledge.Uint64())
			if i > 0 {
				if head.Height() > nv24epoch {
					// We want to see an increasing distance between the pre-FIP-0081 pledge and original pledge
					// calculation, so the relative change should be increasing from the migration onward.
					// This test depends on network power being below baseline, once we are above baseline
					// then the FIP-0081 70/30 split (including ramp) should not differ from the pre-FIP-0081
					// pledge calculation.
					if relativeChange < lastRelativeChange {
						t.Errorf("relative change decreased: %f -> %f @%d", lastRelativeChange, relativeChange, head.Height())
						break
					}
				}

				rateOfChange := relativeChange - lastRelativeChange
				t.Logf("Pledge @%d: %d (pre-fip-0081: %d, rate of change: %f)", head.Height(), pledge.Uint64(), preFip0081Pledge.Uint64(), rateOfChange)
				switch {
				case head.Height() < nv24epoch:
					if rateOfChange != 0 {
						// likely something's wrong with our preFip0081StateMinerInitialPledgeForSector implementation
						t.Errorf("rate of change should be zero before the migration: %f @%d", rateOfChange, head.Height())
						break
					}
				case head.Height() <= nv24epoch+abi.ChainEpoch(powerRampDurationEpochs):
					rateOfChangeDuringRamp = append(rateOfChangeDuringRamp, rateOfChange)
				default:
					rateOfChangeAfterRamp = append(rateOfChangeAfterRamp, rateOfChange)
				}
			}
			lastRelativeChange = relativeChange

			// Observe for another `powerRampDurationEpochs` epochs after the ramp
			if head.Height() > nv24epoch+abi.ChainEpoch(powerRampDurationEpochs*2) {
				break
			}
		}

		close(doneCh)
	}()

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv24epoch+5))

	bs := blockstore.NewAPIBlockstore(testClient)
	ctxStore := gstStore.WrapBlockStore(ctx, bs)

	// Get state before the migration
	preMigrationTs, err := clientApi.ChainGetTipSetByHeight(ctx, nv24epoch-1, types.EmptyTSK)
	req.NoError(err)

	root := preMigrationTs.Blocks()[0].ParentStateRoot
	preStateTree, err := state.LoadStateTree(ctxStore, root)
	req.NoError(err)
	req.Equal(types.StateTreeVersion5, preStateTree.Version())

	// FIP-0081 pledge ramp settings are unset before migration
	powerActor, err := preStateTree.GetActor(builtin.StoragePowerActorAddr)
	req.NoError(err)
	powerState, err := power.Load(ctxStore, powerActor)
	req.NoError(err)
	req.Equal(int64(0), powerState.RampStartEpoch())
	req.Equal(uint64(0), powerState.RampDurationEpochs())

	// Get state after the migration
	postMigrationTs, err := clientApi.ChainHead(ctx)
	req.NoError(err)
	postStateTree, err := state.LoadStateTree(ctxStore, postMigrationTs.Blocks()[0].ParentStateRoot)
	req.NoError(err)

	// Check the new system actor
	systemAct, err := postStateTree.GetActor(builtin.SystemActorAddr)
	req.NoError(err)
	systemCode, ok := actors.GetActorCodeID(actorstypes.Version15, manifest.SystemKey)
	req.True(ok)
	req.Equal(systemCode, systemAct.Code)

	// FIP-0081 pledge ramp settings are set after migration
	powerActor, err = postStateTree.GetActor(builtin.StoragePowerActorAddr)
	req.NoError(err)
	powerState, err = power.Load(ctxStore, powerActor)
	req.NoError(err)
	req.Equal(int64(nv24epoch), powerState.RampStartEpoch())
	req.Equal(powerRampDurationEpochs, powerState.RampDurationEpochs())

	// Sanity check our preFip0081StateMinerInitialPledgeForSector calculation is correct for pre-0081
	preMigrationPledge, err := clientApi.StateMinerInitialPledgeForSector(ctx, abi.ChainEpoch(builtin.EpochsInYear), abi.SectorSize(2<<10), 0, preMigrationTs.Key())
	req.NoError(err)
	preFip0081Pledge := preFip0081StateMinerInitialPledgeForSector(ctx, t, clientApi, abi.ChainEpoch(builtin.EpochsInYear), abi.SectorSize(2<<10), 0, preMigrationTs.Key())
	req.Equal(preFip0081Pledge, preMigrationPledge)

	// Wait for the rate of change calculation to complete
	<-doneCh

	average := func(arr []float64) float64 {
		sum := 0.0
		for _, v := range arr {
			sum += v
		}
		return sum / float64(len(arr))
	}

	avgRateOfChangeDuringRamp := average(rateOfChangeDuringRamp)
	avgRateOfChangeAfterRamp := average(rateOfChangeAfterRamp)
	t.Logf("Average rate of change during ramp: %f", avgRateOfChangeDuringRamp)
	t.Logf("Average rate of change after ramp: %f", avgRateOfChangeAfterRamp)
	req.Less(avgRateOfChangeAfterRamp, avgRateOfChangeDuringRamp)
}

// preFip0081StateMinerInitialPledgeForSector is the same calculation as StateMinerInitialPledgeForSector
// but uses miner14's version of the calculation without the FIP-0081 changes.
func preFip0081StateMinerInitialPledgeForSector(ctx context.Context, t *testing.T, client *impl.FullNodeAPI, sectorDuration abi.ChainEpoch, sectorSize abi.SectorSize, verifiedSize uint64, tsk types.TipSetKey) types.BigInt {
	req := require.New(t)

	bs := blockstore.NewAPIBlockstore(client)
	ctxStore := gstStore.WrapBlockStore(ctx, bs)

	ts, err := client.ChainGetTipSet(ctx, tsk)
	req.NoError(err)

	circSupply, err := client.StateVMCirculatingSupplyInternal(ctx, ts.Key())
	req.NoError(err)

	powerActor, err := client.StateGetActor(ctx, power.Address, ts.Key())
	req.NoError(err)

	powerState, err := power.Load(ctxStore, powerActor)
	req.NoError(err)

	rewardActor, err := client.StateGetActor(ctx, reward.Address, ts.Key())
	req.NoError(err)

	rewardState, err := reward.Load(ctxStore, rewardActor)
	req.NoError(err)

	networkQAPower, err := powerState.TotalPowerSmoothed()
	req.NoError(err)

	verifiedWeight := big.Mul(big.NewIntUnsigned(verifiedSize), big.NewInt(int64(sectorDuration)))
	sectorWeight := builtin2.QAPowerForWeight(sectorSize, sectorDuration, verifiedWeight)

	thisEpochBaselinePower, err := rewardState.(interface {
		ThisEpochBaselinePower() (abi.StoragePower, error)
	}).ThisEpochBaselinePower()
	req.NoError(err)
	thisEpochRewardSmoothed, err := rewardState.(interface {
		ThisEpochRewardSmoothed() (builtin2.FilterEstimate, error)
	}).ThisEpochRewardSmoothed()
	req.NoError(err)

	rewardEstimate := smoothing14.FilterEstimate{
		PositionEstimate: thisEpochRewardSmoothed.PositionEstimate,
		VelocityEstimate: thisEpochRewardSmoothed.VelocityEstimate,
	}
	networkQAPowerEstimate := smoothing14.FilterEstimate{
		PositionEstimate: networkQAPower.PositionEstimate,
		VelocityEstimate: networkQAPower.VelocityEstimate,
	}

	initialPledge := miner14.InitialPledgeForPower(
		sectorWeight,
		thisEpochBaselinePower,
		rewardEstimate,
		networkQAPowerEstimate,
		circSupply.FilCirculating,
	)

	var initialPledgeNum = types.NewInt(110)
	var initialPledgeDen = types.NewInt(100)

	return types.BigDiv(types.BigMul(initialPledge, initialPledgeNum), initialPledgeDen)
}

// TestMigrationNv27StateMinerCreationDepositAPI tests the StateMinerCreationDeposit API functionality across NV27 upgrade
func TestMigrationNv27StateMinerCreationDepositAPI(t *testing.T) {
	kit.QuietMiningLogs()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	nv27epoch := abi.ChainEpoch(100)
	testClient, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(),
		kit.UpgradeSchedule(stmgr.Upgrade{
			Network: network.Version26,
			Height:  -1,
		}, stmgr.Upgrade{
			Network:   network.Version27,
			Height:    nv27epoch,
			Migration: filcns.UpgradeActorsV17,
		},
		))

	// Create a minimal ensemble with one full node
	ens.InterconnectAll().BeginMining(5 * time.Millisecond)

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv27epoch-50))
	deposit, err := testClient.StateMinerCreationDeposit(ctx, types.EmptyTSK)
	require.NoError(t, err)
	require.True(t, deposit.IsZero(), "deposit should be zero")

	testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv27epoch+50))
	deposit, err = testClient.StateMinerCreationDeposit(ctx, types.EmptyTSK)
	require.NoError(t, err)
	require.True(t, deposit.GreaterThan(big.Zero()), "deposit should be greater than zero")
}

// TestMigrationNv27MinerCreationDeposit tests FIP-0077 miner creation deposit validation across NV27 upgrade
func TestMigrationNv27MinerCreationDeposit(t *testing.T) {
	kit.QuietMiningLogs()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	nv27epoch := abi.ChainEpoch(100)
	testClient, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(),
		kit.UpgradeSchedule(stmgr.Upgrade{
			Network: network.Version26,
			Height:  -1,
		}, stmgr.Upgrade{
			Network:   network.Version27,
			Height:    nv27epoch,
			Migration: filcns.UpgradeActorsV17,
		},
		))

	// Create a minimal ensemble with one full node
	ens.InterconnectAll().BeginMining(5 * time.Millisecond)

	runTestFn := func(tc struct {
		name           string
		deposit        big.Int
		expectExitCode exitcode.ExitCode
	}) {
		t.Run(tc.name, func(t *testing.T) {
			// Create owner and worker addresses
			owner, err := testClient.WalletNew(ctx, types.KTSecp256k1)
			require.NoError(t, err)
			worker, err := testClient.WalletNew(ctx, types.KTBLS)
			require.NoError(t, err)

			// Fund the accounts
			fundAmount := big.Add(tc.deposit, types.FromFil(10)) // Ensure enough for any test case
			kit.SendFunds(ctx, t, testClient, owner, fundAmount)
			kit.SendFunds(ctx, t, testClient, worker, fundAmount)

			// Prepare CreateMiner parameters
			params, err := actors.SerializeParams(&power6.CreateMinerParams{
				Owner:               owner,
				Worker:              worker,
				WindowPoStProofType: abi.RegisteredPoStProof_StackedDrgWindow32GiBV1_1,
			})
			require.NoError(t, err)

			// Create the message with test deposit amount
			createMinerMsg := &types.Message{
				To:     power.Address,
				From:   owner,
				Value:  tc.deposit,
				Method: power.Methods.CreateMiner,
				Params: params,
			}

			// Send the message
			signed, err := testClient.MpoolPushMessage(ctx, createMinerMsg, nil)
			if err != nil {
				require.ErrorContains(t, err, tc.expectExitCode.String())
			} else {
				// Wait for the message to be processed
				r, err := testClient.StateWaitMsg(ctx, signed.Cid(), buildconstants.MessageConfidence, api.LookbackNoLimit, true)
				require.NoError(t, err)
				require.Equal(t, tc.expectExitCode, r.Receipt.ExitCode)
			}
		})
	}

	testCasesNv26 := []struct {
		name           string
		deposit        big.Int
		expectExitCode exitcode.ExitCode
	}{
		{
			name:           "NV26_ZeroDeposit_ShouldSucceed",
			deposit:        big.Zero(),
			expectExitCode: exitcode.Ok,
		},
		{
			name:           "NV26_SufficientDeposit_ShouldSucceed",
			deposit:        types.FromFil(1),
			expectExitCode: exitcode.Ok,
		},
	}

	for _, tc := range testCasesNv26 {
		runTestFn(tc)
	}

	testCasesNv27 := []struct {
		name           string
		deposit        big.Int
		expectExitCode exitcode.ExitCode
	}{
		{
			name:           "NV27_ZeroDeposit_ShouldFail",
			deposit:        big.Zero(),
			expectExitCode: exitcode.ErrInsufficientFunds,
		},
		{
			name:           "NV27_SufficientDeposit_ShouldSucceed",
			deposit:        types.FromFil(1),
			expectExitCode: exitcode.Ok,
		},
	}

	head := testClient.WaitTillChain(ctx, kit.HeightAtLeast(nv27epoch+10))
	t.Logf("Testing at height: %d", head.Height())

	for _, tc := range testCasesNv27 {
		runTestFn(tc)
	}
}

func TestMigrationTeepTockFix(t *testing.T) {
	req := require.New(t)

	kit.QuietMiningLogs()

	var (
		nv25Epoch    = abi.ChainEpoch(100)
		nv26Epoch    = nv25Epoch + 100
		teepFixEpoch = nv26Epoch + 100
	)
	const networkName = "testing-fake-proofs"
	buildconstants.UpgradeTockFixHeight = teepFixEpoch // needed to be set for migration to run

	// this is normally done in build/init() but we start (on an untagged compile) as "mainnet",
	// so we need to set it to "testing-fake-proofs" here to make actors.GetActorMetaByCode() return
	// the right thing for our buggy actor codd CIDs.
	buggyMetadata := build.BuggyBuiltinActorsMetadataForNetwork(networkName, actorstypes.Version16)
	for name, c := range buggyMetadata.Actors {
		t.Logf("adding buggy actor @ v%d for %s: %s", actorstypes.Version16, name, c)
		actors.AddActorMeta(name, c, actorstypes.Version16)
	}

	testClient, _, ens := kit.EnsembleMinimal(t,
		kit.MockProofs(),
		kit.NetworkName(networkName),
		kit.UpgradeSchedule(stmgr.Upgrade{
			Network: network.Version24,
			Height:  -1,
		}, stmgr.Upgrade{
			Height:    nv25Epoch,
			Network:   network.Version25,
			Migration: filcns.UpgradeActorsV16,
			Expensive: true,
		}, stmgr.Upgrade{
			Height:    nv26Epoch,
			Network:   network.Version26,
			Migration: nil,
		}, stmgr.Upgrade{
			Height:    teepFixEpoch,
			Network:   network.Version26,
			Migration: filcns.UpgradeActorsV16Fix,
		},
		))

	ens.InterconnectAll().BeginMining(2 * time.Millisecond)

	clientApi := testClient.FullNode.(*impl.FullNodeAPI)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	bs := blockstore.NewAPIBlockstore(testClient)
	ctxStore := gstStore.WrapBlockStore(ctx, bs)

	getManifestForVersion := func(av actorstypes.Version) cid.Cid {
		manifestCid, ok := actors.GetManifest(av)
		req.True(ok)
		return manifestCid
	}

	for upgIdx, upgrade := range []struct {
		epoch       abi.ChainEpoch
		av          actorstypes.Version
		getManifest func(actorstypes.Version) cid.Cid
	}{
		{0, actorstypes.Version15, getManifestForVersion},
		{nv25Epoch, actorstypes.Version16, func(actorstypes.Version) cid.Cid { return buggyMetadata.ManifestCid }},
		{nv26Epoch, actorstypes.Version16, func(actorstypes.Version) cid.Cid { return buggyMetadata.ManifestCid }},
		{teepFixEpoch, actorstypes.Version16, getManifestForVersion},
	} {
		t.Run(fmt.Sprintf("upgrade-%d-at-%d", upgIdx, upgrade.epoch), func(t *testing.T) {
			head := testClient.WaitTillChain(ctx, kit.HeightAtLeast(upgrade.epoch+5))
			t.Logf("Testing at height: %d", head.Height())

			currTs, err := clientApi.ChainHead(ctx)
			req.NoError(err)

			newStateTree, err := state.LoadStateTree(ctxStore, currTs.Blocks()[0].ParentStateRoot)
			req.NoError(err)
			req.Equal(types.StateTreeVersion5, newStateTree.Version())

			systemAct, err := newStateTree.GetActor(builtin.SystemActorAddr)
			req.NoError(err)

			systemSt, err := system.Load(ctxStore, systemAct)
			req.NoError(err)

			manifestCid := upgrade.getManifest(upgrade.av)

			manifestData, err := actors.LoadManifest(ctx, manifestCid, ctxStore)
			req.NoError(err)
			req.Equal(manifestData.Data, systemSt.GetBuiltinActors())

			systemCode, ok := manifestData.Get(manifest.SystemKey)
			req.True(ok)
			req.Equal(systemCode, systemAct.Code)
		})
	}
}

// TestEthCallAcrossExpensiveFork pins down the boundary of the ErrExpensiveFork guard for explicit
// calls (eth_call / StateCall). The guard must refuse a call at the upgrade epoch U (where the
// migration would have to run on demand), but must serve the epoch immediately after it (U+1):
// at U+1 the migrated state is already materialized, so no migration runs.
//
// The migration is wrapped in a counter so the test can prove that serving the U+1 call does not
// re-invoke it.
func TestEthCallAcrossExpensiveFork(t *testing.T) {
	kit.QuietMiningLogs()

	const upgradeHeight = 40

	var migrationRuns atomic.Int64
	countingMigration := func(
		ctx context.Context,
		sm *stmgr.StateManager, cache stmgr.MigrationCache,
		cb stmgr.ExecMonitor,
		oldState cid.Cid,
		height abi.ChainEpoch, ts *types.TipSet,
	) (cid.Cid, error) {
		migrationRuns.Add(1)
		return filcns.UpgradeActorsV18(ctx, sm, cache, cb, oldState, height, ts)
	}

	client, _, ens := kit.EnsembleMinimal(t, kit.MockProofs(), kit.ThroughRPC(),
		kit.UpgradeSchedule(
			stmgr.Upgrade{Network: network.Version27, Height: -1},
			stmgr.Upgrade{
				Network:   network.Version28,
				Height:    upgradeHeight,
				Migration: countingMigration,
				Expensive: true,
			},
		),
	)
	// 100ms (not the usual itest 10ms) so the miner keeps up across the ~60ms migration and does
	// not drop ticks into null rounds around the upgrade epoch, which the assertions below pin to.
	ens.InterconnectAll().BeginMining(100 * time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Deploy a contract well before the upgrade so it exists at U-1, U and U+1.
	ownerAddr, contractAddr := client.EVM().DeployContractFromFilename(ctx, "contracts/SimpleCoin.hex")
	contractEth, err := ethtypes.EthAddressFromFilecoinAddress(contractAddr)
	require.NoError(t, err)

	// Guard the test premise: the contract must be deployed before the upgrade epoch.
	deployedAt, err := client.EthBlockNumber(ctx)
	require.NoError(t, err)
	require.Less(t, int(deployedAt), upgradeHeight, "contract must deploy before the upgrade epoch")

	// getBalance(owner) is a pure read returning a deterministic value, unchanged across the
	// upgrade window (no message touches this contract there).
	data := append(kit.CalcFuncSignature("getBalance(address)"), kit.EvmWordFromAddr(ctx, t, client, ownerAddr)...)
	mkCall := func() ethtypes.EthCall { return ethtypes.EthCall{To: &contractEth, Data: data} }
	at := func(h abi.ChainEpoch) ethtypes.EthBlockNumberOrHash {
		return ethtypes.NewEthBlockNumberOrHashFromNumber(ethtypes.EthUint64(h))
	}

	// Wait until the chain is safely past the upgrade so the migrated state is materialised.
	head := client.WaitTillChain(ctx, kit.HeightAtLeast(upgradeHeight+5))

	// The migration ran while the chain crossed U. Capture the count; the served call below must
	// not change it.
	runsBefore := migrationRuns.Load()
	require.GreaterOrEqual(t, runsBefore, int64(1), "migration should have run while syncing across U")

	// Null rounds can fall on any epoch, so target real tipsets rather than fixed heights. The
	// first non-null tipset after U executes the migration, so its state is post-migration.
	var servedHeight abi.ChainEpoch
	for h := abi.ChainEpoch(upgradeHeight) + 1; h <= head.Height(); h++ {
		ts, err := client.ChainGetTipSetByHeight(ctx, h, head.Key())
		require.NoError(t, err)
		if ts.Height() == h {
			servedHeight = h
			break
		}
	}
	require.NotZero(t, servedHeight, "expected a non-null tipset after the upgrade")

	// The fix under test: a call at the first epoch after the migration must be served, return a
	// correct value, and must NOT re-run the migration.
	got, err := client.EthCall(ctx, mkCall(), at(servedHeight))
	require.NoError(t, err, "eth_call after the upgrade must be served, not refused with ErrExpensiveFork")
	expected, err := hex.DecodeString("0000000000000000000000000000000000000000000000000000000000002710") // getBalance(owner) == 10000
	require.NoError(t, err)
	require.Equal(t, ethtypes.EthBytes(expected), got, "served call must return the correct contract state")
	require.Equal(t, runsBefore, migrationRuns.Load(), "serving a post-migration call must not run the migration")

	// Safety boundary preserved: the upgrade epoch U itself cannot be served, since serving it
	// would require running the migration on demand. The typed error must survive the RPC round
	// trip and decode back to an expensive-fork *api.ErrResourceUnavailable with its epoch.
	_, err = client.EthCall(ctx, mkCall(), at(upgradeHeight))
	require.ErrorIs(t, err, stmgr.ErrExpensiveFork)
	var forkErr *api.ErrResourceUnavailable
	require.ErrorAs(t, err, &forkErr)
	require.Equal(t, abi.ChainEpoch(upgradeHeight), forkErr.Epoch)
	require.Equal(t, runsBefore, migrationRuns.Load(), "the refused call at U must not run the migration either")
}
