package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	keepertest "my-chain-test/testutil/keeper"
	"my-chain-test/x/mychaintest/types"
)

func TestGetParams(t *testing.T) {
	k, ctx := keepertest.MychaintestKeeper(t)
	params := types.DefaultParams()

	require.NoError(t, k.SetParams(ctx, params))
	require.EqualValues(t, params, k.GetParams(ctx))
}
