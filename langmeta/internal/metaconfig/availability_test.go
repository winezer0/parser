package metaconfig

import (
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestCallableAvailabilityValidation preserves constraints and rejects invalid shared catalog metadata.
func TestCallableAvailabilityValidation(t *testing.T) {
	for _, availability := range []basetypes.CallableAvailability{
		{Since: "3.9", Before: "4", Platforms: []string{"linux"}},
		{Since: "v3.9"}, {Since: "4", Before: "3"}, {Platforms: []string{"linux", "linux"}},
	} {
		symbol := SymbolSpec{Package: "demo", Name: "inspect", Kind: "function", Availability: availability}
		values, err := (SymbolCatalog{Symbols: []SymbolSpec{symbol}}).Callables("test")
		if availability.Validate() != nil {
			require.Error(t, err)
			continue
		}
		require.NoError(t, err)
		require.Len(t, values, 1)
		require.Equal(t, availability, values[0].Availability)
	}
}
