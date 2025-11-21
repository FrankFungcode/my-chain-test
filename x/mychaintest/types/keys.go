package types

const (
	// ModuleName defines the module name
	ModuleName = "mychaintest"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_mychaintest"
)

var (
	ParamsKey = []byte("p_mychaintest")
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}
