package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	keepertest "my-chain-test/testutil/keeper"
	"my-chain-test/x/mychaintest/types"
)

func TestParamsQuery(t *testing.T) {
	keeper, ctx := keepertest.MychaintestKeeper(t)
	params := types.DefaultParams()
	require.NoError(t, keeper.SetParams(ctx, params))

	response, err := keeper.Params(ctx, &types.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, &types.QueryParamsResponse{Params: params}, response)
}
