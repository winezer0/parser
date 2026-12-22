package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_RustFunction(t *testing.T) {
	src := []byte(`fn hello() -> &'static str { "world" }
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src, nil)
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

func TestPkgNameUsesCargoTargetCrateName(t *testing.T) {
	result, err := NewRustExtractor().Extract("src/lib.rs", []byte("pub fn exposed() {}\n"), &basetypes.ParserContext{
		Module: &basetypes.ModuleContext{
			Language: basetypes.LanguageRust, ModuleName: "sample-package",
			RustCrateName: "custom_api", RustCrateTargetID: "lib\x00custom_api\x00src/lib.rs",
			RustCrateTargetState: basetypes.RustCrateTargetResolved,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var found *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "exposed" {
			found = node
			break
		}
	}
	if found == nil {
		t.Fatal("expected Cargo-target function")
	}
	if found.PkgName != "custom_api" || found.QualName != "custom_api.exposed" {
		t.Fatalf("function identity = package %q qualified %q", found.PkgName, found.QualName)
	}
	if found.Meta[basetypes.MetaRustTargetID] != "lib\x00custom_api\x00src/lib.rs" || found.Meta[basetypes.MetaRustCrateName] != "custom_api" {
		t.Fatalf("Cargo target metadata = %#v", found.Meta)
	}
}

func TestAmbiguousCargoTargetKeepsPathFallbackAndRecordsState(t *testing.T) {
	result, err := NewRustExtractor().Extract("src/shared.rs", []byte("pub fn shared() {}\n"), &basetypes.ParserContext{
		Module: &basetypes.ModuleContext{
			Language: basetypes.LanguageRust, ModuleName: "sample-package",
			RustCrateTargetState: basetypes.RustCrateTargetAmbiguous,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "shared" {
			if node.PkgName != "src" || node.Meta[basetypes.MetaRustTargetState] != string(basetypes.RustCrateTargetAmbiguous) {
				t.Fatalf("ambiguous function identity = package %q metadata %#v", node.PkgName, node.Meta)
			}
			return
		}
	}
	t.Fatal("expected shared function")
}

func TestPkgName_RustMethod(t *testing.T) {
	src := []byte(`impl User { fn get_name(&self) -> &str { "x" } }
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src, nil)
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

// TestPkgName_RustStruct Verifies PkgName/TypeName/QualName for struct nodes
// struct User {} -> KindType "User", PkgName="src", TypeName="", QualName="src.User"
func TestPkgName_RustStruct(t *testing.T) {
	src := []byte(`struct User {}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var node *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			node = n
			break
		}
	}
	if node == nil {
		t.Fatal("expected KindType node 'User' not found")
	}
	if node.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", node.PkgName, "src")
	}
	if node.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for struct", node.TypeName)
	}
	wantQual := "src.User"
	if node.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", node.QualName, wantQual)
	}
}

// TestPkgName_RustTrait Verifies PkgName/TypeName/QualName for trait nodes
// trait Reader { fn read(&self); } -> KindInterface "Reader", PkgName="src", TypeName="", QualName="src.Reader"
func TestPkgName_RustTrait(t *testing.T) {
	src := []byte(`trait Reader { fn read(&self); }
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var node *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Reader" {
			node = n
			break
		}
	}
	if node == nil {
		t.Fatal("expected KindInterface node 'Reader' not found")
	}
	if node.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", node.PkgName, "src")
	}
	if node.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for trait", node.TypeName)
	}
	wantQual := "src.Reader"
	if node.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", node.QualName, wantQual)
	}
}

// TestPkgName_RustEnumVariant Verifies PkgName/TypeName/QualName for enum variant nodes
// enum Color { Red, Blue } -> KindEnumMember "Red", PkgName="src", TypeName="Color", QualName="src.Color.Red"
func TestPkgName_RustEnumVariant(t *testing.T) {
	src := []byte(`enum Color { Red, Blue }
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var node *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEnumMember && n.Name == "Red" {
			node = n
			break
		}
	}
	if node == nil {
		t.Fatal("expected KindEnumMember node 'Red' not found")
	}
	if node.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", node.PkgName, "src")
	}
	if node.TypeName != "Color" {
		t.Errorf("TypeName = %q, want %q", node.TypeName, "Color")
	}
	wantQual := "src.Color.Red"
	if node.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", node.QualName, wantQual)
	}
}

// TestPkgName_RustStructField Verifies PkgName/TypeName/QualName for struct field nodes
// struct User { name: String } -> KindField "name", PkgName="src", TypeName="User", QualName="src.User.name"
func TestPkgName_RustStructField(t *testing.T) {
	src := []byte(`struct User { name: String }
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var node *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "name" {
			node = n
			break
		}
	}
	if node == nil {
		t.Fatal("expected KindField node 'name' not found")
	}
	if node.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", node.PkgName, "src")
	}
	if node.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", node.TypeName, "User")
	}
	wantQual := "src.User.name"
	if node.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", node.QualName, wantQual)
	}
}

// TestPkgName_RustConst Verifies PkgName/TypeName/QualName for top-level const nodes
// const MAX: i32 = 100; -> KindConstant "MAX", PkgName="src", TypeName="", QualName="src.MAX"
func TestPkgName_RustConst(t *testing.T) {
	src := []byte(`const MAX: i32 = 100;
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("src/test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var node *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindConstant && n.Name == "MAX" {
			node = n
			break
		}
	}
	if node == nil {
		t.Fatal("expected KindConstant node 'MAX' not found")
	}
	if node.PkgName != "src" {
		t.Errorf("PkgName = %q, want %q", node.PkgName, "src")
	}
	if node.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for const", node.TypeName)
	}
	wantQual := "src.MAX"
	if node.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", node.QualName, wantQual)
	}
}
