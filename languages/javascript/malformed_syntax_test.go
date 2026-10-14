package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSMalformedExpressionsDoNotConfirmTargets checks recovery near incomplete calls.
func TestJSMalformedExpressionsDoNotConfirmTargets(t *testing.T) {
	cases := []struct {
		name, source string
	}{
		{"missing member", "function run() { const item = new ; item. = 1; }"},
		{"incomplete call", "function run() { missing(,); }"},
		{"incomplete binding", "function run() { const {value: } = source(); }"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractor().Extract("incomplete.js", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge == nil {
					continue
				}
				if edge.Kind == basetypes.EdgeCalls || edge.Kind == basetypes.EdgeInstantiates || edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites {
					if edge.Line <= 0 {
						t.Errorf("edge has no source line: %#v", edge)
					}
					if edge.To != "" && !basetypes.IsUnresolvedTarget(edge.To) && basetypes.ToNodeFromID(edge.To).Name == "" {
						t.Errorf("malformed syntax confirmed an empty target: %#v", edge)
					}
				}
			}
		})
	}
}
