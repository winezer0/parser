package tsemitter

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestNodeProducersDeclareOwnership prevents new language paths from silently omitting ownership.
func TestNodeProducersDeclareOwnership(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	root := filepath.Dir(filepath.Dir(current))
	for _, directory := range []string{"languages", "direct"} {
		err := filepath.WalkDir(filepath.Join(root, directory), func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			fileSet := token.NewFileSet()
			file, err := parser.ParseFile(fileSet, path, nil, 0)
			if err != nil {
				return err
			}
			checkProducerOwnership(t, fileSet, file)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// checkProducerOwnership requires each node producer to state ownership explicitly.
func checkProducerOwnership(t *testing.T, fileSet *token.FileSet, file *ast.File) {
	t.Helper()
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		typ, ok := literal.Type.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := typ.X.(*ast.Ident)
		if !ok {
			return true
		}
		if pkg.Name == "basetypes" && typ.Sel.Name == "Node" {
			t.Errorf("node producer bypasses ownership construction: %s", fileSet.Position(literal.Pos()))
		}
		if pkg.Name == "tsemitter" && typ.Sel.Name == "NodeSpec" && !hasOwnershipField(literal) {
			t.Errorf("node producer must declare ownership: %s", fileSet.Position(literal.Pos()))
		}
		return true
	})
}

// hasOwnershipField checks construction intent without inferring it from node kinds.
func hasOwnershipField(literal *ast.CompositeLit) bool {
	for _, element := range literal.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := field.Key.(*ast.Ident)
		if ok && key.Name == "OwnedByCurrentModule" {
			return true
		}
	}
	return false
}
