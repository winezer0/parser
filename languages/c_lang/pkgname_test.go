package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_CFunction(t *testing.T) {
	src := []byte(`void hello() {}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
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
	result, err := extractor.Extract("test.c", src, nil)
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
	result, err := extractor.Extract("test.c", src, nil)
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

// TestPkgName_CEnum verifies PkgName/TypeName/QualName of enum type
func TestPkgName_CEnum(t *testing.T) {
	src := []byte(`enum Color { RED, GREEN };
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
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
		t.Fatal("expected type node 'Color' not found")
	}
	if enumNode.PkgName != "" {
		t.Errorf("PkgName = %q, want empty for C", enumNode.PkgName)
	}
	if enumNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for C enum", enumNode.TypeName)
	}
}

// TestPkgName_CTypedef Verifies typedef type PkgName/TypeName/QualName
func TestPkgName_CTypedef(t *testing.T) {
	src := []byte(`typedef struct { int x; } Point;
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var typedefNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Point" {
			typedefNode = n
			break
		}
	}
	if typedefNode == nil {
		t.Fatal("expected type node 'Point' not found")
	}
	if typedefNode.PkgName != "" {
		t.Errorf("PkgName = %q, want empty for C", typedefNode.PkgName)
	}
	if typedefNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for C typedef", typedefNode.TypeName)
	}
}

// TestPkgName_CStructField verifies the PkgName/TypeName of the C structure field node
// C parser only matches struct_specifier, not union_specifier
func TestPkgName_CStructField(t *testing.T) {
	src := []byte(`struct Data { int i; float f; };
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Verify that KindType node "Data" exists
	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Data" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		t.Fatal("expected type node 'Data' not found")
	}
	if typeNode.PkgName != "" {
		t.Errorf("PkgName = %q, want empty for C", typeNode.PkgName)
	}
	if typeNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for C struct", typeNode.TypeName)
	}

	// Verify KindField nodes "i" and "f" exist
	var fieldsFound int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			switch n.Name {
			case "i":
				fieldsFound++
				if n.PkgName != "" {
					t.Errorf("field 'i' PkgName = %q, want empty for C", n.PkgName)
				}
				if n.TypeName != "" {
					t.Errorf("field 'i' TypeName = %q, want empty (cEmitField does not set TypeName)", n.TypeName)
				}
			case "f":
				fieldsFound++
				if n.PkgName != "" {
					t.Errorf("field 'f' PkgName = %q, want empty for C", n.PkgName)
				}
				if n.TypeName != "" {
					t.Errorf("field 'f' TypeName = %q, want empty (cEmitField does not set TypeName)", n.TypeName)
				}
			}
		}
	}
	if fieldsFound != 2 {
		t.Errorf("expected 2 field nodes, got %d", fieldsFound)
	}
}
