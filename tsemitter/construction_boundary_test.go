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

func TestProductionCodeDoesNotCreateTemporaryEmitterForEdge(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	root := filepath.Dir(filepath.Dir(current))
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "Edge" {
				return true
			}
			call, ok := selector.X.(*ast.CallExpr)
			if !ok {
				return true
			}
			name := ""
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				name = fun.Name
			case *ast.SelectorExpr:
				name = fun.Sel.Name
			}
			if name == "NewNodeEmitter" {
				t.Errorf("production code creates a temporary emitter for Edge: %s", path)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLanguageCodeDoesNotBypassEmitterContext(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	languagesRoot := filepath.Join(filepath.Dir(filepath.Dir(current)), "languages")
	forbidden := map[string]bool{
		"ContextSnapshot":            true,
		"ToNodeIDWithContext":        true,
		"ApplyParserContextToNode":   true,
		"ApplyParserContextToToNode": true,
		"ApplyParserContextToEdge":   true,
	}
	err := filepath.WalkDir(languagesRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if ok && forbidden[selector.Sel.Name] {
				t.Errorf("language code bypasses NodeEmitter context API %s: %s", selector.Sel.Name, path)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLanguageCodeDoesNotApplyClassificationAfterEdgeConstruction(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	languagesRoot := filepath.Join(filepath.Dir(filepath.Dir(current)), "languages")
	err := filepath.WalkDir(languagesRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if ok && selector.Sel.Name == "ApplyToEdge" {
				t.Errorf("language code applies target classification after Edge construction: %s:%d", path, fset.Position(selector.Pos()).Line)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLanguageCallAndImportEdgesDeclareSourceOccurrence(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	languagesRoot := filepath.Join(filepath.Dir(filepath.Dir(current)), "languages")
	fset := token.NewFileSet()
	err := filepath.WalkDir(languagesRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			literal, ok := node.(*ast.CompositeLit)
			if !ok || !isEdgeSpecLiteral(literal) {
				return true
			}
			hasSourceKind, hasOccurrence := false, false
			for _, element := range literal.Elts {
				field, ok := element.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, _ := field.Key.(*ast.Ident)
				if key == nil {
					continue
				}
				if key.Name == "Kind" && isSourceOccurrenceEdgeSelector(field.Value) {
					hasSourceKind = true
				}
				if key.Name == "SourceNode" || key.Name == "SourceCol" {
					hasOccurrence = true
				}
			}
			if hasSourceKind && !hasOccurrence {
				t.Errorf("call/import EdgeSpec lacks a source occurrence: %s:%d", path, fset.Position(literal.Pos()).Line)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func isEdgeSpecLiteral(literal *ast.CompositeLit) bool {
	selector, ok := literal.Type.(*ast.SelectorExpr)
	return ok && selector.Sel.Name == "EdgeSpec"
}

func isSourceOccurrenceEdgeSelector(expr ast.Expr) bool {
	selector, ok := expr.(*ast.SelectorExpr)
	return ok && (selector.Sel.Name == "EdgeCalls" || selector.Sel.Name == "EdgeImports")
}
