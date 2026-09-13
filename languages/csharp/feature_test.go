package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCSharpClassMethod(t *testing.T) {
	src := []byte(`class Calc {
    public int Add(int a, int b) {
        return a + b;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "Add" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'Add'")
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "Calc" {
		t.Fatalf("expected receiver Calc, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
	if methodNode.ArgCount == nil || !methodNode.ArgCount.Contains(2) {
		t.Fatalf("expected arg count 2, got %#v", methodNode.ArgCount)
	}
}

func TestCSharpProperty(t *testing.T) {
	src := []byte(`class Person {
    public string Name { get; set; }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "Name" {
			fieldNode = n
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'Name'")
	}
	if fieldNode.Meta[basetypes.MetaReceiver] != "Person" {
		t.Fatalf("expected receiver Person, got %#v", fieldNode.Meta[basetypes.MetaReceiver])
	}
}

func TestCSharpNamespace(t *testing.T) {
	src := []byte(`namespace MyApp {
    class Program {
        static void Main() {}
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var nsNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindPackage {
			nsNode = n
			break
		}
	}
	if nsNode == nil {
		t.Fatal("expected namespace node 'MyApp'")
	}
}

func TestCSharpImport(t *testing.T) {
	src := []byte(`using System.Collections.Generic;
using System.Linq;
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.ImportBindingFacts) != 2 || result.ImportBindingFacts[0].ImportPath != "System.Collections.Generic" || result.ImportBindingFacts[1].ImportPath != "System.Linq" {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}

func TestCSharpExtendsImplements(t *testing.T) {
	src := []byte(`interface IRunnable {
    void Run();
}
class Base {
    public void BaseMethod() {}
}
class Derived : Base, IRunnable {
    public void Run() {}
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var extendsCount, implementsCount int
	for _, e := range result.Edges {
		switch e.Kind {
		case basetypes.EdgeExtends:
			extendsCount++
		case basetypes.EdgeImplements:
			implementsCount++
		}
	}
	if extendsCount < 1 {
		t.Error("expected at least 1 EdgeExtends")
	}
	if implementsCount < 1 {
		t.Error("expected at least 1 EdgeImplements")
	}
}
