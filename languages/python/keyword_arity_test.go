package python

import (
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestPythonKeywordArity excludes separators and counts required keyword-only arguments.
func TestPythonKeywordArity(t *testing.T) {
	const source = "def keyword(*, required, optional=1): pass\ndef mixed(a, /, b=1, *, required): pass\ndef variadic(*items: str, required, **options: int): pass\nclass C:\n    def method(self, /, *, required): pass\n"
	result, err := NewPythonExtractor().Extract("arity.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"keyword": "1..2", "mixed": "2..3", "variadic": "1..*", "method": "1"}
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if expected, ok := want[n.Name]; ok {
			if n.ArgCount == nil || n.ArgCount.String() != expected {
				t.Errorf("%s arity=%v want=%s", n.Name, n.ArgCount, expected)
			}
			delete(want, n.Name)
		}
	}
	if len(want) > 0 {
		t.Fatalf("missing declarations=%v", want)
	}
}
