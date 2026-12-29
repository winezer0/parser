package java

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaCallArgumentTypesRetainLexicalArrays checks facts without selecting a cross-file overload.
func TestJavaCallArgumentTypesRetainLexicalArrays(t *testing.T) {
	const source = `class Use {
  void run(String text, Object[] values, Object unknown, Object trailing[], Object[][] matrix) {
    Util.isEmpty(text);
    Util.isEmpty(values);
    Util.isEmpty(unknown);
    Util.isEmpty(null);
    Util.isEmpty("literal");
    { String[] text = null; Util.isEmpty(text); }
    Util.isEmpty(trailing);
    Util.isEmpty(matrix);
  }
}`
	result, err := NewJavaExtractor().Extract("arguments.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int][]string{3: {"String"}, 4: {"Object[]"}, 5: {"Object"}, 6: {""}, 7: {"java.lang.String"}, 8: {"String[]"}, 9: {"Object[]"}, 10: {"Object[][]"}}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "isEmpty" {
			continue
		}
		if !reflect.DeepEqual(edge.Meta[basetypes.MetaArgTypes], want[edge.Line]) {
			t.Errorf("line %d argument types=%#v, want %#v", edge.Line, edge.Meta[basetypes.MetaArgTypes], want[edge.Line])
		}
		seen[edge.Line] = true
	}
	for line := range want {
		if !seen[line] {
			t.Errorf("missing call at line %d", line)
		}
	}
}
