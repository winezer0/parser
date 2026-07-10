package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestGetPackageName(t *testing.T) {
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
	pkgName := GetPackageName(root, src)
	if pkgName != "main" {
		t.Errorf("GetPackageName = %q, want %q", pkgName, "main")
	}
}

func TestPkgName_GoFunction(t *testing.T) {
	src := []byte(`package main
func hello() string { return "world" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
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

func TestPkgName_GoMethod(t *testing.T) {
	src := []byte(`package main
type User struct{}
func (u *User) GetName() string { return "alice" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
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
