package tsmgr

import (
	"reflect"
	"strings"
	"testing"
)

// TestGoMethodAndSpreadSyntax preserves receiver and slice identities without treating ellipsis as unknown unpacking.
func TestGoMethodAndSpreadSyntax(t *testing.T) {
	facts := sourceBindingFacts(t, ".go", "package p\nfunc f() {\n var received = target(value...)\n receiver.Method(value)\n T.Method(receiver, value)\n}\n")
	var got []string
	for _, fact := range facts {
		if strings.HasPrefix(fact.Text, "received =") {
			if len(fact.Results) != 1 || fact.Results[0].Target.Text != "received" {
				t.Fatalf("declaration result missing: %+v", fact.Results)
			}
		}
		if fact.Type != "call_expression" {
			continue
		}
		call := fact.Calls[0]
		got = append(got, call.Call.Text+":"+call.Receiver.Text)
		if call.Call.Text == "target(value...)" && (call.Arguments[0].Expression.Text != "value" || !call.Arguments[0].Variadic || call.Arguments[0].Expanded) {
			t.Fatalf("variadic identity lost: %+v", call.Arguments)
		}
	}
	want := []string{"target(value...):", "receiver.Method(value):receiver", "T.Method(receiver, value):T"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

// TestGoParenthesizedResultBinding accepts only transparent wrappers around a direct call.
func TestGoParenthesizedResultBinding(t *testing.T) {
	for _, test := range []struct {
		name, expression string
		want             bool
	}{
		{name: "direct", expression: "target()", want: true},
		{name: "parenthesized", expression: "(target())", want: true},
		{name: "nested parentheses", expression: "((target()))", want: true},
		{name: "comment", expression: "(/* keep */ target())", want: true},
		{name: "binary value", expression: "(target() + other())"},
		{name: "conversion", expression: "string(target())"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "package p\nfunc f() { received := " + test.expression + " }\n"
			facts := sourceBindingFacts(t, ".go", source)
			for _, fact := range facts {
				if fact.Type != "short_var_declaration" {
					continue
				}
				if !test.want {
					for _, result := range fact.Results {
						if result.Call.Text == "target()" {
							t.Fatalf("nontransparent expression admitted: %+v", result)
						}
					}
					return
				}
				if len(fact.Results) != 1 {
					t.Fatalf("missing direct result: %+v", fact.Results)
				}
				result := fact.Results[0]
				if result.Call.Text != "target()" || result.Target.Text != "received" || result.ReturnPosition != 0 || result.Ignored {
					t.Fatalf("wrong result binding: %+v", result)
				}
				if source[result.Call.StartByte:result.Call.EndByte] != result.Call.Text {
					t.Fatal("call source range changed")
				}
				return
			}
			t.Fatal("assignment unavailable")
		})
	}
}
