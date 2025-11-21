package keeper

import (
	"my-chain-test/x/mychaintest/types"
)

var _ types.QueryServer = Keeper{}
