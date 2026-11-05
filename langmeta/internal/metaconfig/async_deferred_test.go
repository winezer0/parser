package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestAsyncDeferredContracts validates storage, activation and consumption as separate exclusive contracts.
func TestAsyncDeferredContracts(t *testing.T) {
	max := 1
	for _, test := range []struct {
		name  string
		spec  SymbolSpec
		valid bool
	}{
		{"absent", SymbolSpec{}, true},
		{"factory", SymbolSpec{Kind: "factory", AsyncDeferredCallbackArgument: 1}, true},
		{"start", SymbolSpec{Kind: "method", AsyncStartsReceiver: true}, true},
		{"consume", SymbolSpec{Kind: "method", AsyncReturnsReceiverCallback: true}, true},
		{"unknown signature", SymbolSpec{Kind: "factory", AsyncDeferredCallbackArgument: 2}, false},
		{"negative", SymbolSpec{Kind: "factory", AsyncDeferredCallbackArgument: -1}, false},
		{"function storage", SymbolSpec{Kind: "function", AsyncDeferredCallbackArgument: 1}, false},
		{"mixed lifecycle", SymbolSpec{Kind: "method", AsyncStartsReceiver: true, AsyncReturnsReceiverCallback: true}, false},
		{"function lifecycle", SymbolSpec{Kind: "function", AsyncStartsReceiver: true}, false},
		{"eager payload", SymbolSpec{Kind: "factory", AsyncDeferredCallbackArgument: 1, AsyncPayloadArgument: 1}, false},
		{"eager callback", SymbolSpec{Kind: "factory", AsyncDeferredCallbackArgument: 1, AsyncCallbackArgument: 1}, false},
		{"storage activation", SymbolSpec{Kind: "factory", AsyncDeferredCallbackArgument: 1, AsyncStartsReceiver: true}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := validateAsyncDeferred(test.spec, &basetypes.ArityRange{Min: 1, Max: &max}, "fixture")
			require.Equal(t, test.valid, err == nil)
		})
	}
}
