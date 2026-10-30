package tsmgr

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// sourceBindingFacts exercises the registered production grammar and extraction pipeline.
func sourceBindingFacts(t *testing.T, extension, source string) []basetypes.SourceOperationFact {
	t.Helper()
	registry := NewRegistry()
	if err := registry.RegisterAll(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := registry.Close(); err != nil {
			t.Error(err)
		}
	})
	extractor, ok := registry.GetByExtension(extension)
	if !ok {
		t.Fatal("grammar unavailable")
	}
	port := extractor.(interface {
		SourceOperationSpans(string, []byte) ([]basetypes.SourceOperationFact, error)
	})
	facts, err := port.SourceOperationSpans("sample"+extension, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	return facts
}

// TestSourceBindingSlots keeps comments out of argument and return slot numbering.
func TestSourceBindingSlots(t *testing.T) {
	source := "package p\nfunc f() {\n a, _ := target(\"safe\", /* input() */ value)\n return /* ignored */ a, value\n}\n"
	facts := sourceBindingFacts(t, ".go", source)
	var assignment, returned basetypes.SourceOperationFact
	for _, fact := range facts {
		if fact.Type == "short_var_declaration" {
			assignment = fact
		}
		if fact.Type == "return_statement" {
			returned = fact
		}
	}
	if len(assignment.Calls) != 1 || len(assignment.Calls[0].Arguments) != 2 {
		t.Fatalf("wrong call shape: %+v", assignment.Calls)
	}
	argument := assignment.Calls[0].Arguments[1]
	if argument.Position != 2 || argument.Expression.Text != "value" {
		t.Fatalf("comment shifted parameter: %+v", argument)
	}
	if len(assignment.Results) != 2 || assignment.Results[0].ReturnPosition != 0 || !assignment.Results[1].Ignored || assignment.Results[1].ReturnPosition != 1 {
		t.Fatalf("wrong receiver slots: %+v", assignment.Results)
	}
	if len(returned.Returns) != 2 || returned.Returns[0].Text != "a" || returned.Returns[1].Text != "value" {
		t.Fatalf("comment shifted returns: %+v", returned.Returns)
	}
	for _, fact := range assignment.Expressions {
		if fact.Text == "input()" || fact.Type == "comment" {
			t.Fatalf("comment occurrence admitted: %+v", fact)
		}
		if string([]byte(source)[fact.StartByte:fact.EndByte]) != fact.Text {
			t.Fatal("expression bytes changed")
		}
	}
	if assignment.Owner.Type != "function_declaration" || assignment.Owner.StartLine != 2 || assignment.Owner.EndLine != 5 {
		t.Fatalf("wrong owner: %+v", assignment.Owner)
	}
}

// TestSourceBindingNamedAndExpanded preserves keyword names and unknown expansion markers.
func TestSourceBindingNamedAndExpanded(t *testing.T) {
	facts := sourceBindingFacts(t, ".py", "def caller(values, value):\n    target(\n        \"safe\", # comment\n        second=value, *values, **values)\n")
	for _, fact := range facts {
		if fact.Type != "call" || !strings.HasPrefix(fact.Text, "target(") {
			continue
		}
		arguments := fact.Calls[0].Arguments
		if len(arguments) != 4 || arguments[1].Name != "second" || arguments[1].Expression.Text != "value" || !arguments[2].Expanded || !arguments[3].Expanded {
			t.Fatalf("lost argument shape: %+v", arguments)
		}
		return
	}
	t.Fatal("target call unavailable")
}

// TestSourceOccurrenceIdentity retains duplicate positions and rejects literal interiors.
func TestSourceOccurrenceIdentity(t *testing.T) {
	source := "package p\nfunc outer() {\n value := source() + source()\n text := `source()`\n _ = func() { nested := source(); _ = nested }\n _, _ = value, text\n}\n"
	facts := sourceBindingFacts(t, ".go", source)
	var positions []uint32
	nested := false
	for _, operation := range facts {
		if operation.Type == "short_var_declaration" && strings.HasPrefix(operation.Text, "value :=") {
			for _, fact := range operation.Expressions {
				if fact.Text == "source()" {
					positions = append(positions, fact.StartByte)
				}
			}
		}
		if strings.HasPrefix(operation.Text, "text :=") {
			for _, fact := range operation.Expressions {
				if fact.Text == "source()" {
					t.Fatal("literal interior admitted")
				}
			}
		}
		if strings.HasPrefix(operation.Text, "nested :=") {
			nested = operation.Owner.Type == "func_literal"
		}
	}
	if len(positions) != 2 || positions[0] == positions[1] || !nested {
		t.Fatalf("lost duplicate or nested ownership: %v nested=%v", positions, nested)
	}
}
