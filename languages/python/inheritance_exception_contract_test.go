package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonInheritanceAndExceptionTargets checks nested type syntax and exception ownership.
func TestPythonInheritanceAndExceptionTargets(t *testing.T) {
	const source = "class Simple(Base):\n    pass\nclass Qualified(pkg.Parent):\n    pass\nclass Generic(Base[T]):\n    pass\nclass Factory(factory.Parent()):\n    pass\ndef raises(error):\n    raise pkg.Failure() from error\ndef raises_instance(error):\n    raise error\ndef raises_attribute():\n    raise pkg.Failure\n"
	result, err := NewPythonExtractor().Extract("inherit.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[basetypes.EdgeKind]map[string]bool{
		basetypes.EdgeExtends: {"Base": false, "Parent": false},
		basetypes.EdgeThrows:  {"Failure": false},
	}
	for _, edge := range result.Edges {
		if targets, ok := want[edge.Kind]; ok {
			name := basetypes.ToNodeFromID(edge.To).Name
			if _, expected := targets[name]; expected {
				targets[name] = true
			}
		}
	}
	for kind, targets := range want {
		for name, seen := range targets {
			if !seen {
				t.Errorf("missing %s target %s", kind, name)
			}
		}
	}
}

// TestPythonUnsupportedBaseExpressionDoesNotInventType checks conservative inheritance.
func TestPythonUnsupportedBaseExpressionDoesNotInventType(t *testing.T) {
	result, err := NewPythonExtractor().Extract("unsupported_base.py", []byte("class Strange(5):\n    pass\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeExtends {
			t.Errorf("numeric base produced type edge %s", edge.To)
		}
	}
}
