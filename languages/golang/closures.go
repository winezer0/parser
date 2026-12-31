package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoClosureLocals materializes closure-local declarations before base dataflow runs.
func emitGoClosureLocals(closureID string, funcLit *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if funcLit == nil || em == nil {
		return
	}
	bound := closureParamNames(funcLit, src)
	body := funcLit.ChildByFieldName("body")
	walkGoNodes(body, func(node *sitter.Node) bool {
		if node.Type() == "func_literal" {
			return false
		}
		var bindings *sitter.Node
		switch node.Type() {
		case "short_var_declaration", "range_clause":
			bindings = node.ChildByFieldName("left")
		case "var_spec", "const_spec":
			bindings = node.ChildByFieldName("name")
		default:
			return true
		}
		emitGoClosureBindingNodes(closureID, bindings, src, em, bound)
		return true
	})
}

// closureParamNames collects parameters that already have canonical declarations.
func closureParamNames(funcLit *sitter.Node, src []byte) map[string]bool {
	names := make(map[string]bool)
	if funcLit == nil {
		return names
	}
	params := funcLit.ChildByFieldName("parameters")
	walkGoNodes(params, func(node *sitter.Node) bool {
		if node.Type() == "identifier" && isGoClosureValueRef(node) == false {
			names[node.Content(src)] = true
		}
		return true
	})
	return names
}

// emitGoClosureBindingNodes creates canonical locals before structural and dataflow stages.
func emitGoClosureBindingNodes(closureID string, bindings *sitter.Node, src []byte, em *tsemitter.NodeEmitter, bound map[string]bool) {
	walkGoNodes(bindings, func(identifier *sitter.Node) bool {
		if identifier.Type() != "identifier" {
			return true
		}
		name := identifier.Content(src)
		key := name
		if em.Result.LexicalSnapshot != nil && em.Result.LexicalSnapshot.Complete {
			declaration, exists := goDeclaredBinding(em, goLexicalPositionAt(identifier))
			if !exists || declaration.Kind != basetypes.LexicalVariable && declaration.Kind != basetypes.LexicalConstant {
				return true
			}
			key = goBindingKey(declaration)
		}
		if name == "" || name == "_" || bound[key] {
			return true
		}
		bound[key] = true
		line, col := int(identifier.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(identifier.StartPoint().Column)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindLocal, Name: name, FilePath: em.FilePath, StartLine: line, StartCol: col, EndLine: line, EndCol: basetypes.SourceColumnFromTreeSitterColumn(identifier.EndPoint().Column), Language: basetypes.LanguageGo})
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: node.ID, To: em.Result.EndpointIdentity(closureID), Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTResolved}))
		return true
	})
}

// emitGoClosureCaptures detects free variables in closures and emits EdgeCaptures
// imports is used to filter package name references (e.g. fmt, time), avoiding false positives as captured variables
func (h *GoHandler) emitGoClosureCaptures(closureID string, funcLit *sitter.Node, src []byte, em *tsemitter.NodeEmitter, imports map[string]string) {
	if funcLit == nil {
		return
	}
	body := funcLit.ChildByFieldName("body")
	if body == nil {
		return
	}
	if em.Result.LexicalSnapshot != nil && em.Result.LexicalSnapshot.Complete && em.Result.LexicalIndex != nil {
		emitGoLexicalClosureCaptures(closureID, funcLit, src, em)
		return
	}
	locals := map[string]bool{}
	collectGoClosureLocals(funcLit, src, locals)

	// Build package name set (import alias or last segment of path)
	pkgNames := make(map[string]bool, len(imports))
	for aliasOrPath := range imports {
		pkgNames[aliasOrPath] = true
	}

	seen := map[string]bool{}
	walkGoNodes(body, func(n *sitter.Node) bool {
		if n.Type() == "func_literal" {
			return false
		}
		if n.Type() != "identifier" {
			return true
		}
		if !isGoClosureValueRef(n) {
			return true
		}
		name := n.Content(src)
		if name == "" || name == "_" || locals[name] || isGoBuiltinOrKeyword(name) || pkgNames[name] && !goImportAliasShadowedAt(n, em.Result.LexicalIndex, name) {
			return true
		}
		if seen[name] {
			return true
		}
		seen[name] = true
		// Default to KindVariable for captured symbols.
		// Parameters, fields, and functions require scope resolution
		// which may not be available at this point.
		kind := basetypes.KindVariable
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From:       closureID,
			To:         basetypes.ToNode{NodeKind: kind, Name: name, IsResolved: false},
			Kind:       basetypes.EdgeCaptures,
			SourceFile: em.FilePath,
			SourceNode: n,
			Origin:     basetypes.OriginASTInferred,
			Meta:       map[string]any{basetypes.MetaName: name},
		}))
		return true
	})
}

