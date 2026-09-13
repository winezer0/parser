package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestRustStructWithFields(t *testing.T) {
	src := []byte(`struct Point {
    x: i32,
    y: i32,
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var structNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Point" {
			structNode = n
			break
		}
	}
	if structNode == nil {
		t.Fatal("expected struct node 'Point'")
	}
}

func TestRustEnumWithVariants(t *testing.T) {
	src := []byte(`enum Color {
    Red,
    Green,
    Blue,
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Color" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum node 'Color'")
	}
}

func TestRustImplMethod(t *testing.T) {
	src := []byte(`struct Greeter {
    name: String,
}
impl Greeter {
    fn greet(&self) -> String {
        format!("Hello {}", self.name)
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "greet" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'greet'")
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "Greeter" {
		t.Fatalf("expected receiver Greeter, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
}

func TestRustTrait(t *testing.T) {
	src := []byte(`trait Runnable {
    fn run(&self);
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var traitNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface {
			traitNode = n
			break
		}
	}
	if traitNode == nil {
		t.Fatal("expected trait node")
	}
}

func TestRustImportEdge(t *testing.T) {
	src := []byte(`use std::collections::HashMap;
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "std::collections" || result.ImportBindingFacts[0].ImportedName != "HashMap" {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}

func TestRustFunctionWithArgs(t *testing.T) {
	src := []byte(`fn add(x: i32, y: i32) -> i32 {
    x + y
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "add" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'add'")
	}
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(2) {
		t.Fatalf("expected arg count 2, got %#v", funcNode.ArgCount)
	}
	params, _ := funcNode.Meta[basetypes.MetaParams].([]string)
	if len(params) != 2 || params[0] != "x" || params[1] != "y" {
		t.Fatalf("expected params [x y], got %#v", params)
	}
	if funcNode.Meta[basetypes.MetaReturnType] != "i32" {
		t.Fatalf("expected return_type i32, got %#v", funcNode.Meta[basetypes.MetaReturnType])
	}
}

func TestRustFieldReadWrite(t *testing.T) {
	src := []byte(`struct AppConfig {
    host: String,
    port: u16,
}

impl AppConfig {
    fn get_host(&self) -> &str {
        &self.host
    }

    fn set_port(&mut self, port: u16) {
        self.port = port;
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundRead, foundWrite bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads {
			foundRead = true
		}
		if e.Kind == basetypes.EdgeWrites {
			foundWrite = true
		}
	}
	if !foundRead {
		t.Error("expected EdgeReads for self.host field read not found")
	}
	if !foundWrite {
		t.Error("expected EdgeWrites for self.port field write not found")
	}
}
