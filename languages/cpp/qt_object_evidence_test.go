package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppQtObjectNeedsOwnCodeMarker rejects text and nested class evidence.
func TestCppQtObjectNeedsOwnCodeMarker(t *testing.T) {
	const source = `class CommentOnly { /* Q_OBJECT */ public: int value; };
class StringOnly { public: const char* text = "Q_OBJECT"; };
class Outer { public: class Inner { Q_OBJECT public: int value; }; };
class Real { Q_OBJECT public: int value; };
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCppExtractorWithOptions(options).Extract("qt_evidence.cpp", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, node := range result.Nodes {
			if node.Kind != basetypes.KindType {
				continue
			}
			want := node.Name == "Inner" || node.Name == "Real"
			if got := node.Meta[basetypes.MetaQtObject] == true; got != want {
				t.Errorf("%s QtObject=%t, want %t", node.Name, got, want)
			}
			seen[node.Name] = true
		}
		for _, name := range []string{"CommentOnly", "StringOnly", "Outer", "Inner", "Real"} {
			if !seen[name] {
				t.Errorf("missing class %s", name)
			}
		}
	}
}
