package lexical_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/python"
)

// TestUnderscoreBinding distinguishes ordinary Python identifiers from match wildcards.
func TestUnderscoreBinding(t *testing.T) {
	for _, tc := range []struct {
		source, state string
		line          int
	}{
		{"def f():\n    _ = 0\n    return _\n", basetypes.LexicalBound, 3},
		{"def f():\n    _ = 0\n    del _\n    return _\n", basetypes.LexicalUninitialized, 4},
		{"def f(v):\n    match v:\n        case _:\n            pass\n    return _\n", basetypes.LexicalAbsent, 5},
	} {
		result, err := python.NewPythonExtractor().Extract("underscore.py", []byte(tc.source), nil)
		require.NoError(t, err)
		require.True(t, result.LexicalSnapshot.Complete)
		require.Equal(t, tc.state, result.LexicalIndex.Lookup("_", basetypes.LexicalPosition{Line: tc.line, Column: 12}).State)
	}
}
