package pipeline_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/pipeline"
)

// TestHistoricalSnapshotCallOccurrences independently pins new metadata before historical projection.
func TestHistoricalSnapshotCallOccurrences(t *testing.T) {
	for _, test := range []struct {
		file, source, expression, syntax string
		build                            func() *pipeline.ExtractPipeline
	}{
		{"Main.kt", "fun main() { val value = 1; println(value) }\n", "println(value)", "call_expression", kotlin.NewKotlinExtractor},
		{"main.rs", "fn main() { let value = 1; println!(\"{}\", value); }\n", "println!(\"{}\", value)", "macro_invocation", rust.NewRustExtractor},
	} {
		t.Run(test.file, func(t *testing.T) {
			extractor := test.build()
			t.Cleanup(func() { require.NoError(t, extractor.Close()) })
			result, err := extractor.Extract(test.file, []byte(test.source), nil)
			require.NoError(t, err)
			t.Cleanup(result.Tree.Release)
			var calls []*basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls {
					calls = append(calls, edge)
				}
			}
			require.Len(t, calls, 1)
			span, ok := basetypes.CallSourceSpanFromMeta(calls[0].Meta)
			require.True(t, ok)
			start := strings.Index(test.source, test.expression)
			require.Equal(t, basetypes.SyntaxFact{Type: test.syntax, StartByte: uint32(start), EndByte: uint32(start + len(test.expression)), StartLine: 1, EndLine: 1, StartCol: start + 1, EndCol: start + len(test.expression) + 1}, span)
			wire, err := json.Marshal(calls[0])
			require.NoError(t, err)
			var reopened basetypes.Edge
			require.NoError(t, json.Unmarshal(wire, &reopened))
			again, ok := basetypes.CallSourceSpanFromMeta(reopened.Meta)
			require.True(t, ok)
			require.Equal(t, span, again)
		})
	}
}
