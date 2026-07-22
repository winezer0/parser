package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_JSFunction(t *testing.T) {
	src := []byte(`function hello() { return "world"; }
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("src/test.js", src, nil)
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

func TestPkgName_JSMethod(t *testing.T) {
	src := []byte(`class User { getName() { return "x"; } }
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("src/test.js", src, nil)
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

// TestPkgName_JSField verifies the PkgName/TypeName/QualName of the class field node
// JS class fields directly construct the Node structure by fields.go, without passing NodeEmitter.
// So PkgName/TypeName/QualName are all Go zero values ​​(empty strings)
func TestPkgName_JSField(t *testing.T) {
	src := []byte(`class User { name = "x"; age = 18; }
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("src/test.js", src, nil)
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

// TestPkgName_JSClass verifies the PkgName/TypeName/QualName of the class type node
func TestPkgName_JSClass(t *testing.T) {
	src := []byte(`class User { }
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("src/test.js", src, nil)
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

// TestPkgName_JSVariable verifies the PkgName/TypeName/QualName of the top-level variable node
func TestPkgName_JSVariable(t *testing.T) {
	src := []byte(`const x = 1;
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("src/test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var varNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable && n.Name == "x" {
			varNode = n
			break
		}
	}
	if varNode == nil {
		t.Fatal("expected variable node 'x' not found")
	}
	if varNode.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", varNode.PkgName, "src")
	}
	if varNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for top-level variable", varNode.TypeName)
	}
	wantQual := "src.x"
	if varNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", varNode.QualName, wantQual)
	}
}
