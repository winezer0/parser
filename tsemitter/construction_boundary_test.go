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

func TestOnlyEndpointResolutionMayMutateConstructedEdges(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	languagesRoot := filepath.Join(filepath.Dir(filepath.Dir(current)), "languages")
	mutationAllowed := map[string]bool{
		"call_endpoints.go":       true,
		"capture_endpoints.go":    true,
		"empty_kind_endpoints.go": true,
		"field_endpoints.go":      true,
		"local_bindings.go":       true,
		"parser_owned_nodes.go":   true,
		"symbol_endpoints.go":     true,
		"value_references.go":     true,
	}
	edgeParameterAllowed := map[string]bool{
		"call_endpoints.go":         true,
		"capture_endpoints.go":      true,
		"empty_kind_endpoints.go":   true,
		"field_endpoints.go":        true,
		"parser_owned_builtin.go":   true,
		"parser_owned_constants.go": true,
		"parser_owned_helpers.go":   true,
		"parser_owned_nodes.go":     true,
		"parser_owned_std.go":       true,
		"symbol_endpoints.go":       true,
		"value_references.go":       true,
	}
	mutableFields := map[string]bool{
		"From": true, "To": true, "TargetModuleClass": true, "ResolutionState": true,
		"TargetRelation": true, "ResolutionEvidence": true, "BoundaryKind": true,
		"SourceFile": true, "Line": true, "SourceCol": true, "ArgCount": true,
		"Origin": true, "CrossRepo": true, "Vias": true, "Alias": true, "Meta": true,
	}
	fset := token.NewFileSet()
	err := filepath.WalkDir(languagesRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		baseName := filepath.Base(path)
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch current := node.(type) {
			case *ast.FuncDecl:
				if current.Type.Params != nil {
					for _, parameter := range current.Type.Params.List {
						if isBaseTypesEdgePointer(parameter.Type) && !edgeParameterAllowed[baseName] {
							t.Errorf("non-endpoint language code accepts a constructed Edge: %s:%d", path, fset.Position(parameter.Pos()).Line)
						}
					}
				}
			case *ast.AssignStmt:
				for _, target := range current.Lhs {
					field, root := assignedEdgeField(target)
					if mutableFields[field] && strings.Contains(strings.ToLower(root), "edge") && !mutationAllowed[baseName] {
						t.Errorf("non-endpoint language code mutates Edge.%s: %s:%d", field, path, fset.Position(target.Pos()).Line)
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func isBaseTypesEdgePointer(expr ast.Expr) bool {
	pointer, ok := expr.(*ast.StarExpr)
	if !ok {
		return false
	}
	selector, ok := pointer.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	packageName, packageOK := selector.X.(*ast.Ident)
	return packageOK && packageName.Name == "basetypes" && selector.Sel.Name == "Edge"
}

func assignedEdgeField(expr ast.Expr) (string, string) {
	if index, ok := expr.(*ast.IndexExpr); ok {
		expr = index.X
	}
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	root, _ := selector.X.(*ast.Ident)
	if root == nil {
		return "", ""
	}
	return selector.Sel.Name, root.Name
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
