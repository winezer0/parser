package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/python"
)

// TestPositionalCallArguments preserves ordered literal expansions and unknown grammar boundaries.
func TestPositionalCallArguments(t *testing.T) {
	syntax := SourceBindingSyntax{ArgumentsField: "arguments", NamedArgument: "keyword_argument",
		ExpandedArguments: []string{"list_splat", "dictionary_splat"}, SequenceExpansions: []string{"list_splat"},
		ExpansionSequences: []string{"tuple", "list"}, SequenceSeparator: ","}
	values, ok := PositionalCallArguments(nil, syntax)
	require.False(t, ok)
	require.Nil(t, values)
	for _, tc := range []struct {
		name, source string
		want         []string
		known        bool
	}{
		{"empty", "target()", nil, true},
		{"ordinary", "target(first, second)", []string{"first", "second"}, true},
		{"tuple", "target(*(first, second))", []string{"first", "second"}, true},
		{"list", "target(first, *[second, third])", []string{"first", "second", "third"}, true},
		{"comment", "target(first, # comment\nsecond)", []string{"first", "second"}, true},
		{"named", "target(first=value)", nil, false},
		{"mapping", "target(**kwargs)", nil, false},
		{"unknown", "target(*args)", nil, false},
		{"known prefix", "target(first, *args, second)", []string{"first"}, false},
		{"expanded prefix", "target(*[first, second], *args)", []string{"first", "second"}, false},
		{"named after prefix", "target(first, second=value)", []string{"first"}, false},
		{"nested", "target(*(first, *args))", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parser := tsitter.NewParser()
			t.Cleanup(parser.Close)
			require.NoError(t, parser.SetLanguage(python.GetLanguage()))
			src := []byte(tc.source)
			tree, err := parser.ParseCtx(t.Context(), nil, src)
			require.NoError(t, err)
			t.Cleanup(tree.Close)
			call := firstBindingGrammarNode(tree.RootNode(), "call")
			require.NotNil(t, call)
			values, known := PositionalCallArguments(call, syntax)
			require.Equal(t, tc.known, known)
			var actual []string
			for _, value := range values {
				actual = append(actual, value.Content(src))
			}
			require.Equal(t, tc.want, actual)
			_, known = PositionalCallArguments(call, SourceBindingSyntax{ArgumentsField: "missing"})
			require.False(t, known)
		})
	}
}
