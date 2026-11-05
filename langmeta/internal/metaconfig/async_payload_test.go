package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestAsyncPayloadArgument validates known and optional argument slots without inventing unknown signatures.
func TestAsyncPayloadArgument(t *testing.T) {
	max := 1
	for _, spec := range []struct {
		name     string
		position int
		arity    *basetypes.ArityRange
		valid    bool
	}{
		{"absent", 0, nil, true}, {"negative", -1, nil, false}, {"unknown", 1, nil, false},
		{"optional", 1, &basetypes.ArityRange{Min: 0, Max: &max}, true},
		{"outside", 2, &basetypes.ArityRange{Min: 1, Max: &max}, false},
		{"variadic", 2, &basetypes.ArityRange{Min: 1}, true},
	} {
		t.Run(spec.name, func(t *testing.T) {
			err := ValidateAsyncPayloadArgument(spec.position, spec.arity, "fixture")
			require.Equal(t, spec.valid, err == nil)
		})
	}
}

// TestAsyncPayloadReceiver accepts only a mutually exclusive method consumption contract.
func TestAsyncPayloadReceiver(t *testing.T) {
	max := 1
	for _, test := range []struct {
		kind     string
		argument int
		valid    bool
	}{{"method", 0, true}, {"function", 0, false}, {"factory", 0, false}, {"method", 1, false}} {
		spec := SymbolSpec{Package: "fixture", Receiver: "Task", Name: "consume", Kind: test.kind,
			Arity: &Arity{Min: 0, Max: &max}, AsyncPayloadReceiver: true, AsyncPayloadArgument: test.argument}
		got, err := (SymbolCatalog{Symbols: []SymbolSpec{spec}}).Callables("fixture")
		require.Equal(t, test.valid, err == nil)
		if test.valid {
			require.True(t, got[0].AsyncPayloadReceiver)
		}
	}
}
