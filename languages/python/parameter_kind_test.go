package python

import (
	"fmt"
	"github.com/winezer0/parser/basetypes"
	"slices"
	"testing"
)

// TestPythonParameterKinds preserves positional and keyword declaration boundaries.
func TestPythonParameterKinds(t *testing.T) {
	result, err := NewPythonExtractor().Extract("kinds.py", []byte("def f(a, /, b, *items, c, **options): pass\ndef g(*, d): pass\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam {
			got = append(got, fmt.Sprintf("%s:%v", n.Name, n.Meta[basetypes.MetaParameterKind]))
		}
	}
	want := []string{"a:positional_only", "b:positional_or_keyword", "*items:var_positional", "c:keyword_only", "**options:var_keyword", "d:keyword_only"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("kinds=%v want=%v", got, want)
	}
}
