package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_CFunction(t *testing.T) {
	src := []byte(`void hello() {}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "hello" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'hello' not found")
	}
	if funcNode.PkgName != "" {
		t.Errorf("PkgName = %q, want empty for C", funcNode.PkgName)
	}
	if funcNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for C function", funcNode.TypeName)
	}
}

func TestPkgName_CStruct(t *testing.T) {
	src := []byte(`struct Point { int x; int y; };
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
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
		t.Fatal("expected type node 'Point' not found")
	}
	if structNode.PkgName != "" {
		t.Errorf("PkgName = %q, want empty for C", structNode.PkgName)
	}
	if structNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for C struct", structNode.TypeName)
	}
}

func TestPkgName_CMacro(t *testing.T) {
	src := []byte(`#define MAX 100
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var macroNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMacro && n.Name == "MAX" {
			macroNode = n
			break
		}
	}
	if macroNode == nil {
		t.Fatal("expected macro node 'MAX' not found")
	}
	if macroNode.PkgName != "" {
		t.Errorf("PkgName = %q, want empty for C", macroNode.PkgName)
	}
	if macroNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for C macro", macroNode.TypeName)
	}
}
