package golang

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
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
		closureName := langnaming.MakeClosureName(startLine)
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindClosure, Name: closureName, TypeName: ownerName,
			StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguageGo, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		if isGoroutineSpawnedClosure(n) {
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: ownerID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
				Kind: basetypes.EdgeSpawns, Line: startLine, Origin: basetypes.OriginASTResolved,
				Meta: map[string]any{basetypes.MetaMode: basetypes.MetaModeGoroutine},
			}))
		}
		params := n.ChildByFieldName("parameters")
		h.emitGoParamNodes(node.ID, params, src, em, startLine, imports)
		locals := emitGoClosureLocals(node.ID, n, src, em)
		rewireGoClosureEdges(ownerID, node, locals, em.Result)
		h.emitGoClosureCaptures(node.ID, n, src, em, imports)
		return false
	})
}

type goClosureLocal struct {
	id   string
	line int
	col  int
}

// emitGoClosureLocals materializes closure-local declarations before base dataflow runs.
func emitGoClosureLocals(closureID string, funcLit *sitter.Node, src []byte, em *tsemitter.NodeEmitter) map[string][]goClosureLocal {
	locals := make(map[string][]goClosureLocal)
	if funcLit == nil || em == nil {
		return locals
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
		case "var_spec":
			bindings = node.ChildByFieldName("name")
		default:
			return true
		}
		emitGoClosureBindingNodes(closureID, bindings, src, em, bound, locals)
		return true
	})
	return locals
}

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

func emitGoClosureBindingNodes(closureID string, bindings *sitter.Node, src []byte, em *tsemitter.NodeEmitter, bound map[string]bool, locals map[string][]goClosureLocal) {
	walkGoNodes(bindings, func(identifier *sitter.Node) bool {
		if identifier.Type() != "identifier" {
			return true
		}
		name := identifier.Content(src)
		if name == "" || name == "_" || bound[name] {
			return true
		}
		bound[name] = true
		line, col := int(identifier.StartPoint().Row)+1, int(identifier.StartPoint().Column)
		node := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: name, FilePath: em.FilePath, StartLine: line, StartCol: col, EndLine: line, EndCol: int(identifier.EndPoint().Column), Language: basetypes.LanguageGo})
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: node.ID, To: basetypes.ToNodeFromID(closureID), Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTResolved}))
		locals[name] = append(locals[name], goClosureLocal{id: node.ID, line: line, col: col})
		return true
	})
}

func rewireGoClosureEdges(ownerID string, closure *basetypes.Node, locals map[string][]goClosureLocal, result *basetypes.ExtractionResult) {
	if closure == nil || result == nil {
		return
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.From != ownerID || edge.Line < closure.StartLine || edge.Line > closure.EndLine {
			continue
		}
		switch edge.Kind {
		case basetypes.EdgeCalls, basetypes.EdgeReads, basetypes.EdgeWrites, basetypes.EdgeInstantiates, basetypes.EdgeReferences:
			edge.From = closure.ID
		}
		if edge.Kind != basetypes.EdgeReads || !basetypes.IsUnresolvedTarget(edge.To) {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if local := latestGoClosureLocal(locals[name], edge.Line); local != "" {
			edge.To = local
			edge.TargetModuleClass = basetypes.ModuleLocalProject
			edge.ResolutionState = basetypes.ResolutionResolved
			edge.TargetRelation = basetypes.RelationSameProject
			edge.ResolutionEvidence |= basetypes.EvidenceLexicalScope
			edge.Origin = basetypes.OriginASTResolved
		}
	}
}

func latestGoClosureLocal(locals []goClosureLocal, line int) string {
	selected := ""
	selectedLine, selectedCol := -1, -1
	for _, local := range locals {
		if local.line > line || local.line < selectedLine || local.line == selectedLine && local.col <= selectedCol {
			continue
		}
		selected, selectedLine, selectedCol = local.id, local.line, local.col
	}
	return selected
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
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From:       closureID,
			To:         basetypes.ToNode{NodeKind: kind, Name: name, IsResolved: false},
			Kind:       basetypes.EdgeCaptures,
			SourceFile: em.FilePath,
			Line:       int(n.StartPoint().Row) + 1,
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
