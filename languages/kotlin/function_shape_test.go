package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinParamsAndReturns test parameter node and return type metadata
// Note: Kotlin currently stores parameter information in Meta and has not yet emitted the param_of/typed_as/returns edge
func TestKotlinParamsAndReturns(t *testing.T) {
	src := []byte(`fun greet(name: String): String {
    return "Hello, $name!"
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "greet" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'greet' not found")
	}
	// Parameter metadata is stored in meta
	if funcNode.Meta == nil {
		t.Fatal("expected meta on function node")
	}
	params, _ := funcNode.Meta[basetypes.MetaParams].([]string)
	if len(params) != 1 || params[0] != "name" {
		t.Errorf("expected params [name], got %#v", params)
	}
	retType, _ := funcNode.Meta[basetypes.MetaReturnType].(string)
	if retType != "String" {
		t.Errorf("expected return_type String, got %q", retType)
	}
}

// TestKotlinInheritance tests inheritance and implementation edges
func TestKotlinInheritance(t *testing.T) {
	src := []byte(`open class Base
class Derived : Base()
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasExtends bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeExtends {
			hasExtends = true
			break
		}
	}
	if !hasExtends {
		t.Error("expected extends edge for class inheritance")
	}
}

// TestKotlinParamNodes test parameter node exists
func TestKotlinParamNodes(t *testing.T) {
	src := []byte(`fun add(a: Int, b: Int): Int {
    return a + b
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paramCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam {
			paramCount++
		}
	}
	if paramCount == 0 {
		t.Error("expected at least 1 param node, got 0")
	}
}

// TestKotlinClosureLambda tests the lambda closure node
func TestKotlinClosureLambda(t *testing.T) {
	src := []byte(`fun makeMultiplier(factor: Int): (Int) -> Int {
    return { x -> x * factor }
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureCount++
		}
	}
	if closureCount == 0 {
		t.Error("expected at least 1 closure node for lambda")
	}
}
