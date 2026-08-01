package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoClosureNodes traverses func_literals in the function body and emits for each closure:
//   - KindClosure node (with is_closure meta)
//   - EdgeMemberOf pointing to the outer function
//   - EdgeSpawns when the closure is launched via go func() {...}()
//   - EdgeCaptures for captured external variables
//
// imports is used to filter package names, avoiding false positives like fmt as captured variables
func (h *GoHandler) emitGoClosureNodes(ownerID string, ownerName string, ownerStartLine int, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, imports map[string]string) {
	if body == nil {
		return
	}
	walkGoNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "func_literal" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		closureName := basetypes.MakeClosureName(startLine)
		node := &basetypes.Node{
			Kind:     basetypes.KindClosure,
			Name:     closureName,
			TypeName: ownerName,
			FilePath: em.FilePath, StartLine: startLine,
			EndLine:  int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguageGo,
			Meta:     map[string]any{basetypes.MetaIsClosure: true},
		}
		em.PrepareNode(node)
		em.Result.AddNode(em.PrepareNode(node))
		memberOfEdge := &basetypes.Edge{
			From:       node.ID,
			To:         ownerID,
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: em.FilePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		em.Result.AddEdge(em.PrepareEdge(memberOfEdge))
		if isGoroutineSpawnedClosure(n) {
			spawnsEdge := &basetypes.Edge{
				From:       ownerID,
				To:         node.ID,
				Kind:       basetypes.EdgeSpawns,
				SourceFile: em.FilePath,
				Line:       startLine,
				Origin:     basetypes.OriginASTResolved,
				Meta:       map[string]any{basetypes.MetaMode: basetypes.MetaModeGoroutine},
			}
			em.Result.AddEdge(em.PrepareEdge(spawnsEdge))
		}
		h.emitGoClosureCaptures(node.ID, n, src, em, imports)
		return false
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
		if name == "" || name == "_" || locals[name] || isGoBuiltinOrKeyword(name) || pkgNames[name] {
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
		edge := &basetypes.Edge{
			From:       closureID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: kind, Name: name, IsResolved: false}, em.Context),
			Kind:       basetypes.EdgeCaptures,
			SourceFile: em.FilePath,
			Line:       int(n.StartPoint().Row) + 1,
			Origin:     basetypes.OriginASTInferred,
			Meta:       map[string]any{basetypes.MetaName: name},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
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
	parent := n.Parent()
	if parent == nil {
		return true
	}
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
		return false
	case "field_identifier":
		return false
	}
	return true
}

// isGoroutineSpawnedClosure determines if a func_literal follows the go func() {...}() pattern
func isGoroutineSpawnedClosure(funcLit *sitter.Node) bool {
	if funcLit == nil {
		return false
	}
	call := funcLit.Parent()
	if call == nil || call.Type() != "call_expression" {
		return false
	}
	stmt := call.Parent()
	if stmt == nil || stmt.Type() != "go_statement" {
		return false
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
