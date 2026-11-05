package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestReceiverPackageContract keeps extension receiver ownership separate from its declaring package.
func TestReceiverPackageContract(t *testing.T) {
	for _, name := range []string{"valid", "function", "factory", "missing receiver", "missing package"} {
		t.Run(name, func(t *testing.T) {
			symbol := SymbolSpec{Package: "example.extensions", ReceiverPackage: "example.client", Receiver: "Client", Name: "receive", Kind: string(CallableMethod)}
			switch name {
			case "function":
				symbol.Kind = string(CallableFunction)
			case "factory":
				symbol.Kind = string(CallableFactory)
			case "missing receiver":
				symbol.Receiver = ""
			case "missing package":
				symbol.Package = ""
			}
			entries, err := (SymbolCatalog{Symbols: []SymbolSpec{symbol}}).Callables(name)
			if name != "valid" {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Len(t, entries, 1)
			require.Equal(t, "example.extensions", entries[0].Package)
			require.Equal(t, "example.client", entries[0].ReceiverPackage)
		})
	}
}
