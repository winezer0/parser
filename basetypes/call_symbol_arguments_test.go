package basetypes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCallArgumentSymbol(t *testing.T) {
	for _, sample := range []struct {
		name     string
		value    any
		position int
		want     string
		known    bool
	}{
		{"name", []string{"2:CURLOPT_RETURNTRANSFER"}, 2, "CURLOPT_RETURNTRANSFER", true},
		{"persisted", []any{"1:OTHER", "2:NAME"}, 2, "NAME", true},
		{"missing", []string{"1:NAME"}, 2, "", false},
		{"bad position", []string{"0:NAME"}, 0, "", false},
		{"ambiguous", []string{"2:NAME", "2:OTHER"}, 2, "", false},
		{"empty", []string{"2:"}, 2, "", false},
		{"malformed", []string{"2: NAME"}, 2, "", false},
		{"non-string", []any{"2:NAME", 4}, 2, "", false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			value, known := CallArgumentSymbol(map[string]any{MetaCallSymbolArguments: sample.value}, sample.position)
			require.Equal(t, sample.known, known)
			require.Equal(t, sample.want, value)
		})
	}
}

func TestCallArgumentSymbolLexicalState(t *testing.T) {
	for _, sample := range []struct {
		name            string
		symbols, states any
		want            string
		known           bool
	}{
		{"bound", []string{"1:NAME"}, []string{"1:bound"}, LexicalBound, true},
		{"absent persisted", []any{"1:NAME"}, []any{"1:absent"}, LexicalAbsent, true},
		{"unknown", []string{"1:NAME"}, []string{"1:unknown"}, LexicalUnknown, true},
		{"missing name", nil, []string{"1:absent"}, "", false},
		{"duplicate", []string{"1:NAME"}, []string{"1:bound", "1:absent"}, "", false},
		{"invalid", []string{"1:NAME"}, []string{"1:invented"}, "", false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			state, known := CallArgumentSymbolLexicalState(map[string]any{MetaCallSymbolArguments: sample.symbols, MetaCallSymbolLexicalStates: sample.states}, 1)
			require.Equal(t, sample.known, known)
			require.Equal(t, sample.want, state)
		})
	}
}
