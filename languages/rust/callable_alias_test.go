package rust

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

// TestRustCallableAliasUsesInitializer verifies identity independently of pointer-like variable names.
func TestRustCallableAliasUsesInitializer(t *testing.T) {
	for _, test := range []struct {
		name, body, target string
	}{
		{"pointer-like name", `let callback_fn = run; callback_fn();`, "run"},
		{"ordinary name", `let other = run; other();`, "run"},
		{"alias chain", `let other = run; let callback_fn = other; callback_fn();`, "run"},
		{"shadowed initializer", `let run = || {}; let callback_fn = run; callback_fn();`, "closure"},
		{"mutable initializer", `let mut callback_fn = run; callback_fn = replacement; callback_fn();`, ""},
		{"unknown initializer", `let callback_fn = unknown; callback_fn();`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "fn callback_fn() {} fn other() {} fn run() {} fn replacement() {} fn f() { " + test.body + " }"
			result, err := NewRustExtractor().Extract("alias.rs", []byte(source), nil)
			require.NoError(t, err)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Release)
			}
			calls := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				calls++
				require.Empty(t, dynamicdispatch.FactFromEdge(edge).Mechanism)
				if test.target == "" {
					require.True(t, basetypes.IsUnresolvedTarget(edge.To), "%s %+v", edge.To, edge.Meta)
					continue
				}
				target := result.NodeByID(edge.To)
				require.NotNil(t, target)
				if test.target == "closure" {
					require.Equal(t, basetypes.KindClosure, target.Kind)
				} else {
					require.Equal(t, test.target, target.Name)
				}
			}
			require.Equal(t, 1, calls)
		})
	}
}
