package golang

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestGoArgumentPointerOperations keeps address and dereference effects in argument hints.
func TestGoArgumentPointerOperations(t *testing.T) {
	for _, tc := range []struct{ expression, declared, want string }{
		{"&value", "*Item", "**Item"},
		{"*value", "*Item", "Item"},
		{"*value", "**Item", "*Item"},
		{"&value", "Item", "*Item"},
		{"(value)", "*Item", "*Item"},
	} {
		t.Run(tc.expression+tc.declared, func(t *testing.T) {
			node, src := exprInFunc(t, tc.expression)
			got := goArgumentTypeHint(node, typeEnv{"value": tc.declared}, src, nil)
			if got != tc.want {
				t.Fatalf("argument type=%q, want %q", got, tc.want)
			}
		})
	}
}

// TestGoPointerArgumentCallFacts verifies proven pointer types are preserved by the call metadata emitter.
func TestGoPointerArgumentCallFacts(t *testing.T) {
	node, src := exprInFunc(t, "consume(&value, *value)")
	spec := &tsemitter.EdgeSpec{}
	stampGoArgumentTypes(spec, goDeferredCall{callNode: node}, typeEnv{"value": "*Item"}, src, nil)
	if got := spec.Meta[basetypes.MetaArgTypes]; !reflect.DeepEqual(got, []string{"**Item", "Item"}) {
		t.Fatalf("argument types=%#v", got)
	}
}

// TestGoExpandedArgumentFacts retains the actual slice type and explicit expansion independently of arity.
func TestGoExpandedArgumentFacts(t *testing.T) {
	for _, tc := range []struct {
		expression, want string
		expanded         bool
	}{
		{"consume(values...)", "[]string", true},
		{"consume(values)", "[]string", false},
		{"consume(\"value\")", "string", false},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			node, src := exprInFunc(t, tc.expression)
			spec := &tsemitter.EdgeSpec{}
			stampGoArgumentTypes(spec, goDeferredCall{callNode: node}, typeEnv{"values": "[]string"}, src, nil)
			if !reflect.DeepEqual(spec.Meta[basetypes.MetaArgTypes], []string{tc.want}) {
				t.Fatalf("types=%v want=%s", spec.Meta[basetypes.MetaArgTypes], tc.want)
			}
			got, _ := spec.Meta[basetypes.MetaCallVariadicExpanded].(bool)
			if got != tc.expanded {
				t.Fatalf("expanded=%v want=%v", got, tc.expanded)
			}
		})
	}
}

// TestGoDeclaredArgumentTypes uses visible declaration evidence rather than file-wide names.
func TestGoDeclaredArgumentTypes(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   [][]string
	}{
		{`func use(value *Item) { consume(&value, *value) }`, [][]string{{"**Item", "Item"}}},
		{`func use(first, value *Item) { consume(value) }`, [][]string{{"*Item"}}},
		{`func use(value *Item) { { var value string; consume(value) }; consume(value) }`, [][]string{{"string"}, {"*Item"}}},
		{`func use(value *Item) { { value := unknown(); consume(value) }; consume(value) }`, [][]string{{""}, {"*Item"}}},
		{`func use(value *Item) { if value := unknown(); value != nil { consume(value) }; consume(value) }`, [][]string{{""}, {"*Item"}}},
		{`func use(value *Item) { consume((value)); { consume(value); var value string; consume(value) } }`, [][]string{{"*Item"}, {"*Item"}, {"string"}}},
		{`func use(values ...*Item) { consume(values) }`, [][]string{{"[]*Item"}}},
	} {
		t.Run(tc.source, func(t *testing.T) {
			result, err := NewGoExtractor().Extract("pointer.go", []byte("package demo\ntype Item struct{}\n"+tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var got [][]string
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && result.EdgeTargetIdentity(edge).Name == "consume" {
					hints, _ := edge.Meta[basetypes.MetaArgTypes].([]string)
					got = append(got, hints)
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("hints=%#v, want %#v", got, tc.want)
			}
		})
	}
}
