package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGenericTypeMetadata requires valid named declaration slots for types and receiver methods.
func TestGenericTypeMetadata(t *testing.T) {
	for _, names := range [][]string{nil, {"T", "R"}, {"类型", "T2"}} {
		require.NoError(t, validateTypeParameters(names, "fixture"))
	}
	for _, names := range [][]string{{""}, {"T", "T"}, {"T R"}, {"1T"}, {"?"}} {
		_, err := (SymbolCatalog{Types: []TypeSpec{{Package: "sample", Name: "Fn", TypeParameters: names}}}).NamedTypes("fixture")
		require.Error(t, err)
		_, err = (SymbolCatalog{Symbols: []SymbolSpec{{Package: "sample", Receiver: "List", Name: "map", Kind: string(CallableMethod), TypeParameters: names}}}).Callables("fixture")
		require.Error(t, err)
	}
	_, err := (SymbolCatalog{Symbols: []SymbolSpec{{Package: "sample", Name: "map", Kind: string(CallableFunction), TypeParameters: []string{"T"}}}}).Callables("fixture")
	require.Error(t, err)
}
