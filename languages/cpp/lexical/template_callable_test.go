package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestTemplateCallableSlots keeps the named function visible while isolating dependent lookup.
func TestTemplateCallableSlots(t *testing.T) {
	const source = `template <typename F> int invoke(F callback, int value) { return callback(value); }
int outer() { return invoke([](int value){ return value; }, 1); }`
	facts := Build(parse(t, source), []byte(source))
	index, err := shared.New(facts)
	require.NoError(t, err)
	for _, tc := range []struct{ name, marker, state, kind string }{
		{"invoke", "invoke([]", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"callback", "callback(value)", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"value", "callback(value)", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"dependent", "callback(value)", basetypes.LexicalUnknown, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := index.Lookup(tc.name, pointAt(source, tc.marker))
			require.Equal(t, tc.state, selected.State)
			require.Equal(t, tc.kind, selected.Binding.Kind)
		})
	}
}
