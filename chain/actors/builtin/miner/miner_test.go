package miner

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-state-types/big"
	"github.com/filecoin-project/go-state-types/builtin/v20/reward"
	"github.com/filecoin-project/go-state-types/network"

	"github.com/filecoin-project/lotus/chain/actors/builtin"
)

// A partial stream weight can already exist at NV29, but only NV30 uses it to scale the fee.
func TestContinuedFaultPenaltyAcrossUpgrade(t *testing.T) {
	estimate := builtin.FilterEstimate{
		PositionEstimate: big.Lsh(big.NewInt(1), 128),
		VelocityEstimate: big.Zero(),
	}
	power := big.NewInt(1)
	const weight = reward.Denom / 100 * 65

	fee, err := PledgePenaltyForContinuedFault(network.Version29, estimate, estimate, power, weight)
	require.NoError(t, err)
	require.Equal(t, big.NewInt(10108), fee)

	fee, err = PledgePenaltyForContinuedFault(network.Version30, estimate, estimate, power, weight)
	require.NoError(t, err)
	require.Equal(t, big.NewInt(6570), fee)
}
