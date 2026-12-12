package kit

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-address"
	actorstypes "github.com/filecoin-project/go-state-types/actors"

	"github.com/filecoin-project/lotus/api"
	"github.com/filecoin-project/lotus/chain/actors"
	"github.com/filecoin-project/lotus/chain/types"
)

// AssertActorType verifies that the supplied address is an actor of the
// specified type (as per its manifest key).
func (f *TestFullNode) AssertActorType(ctx context.Context, addr address.Address, actorType string) {
	// Verify that the actor exists at the supplied address.
	act, err := f.StateGetActor(ctx, addr, types.EmptyTSK)
	require.NoError(f.t, err)

	nv, err := f.StateNetworkVersion(ctx, types.EmptyTSK)
	require.NoError(f.t, err)

	av, err := actorstypes.VersionForNetwork(nv)
	require.NoError(f.t, err)

	codecid, exists := actors.GetActorCodeID(av, actorType)
	require.True(f.t, exists)

	// Check the code CID.
	require.Equal(f.t, codecid, act.Code)
	require.Equal(f.t, actorType, act.Type)
}

func MustActor(ctx context.Context, t *testing.T, node api.FullNode, addr address.Address, tsk types.TipSetKey) *types.Actor {
	t.Helper()
	req := require.New(t)
	actor, err := node.StateGetActor(ctx, addr, tsk)
	req.NoError(err)
	return actor
}