// collectGoClosureLocals collects all variable names declared inside the closure
func collectGoClosureLocals(funcLit *sitter.Node, src []byte, locals map[string]bool) {
	if funcLit == nil {
		return
	}
	addIdentNames := func(root *sitter.Node) {
		if root == nil {
			return
		}
		walkGoNodes(root, func(n *sitter.Node) bool {
			if n.Type() == "func_literal" {
				return false
			}
			if n.Type() == "identifier" {
				locals[n.Content(src)] = true
			}
			return true
		})
	}
	if params := funcLit.ChildByFieldName("parameters"); params != nil {
		walkGoNodes(params, func(n *sitter.Node) bool {
			if n.Type() == "func_literal" {
				return false
			}
			if n.Type() == "parameter_declaration" {
				if name := n.ChildByFieldName("name"); name != nil {
					addIdentNames(name)
				}
			}
			return true
		})
	}
	if res := funcLit.ChildByFieldName("result"); res != nil {
		walkGoNodes(res, func(n *sitter.Node) bool {
			if n.Type() == "func_literal" {
				return false
			}
			if n.Type() == "parameter_declaration" {
				if name := n.ChildByFieldName("name"); name != nil {
					addIdentNames(name)
				}
			}
			return true
		})
	}
	body := funcLit.ChildByFieldName("body")
	if body == nil {
		return
	}
	walkGoNodes(body, func(n *sitter.Node) bool {
		if n.Type() == "func_literal" {
			return false
		}
		switch n.Type() {
		case "short_var_declaration":
			if left := n.ChildByFieldName("left"); left != nil {
				addIdentNames(left)
			}
		case "var_spec", "const_spec":
			if name := n.ChildByFieldName("name"); name != nil {
				addIdentNames(name)
			}
		case "range_clause":
			if left := n.ChildByFieldName("left"); left != nil {
				addIdentNames(left)
			}
		case "for_statement":
			if init := n.ChildByFieldName("initializer"); init != nil {
				addIdentNames(init)
			}
		}
		return true
	})
}

// isGoClosureValueRef determines if an identifier is a value reference rather than a binding declaration
func isGoClosureValueRef(n *sitter.Node) bool {
	for parent := n.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "selector_expression":
			if field := parent.ChildByFieldName("field"); field != nil && field.Equal(n) {
				return false
			}
		case "parameter_declaration":
			if name := parent.ChildByFieldName("name"); name != nil {
				declared := false
				walkGoNodes(name, func(c *sitter.Node) bool {
					if c.Equal(n) {
						declared = true
						return false
					}
					return true
				})
				if declared {
					return false
				}
			}
		case "var_spec", "const_spec":
			if name := parent.ChildByFieldName("name"); name != nil {
				declared := false
				walkGoNodes(name, func(c *sitter.Node) bool {
					if c.Equal(n) {
						declared = true
						return false
					}
					return true
				})
				if declared {
					return false
				}
			}
		case "short_var_declaration":
			if left := parent.ChildByFieldName("left"); left != nil {
				declared := false
				walkGoNodes(left, func(c *sitter.Node) bool {
					if c.Equal(n) {
						declared = true
						return false
					}
					return true
				})
				if declared {
					return false
				}
			}
		case "range_clause":
			if left := parent.ChildByFieldName("left"); left != nil {
				declared := false
				walkGoNodes(left, func(c *sitter.Node) bool {
					if c.Equal(n) {
						declared = true
						return false
					}
					return true
				})
				if declared {
					return false
				}
			}
		case "function_declaration", "method_declaration":
			if name := parent.ChildByFieldName("name"); name != nil && name.Equal(n) {
				return false
			}
		case "field_identifier":
			return false
		case "func_literal":
			return true
		}
	}
	return true
}

// walkGoNodes traverses AST nodes, calling the visit callback for each node
// Returns false from visit to stop recursing into the node children
func walkGoNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !visit(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkGoNodes(node.NamedChild(i), visit)
	}
}
