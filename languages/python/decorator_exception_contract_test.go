package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonDecoratorsAndRaisesChecksOwners checks annotation and exception edges.
func TestPythonDecoratorsAndRaisesChecksOwners(t *testing.T) {
	const source = "@trace(level=2)\ndef run():\n    raise ValueError('bad')\n@scope.audit\nclass Checked:\n    pass\n"
	result, err := NewPythonExtractor().Extract("decorators.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"trace": false, "scope.audit": false, "ValueError": false}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeAnnotated && edge.Kind != basetypes.EdgeThrows {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if _, ok := want[name]; ok {
			want[name] = true
		}
		if name == "trace" && edge.Meta[basetypes.MetaArgs] != "level=2" {
			t.Errorf("decorator args=%v", edge.Meta)
		}
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("missing annotation/exception %s", name)
		}
	}
}

// TestPythonBareReraiseKeepsUnknownException checks missing exception identity.
func TestPythonBareReraiseKeepsUnknownException(t *testing.T) {
	const source = "def reraises():\n    try:\n        work()\n    except Exception:\n        raise\n"
	result, err := NewPythonExtractor().Extract("reraise.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeThrows {
			t.Errorf("bare re-raise invented exception target %s", edge.To)
		}
	}
}
