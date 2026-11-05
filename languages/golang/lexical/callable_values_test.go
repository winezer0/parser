package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestCallableLiteralProof checks that writes and address exposure remove the exact initializer proof.
func TestCallableLiteralProof(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		callable   bool
	}{
		{"short literal", "fn := func(x string) string { return x }; use(fn)", true},
		{"var literal", "var fn = func(x string) string { return x }; use(fn)", true},
		{"reassignment", "fn := func(x string) string { return x }; fn = other; use(fn)", false},
		{"short redeclaration", "fn := func(x string) string { return x }; fn, added := other, 1; use(fn); _ = added", false},
		{"address escape", "fn := func(x string) string { return x }; mutate(&fn); use(fn)", false},
		{"nested mutation", "fn := func(x string) string { return x }; mutate(func(){ fn = other }); use(fn)", false},
		{"shadowed mutation", "fn := func(x string) string { return x }; { fn := other; fn = other; use(fn) }; use(fn)", true},
		{"tuple result", "fn, extra := factory(); use(fn); _ = extra", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := Build([]byte("package p\nfunc outer() { "+tc.body+" }\n"), nil)
			require.True(t, facts.Complete)
			_, err := shared.New(facts)
			require.NoError(t, err)
			var selected *basetypes.LexicalBindingFact
			for i := range facts.Bindings {
				if facts.Bindings[i].Name == "fn" && selected == nil {
					selected = &facts.Bindings[i]
				}
			}
			require.NotNil(t, selected)
			require.Equal(t, tc.callable, selected.CallableDeclaration != nil)
			if tc.callable {
				require.Equal(t, basetypes.LexicalPosition{Line: 2, Column: 16 + strings.Index(tc.body, "func(")}, *selected.CallableDeclaration)
				require.True(t, selected.Stable)
			}
		})
	}
}
