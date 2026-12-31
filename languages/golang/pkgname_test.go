package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/packages"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestDeriveGoPackageName(t *testing.T) {
	src := []byte(`package main
func hello() string { return "world" }
`)
	tree, err := prequery.ParseFile(src, golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	root := tree.RootNode()
	if root == nil {
		t.Fatal("root is nil")
	}
	t.Logf("root type: %s", root.Type())
	t.Logf("named child count: %d", root.NamedChildCount())
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child != nil {
			t.Logf("child[%d] type=%s", i, child.Type())
		}
	}
	pkgName := packages.DerivePackageName("test.go", basetypes.LanguageGo, root, src)
	if pkgName != "main" {
		t.Errorf("DerivePackageName = %q, want %q", pkgName, "main")
	}
}

func TestPkgName_GoFunction(t *testing.T) {
	src := []byte(`package main
func hello() string { return "world" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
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
	if funcNode.PkgName != "main" {
		t.Errorf("PkgName = %q, want %q", funcNode.PkgName, "main")
	}
	if funcNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for top-level function", funcNode.TypeName)
	}
	if funcNode.QualName != "main.hello" {
		t.Errorf("QualName = %q, want %q", funcNode.QualName, "main.hello")
	}
}

func TestPkgName_GoFileIDIncludesPackage(t *testing.T) {
	src := []byte(`package main
func hello() string { return "world" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var fileNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFile {
			fileNode = n
			break
		}
	}
	if fileNode == nil {
		t.Fatal("expected file node not found")
	}
	if fileNode.PkgName != "main" {
		t.Fatalf("file PkgName = %q, want %q", fileNode.PkgName, "main")
	}
	parsed := result.EndpointIdentity(fileNode.ID)
	if parsed.PkgName != "main" {
		t.Fatalf("file ID PkgName = %q, want %q", parsed.PkgName, "main")
	}
}

func TestPkgName_GoMethod(t *testing.T) {
	src := []byte(`package main
type User struct{}
func (u *User) GetName() string { return "alice" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "GetName" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'GetName' not found")
	}
	if methodNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", methodNode.TypeName, "User")
	}
	if methodNode.PkgName != "main" {
		t.Errorf("PkgName = %q, want %q", methodNode.PkgName, "main")
	}
	if methodNode.QualName != "main.User.GetName" {
		t.Errorf("QualName = %q, want %q", methodNode.QualName, "main.User.GetName")
	}
}

// TestPkgName_GoStructType Verifies the PkgName/TypeName/QualName of the structure type
func TestPkgName_GoStructType(t *testing.T) {
	src := []byte(`package main
type User struct {
	Name string
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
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
	if typeNode.PkgName != "main" {
		t.Errorf("PkgName = %q, want %q", typeNode.PkgName, "main")
	}
	if typeNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for struct type", typeNode.TypeName)
	}
	if typeNode.QualName != "main.User" {
		t.Errorf("QualName = %q, want %q", typeNode.QualName, "main.User")
	}
}

// TestPkgName_GoInterface Verifies the PkgName/TypeName/QualName of the interface type
func TestPkgName_GoInterface(t *testing.T) {
	src := []byte(`package main
type Reader interface {
	Read() string
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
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
	if ifaceNode.PkgName != "main" {
		t.Errorf("PkgName = %q, want %q", ifaceNode.PkgName, "main")
	}
	if ifaceNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for interface type", ifaceNode.TypeName)
	}
	if ifaceNode.QualName != "main.Reader" {
		t.Errorf("QualName = %q, want %q", ifaceNode.QualName, "main.Reader")
	}
}

// TestPkgName_GoStructField validates the PkgName/TypeName of the structure field
func TestPkgName_GoStructField(t *testing.T) {
	src := []byte(`package main
type User struct {
	Name string
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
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
		t.Fatal("expected field node 'Name' not found")
	}
	if fieldNode.PkgName != "main" {
		t.Errorf("PkgName = %q, want %q", fieldNode.PkgName, "main")
	}
	if fieldNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", fieldNode.TypeName, "User")
	}
	if fieldNode.QualName != "main.User.Name" {
		t.Errorf("QualName = %q, want %q", fieldNode.QualName, "main.User.Name")
	}
}

// TestPkgName_GoEnumMember Verifies PkgName/TypeName of iota enumeration member
func TestPkgName_GoEnumMember(t *testing.T) {
	src := []byte(`package main
const (
	A = iota
	B
)
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEnumMember && n.Name == "A" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum_member node 'A' not found")
	}
	if enumNode.PkgName != "main" {
		t.Errorf("PkgName = %q, want %q", enumNode.PkgName, "main")
	}
	// emitConst does not set TypeName
	if enumNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty (emitConst does not set TypeName)", enumNode.TypeName)
	}
}
