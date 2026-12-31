package rust

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestRustCatalogExpressionReceivers requires selected imports and declared result types across call chains.
func TestRustCatalogExpressionReceivers(t *testing.T) {
	for _, test := range []struct {
		name, source, receiver string
	}{
		{"factory", `use std::process::Command; fn main(){ Command::new("echo").spawn(); }`, "std::process::Command"},
		{"fluent", `use std::process::Command; fn main(){ Command::new("echo").arg("a").args(["b"]).spawn(); }`, "std::process::Command"},
		{"different package", `use other::process::Command; fn main(){ Command::new("echo").spawn(); }`, ""},
		{"missing factory argument", `use std::process::Command; fn main(){ Command::new().spawn(); }`, ""},
		{"extra factory argument", `use std::process::Command; fn main(){ Command::new("echo", "extra").spawn(); }`, ""},
		{"missing fluent argument", `use std::process::Command; fn main(){ Command::new("echo").arg().spawn(); }`, ""},
		{"unknown method result", `use std::process::Command; fn main(){ Command::new("echo").output().spawn(); }`, ""},
		{"local shadow", `use std::process::Command; fn main(){ struct Command; Command::new("echo").spawn(); }`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewRustExtractor().Extract("chain.rs", []byte(test.source), nil)
			require.NoError(t, err)
			var call *basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && result.EdgeTargetIdentity(edge).Name == "spawn" {
					require.Nil(t, call)
					call = edge
				}
			}
			require.NotNil(t, call)
			target := result.EdgeTargetIdentity(call)
			require.Equal(t, test.receiver, target.TypeName)
			if test.receiver != "" {
				require.Equal(t, basetypes.KindMethod, target.NodeKind)
				require.Equal(t, "Command", call.Meta[basetypes.MetaLexicalName])
				require.Equal(t, basetypes.LexicalBound, call.Meta[basetypes.MetaLexicalState])
				require.Equal(t, "std::process::Command", call.Meta[basetypes.MetaImportPath])
			}
		})
	}
}
