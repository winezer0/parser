package python

import "testing"

// TestPythonSourceOperationSlots checks registered callable boundaries and keyword expression bytes.
func TestPythonSourceOperationSlots(t *testing.T) {
	source := []byte("def caller(value, values):\n    target(\"a  b\", second=value, *values)\n")
	facts, err := NewPythonExtractor().SourceOperationSpans("arguments.py", source)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range facts {
		if fact.Text != `target("a  b", second=value, *values)` {
			continue
		}
		if fact.Owner.Type != "function_definition" || !fact.BindingsAvailable || len(fact.Calls) != 1 {
			t.Fatalf("lost callable binding capability: %+v", fact)
		}
		args := fact.Calls[0].Arguments
		if len(args) != 3 || args[0].Expression.Text != `"a  b"` || args[1].Name != "second" || args[1].Expression.Text != "value" || !args[2].Expanded {
			t.Fatalf("lost keyword or expansion identity: %+v", args)
		}
		return
	}
	t.Fatal("call operation unavailable")
}
