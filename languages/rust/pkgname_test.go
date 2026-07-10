package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_RustFunction(t *testing.T) {
	src := []byte(`fn hello() -> &'static str { "world" }
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src)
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

func TestPkgName_RustMethod(t *testing.T) {
	src := []byte(`impl User { fn get_name(&self) -> &str { "x" } }
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "get_name" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'get_name' not found")
	}
	if methodNode.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", methodNode.PkgName, "src")
	}
	if methodNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", methodNode.TypeName, "User")
	}
	wantQual := "src.User.get_name"
	if methodNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", methodNode.QualName, wantQual)
	}
}
