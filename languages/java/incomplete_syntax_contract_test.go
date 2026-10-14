package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaIncompleteSyntaxDoesNotConfirmFacts checks editor-time partial source.
func TestJavaIncompleteSyntaxDoesNotConfirmFacts(t *testing.T) {
	for _, tc := range []struct {
		name, source string
	}{
		{"unfinished route", `import org.springframework.web.bind.annotation.GetMapping;
class C { @GetMapping(path = VALUE) void run() {`},
		{"unfinished field", `class C { int x; void run() { this.; } }`},
		{"unfinished inheritance", `class C extends { void run() {} }`},
		{"unfinished call", `class C { void run() { unknown( ; } }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewJavaExtractor().Extract("partial.java", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
					t.Errorf("partial source confirmed route: %#v", node)
				}
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeExtends && basetypes.ToNodeFromID(edge.To).Name == "" {
					t.Errorf("partial source confirmed empty superclass: %#v", edge)
				}
			}
		})
	}
}
