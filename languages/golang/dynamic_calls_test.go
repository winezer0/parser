package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

func TestGoReflectionCallEmitsDynamicFact(t *testing.T) {
	src := []byte(`package demo

import "reflect"

func invoke(value reflect.Value) {
	value.MethodByName("Run").Call()
}
`)
	result, err := NewGoExtractor().Extract("invoke.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismReflection) {
			found = edge
			break
		}
	}
	if found == nil {
		t.Fatal("dynamic reflection edge not found")
	}
	fact := dynamicdispatch.FactFromEdge(found)
	if fact.Key != "Run" || fact.KeyKind != basetypes.DynamicKeyLiteral || fact.Mechanism != basetypes.DynamicMechanismReflection {
		t.Fatalf("dynamic fact = %+v", fact)
	}
	if !basetypes.IsUnresolvedTarget(found.To) || found.Origin != basetypes.OriginSpeculative {
		t.Fatalf("dynamic edge = %+v", found)
	}
}

// TestGoReflectionCallPreservesIdentifierKey keeps symbolic reflection keys unresolved but queryable.
func TestGoReflectionCallPreservesIdentifierKey(t *testing.T) {
	src := []byte(`package demo

import "reflect"

func invoke(value reflect.Value, method string) {
	value.MethodByName(method).Call()
}
`)
	result, err := NewGoExtractor().Extract("invoke_identifier.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismReflection) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key == "method" && fact.KeyKind == basetypes.DynamicKeyConstant && basetypes.IsUnresolvedTarget(edge.To) {
			return
		}
	}
	t.Fatal("missing symbolic reflection call")
}

// TestGoMethodByNameKey classifies literal, symbolic, and invalid reflection method keys.
func TestGoMethodByNameKey(t *testing.T) {
	cases := []struct {
		name    string
		expr    string
		key     string
		kind    basetypes.DynamicKeyKind
		matched bool
	}{
		{"literal", `value.MethodByName("Run").Call()`, "Run", basetypes.DynamicKeyLiteral, true},
		{"escaped_literal", `value.MethodByName("Run\\tNow").Call()`, "Run\\tNow", basetypes.DynamicKeyLiteral, true},
		{"identifier", `value.MethodByName(method).Call()`, "method", basetypes.DynamicKeyConstant, true},
		{"numeric", `value.MethodByName(42).Call()`, "", basetypes.DynamicKeyUnknown, false},
		{"unterminated", `value.MethodByName("Run).Call()`, "", basetypes.DynamicKeyUnknown, false},
		{"missing", `value.Call()`, "", basetypes.DynamicKeyUnknown, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key, kind, matched := goMethodByNameKey(tc.expr)
			if key != tc.key || kind != tc.kind || matched != tc.matched {
				t.Fatalf("goMethodByNameKey(%q) = (%q, %q, %t)", tc.expr, key, kind, matched)
			}
		})
	}
}
