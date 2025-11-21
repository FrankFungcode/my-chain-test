package mychaintest_test

import (
	"testing"

	keepertest "my-chain-test/testutil/keeper"
	"my-chain-test/testutil/nullify"
	mychaintest "my-chain-test/x/mychaintest/module"
	"my-chain-test/x/mychaintest/types"

	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params: types.DefaultParams(),

		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.MychaintestKeeper(t)
	mychaintest.InitGenesis(ctx, k, genesisState)
	got := mychaintest.ExportGenesis(ctx, k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	// this line is used by starport scaffolding # genesis/test/assert
}
