package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_TSFunction(t *testing.T) {
	src := []byte(`function hello(): string { return "world"; }
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("src/test.ts", src, nil)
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
	if funcNode.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", funcNode.PkgName, "src")
	}
	if funcNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for top-level function", funcNode.TypeName)
	}
	wantQual := "src.hello"
	if funcNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", funcNode.QualName, wantQual)
	}
}

func TestPkgName_TSMethod(t *testing.T) {
	src := []byte(`class User { getName(): string { return "x"; } }
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("src/test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getName" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'getName' not found")
	}
	if methodNode.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", methodNode.PkgName, "src")
	}
	if methodNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", methodNode.TypeName, "User")
	}
	wantQual := "src.User.getName"
	if methodNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", methodNode.QualName, wantQual)
	}
}

// TestPkgName_TSField verifies PkgName/TypeName/QualName for class property (field) nodes
func TestPkgName_TSField(t *testing.T) {
	src := []byte(`class User { name: string; age: number; }
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("src/test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		fieldName    string
		wantPkgName  string
		wantTypeName string
		wantQualName string
	}{
		{"name", "src", "User", "src.User.name"},
		{"age", "src", "User", "src.User.age"},
	}
	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			var fieldNode *basetypes.Node
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindField && n.Name == tt.fieldName {
					fieldNode = n
					break
				}
			}
			if fieldNode == nil {
				t.Fatalf("expected field node %q not found", tt.fieldName)
			}
			if fieldNode.PkgName != tt.wantPkgName {
				t.Errorf("PkgName = %q, want %q", fieldNode.PkgName, tt.wantPkgName)
			}
			if fieldNode.TypeName != tt.wantTypeName {
				t.Errorf("TypeName = %q, want %q", fieldNode.TypeName, tt.wantTypeName)
			}
			if fieldNode.QualName != tt.wantQualName {
				t.Errorf("QualName = %q, want %q", fieldNode.QualName, tt.wantQualName)
			}
		})
	}
}

// TestPkgName_TSClass verifies PkgName/TypeName/QualName for class type nodes
func TestPkgName_TSClass(t *testing.T) {
	src := []byte(`class User { }
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("src/test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		t.Fatal("expected type node 'User' not found")
	}
	if typeNode.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", typeNode.PkgName, "src")
	}
	if typeNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for top-level class", typeNode.TypeName)
	}
	wantQual := "src.User"
	if typeNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", typeNode.QualName, wantQual)
	}
}

// TestPkgName_TSInterface verifies PkgName/TypeName/QualName for interface nodes
func TestPkgName_TSInterface(t *testing.T) {
	src := []byte(`interface Reader { read(): string; }
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("src/test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Reader" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'Reader' not found")
	}
	if ifaceNode.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", ifaceNode.PkgName, "src")
	}
	if ifaceNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for interface", ifaceNode.TypeName)
	}
	wantQual := "src.Reader"
	if ifaceNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", ifaceNode.QualName, wantQual)
	}
}

// TestPkgName_TSEnum verifies PkgName/TypeName/QualName for enum type nodes
// TS enums are represented via KindType + MetaEnum, no separate KindEnumMember nodes are generated
func TestPkgName_TSEnum(t *testing.T) {
	src := []byte(`enum Color { RED, GREEN, BLUE }
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("src/test.ts", src, nil)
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
		t.Fatal("expected enum type node 'Color' not found")
	}
	if enumNode.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", enumNode.PkgName, "src")
	}
	if enumNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for enum type", enumNode.TypeName)
	}
	wantQual := "src.Color"
	if enumNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", enumNode.QualName, wantQual)
	}
	if enumNode.Meta == nil || enumNode.Meta[basetypes.MetaEnum] != true {
		t.Errorf("MetaEnum = %v, want true", enumNode.Meta[basetypes.MetaEnum])
	}
}
