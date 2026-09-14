package python

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyClosureNodes walks a function body and emits lambda and nested function definitions as closure nodes.
func (h *PyHandler) emitPyClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if body == nil {
		return
	}
	walkPyNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda" && n.Type() != "function_definition" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(startLine),
			StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguagePython, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		closureID := node.ID
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: closureID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf,
			Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		h.emitPyClosureCaptures(closureID, n, src, startLine, em)
		// Do not enter nested function children to avoid duplicate detection.
		return n.Type() == "lambda"
	})
}

// emitPyClosureCaptures detects outer variables captured by nested functions or lambdas and emits EdgeCaptures edges.
func (h *PyHandler) emitPyClosureCaptures(
	ownerID string, funcNode *sitter.Node, src []byte,
	line int, em *tsemitter.NodeEmitter,
) {
	body := funcNode.ChildByFieldName("body")
	if body == nil {
		return
	}
	// Collect function parameter names.
	params := collectPyParamNames(funcNode, src)
	// Collect local variable names assigned in the function body.
	locals := collectPyLocalAssigns(body, src)
	// Merge the exclusion set.
	excluded := make(map[string]bool)
	for _, p := range params {
		excluded[p] = true
	}
	for _, l := range locals {
		excluded[l] = true
	}
	// Walk the function body and collect outer references.
	captured := collectPyCapturedVars(body, src, excluded)
	for _, varName := range captured {
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindVariable, Name: varName,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: ownerID, To: toNode, Kind: basetypes.EdgeCaptures, Line: line,
			Origin: basetypes.OriginASTInferred,
			Meta:   map[string]any{basetypes.MetaCapturedVar: varName}, Classification:

			// collectPyParamNames collects function parameter names.
			basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
		}))
	}
}

func collectPyParamNames(funcNode *sitter.Node, src []byte) []string {
	params := funcNode.ChildByFieldName("parameters")
	if params == nil {
		return nil
	}
	var names []string
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil {
			continue
		}
		name := extractPyParamName(param, src)
		if name != "" && name != "self" && name != "cls" {
			names = append(names, name)
		}
	}
	return names
}

// collectPyLocalAssigns collects local variable names assigned in the function body.
func collectPyLocalAssigns(body *sitter.Node, src []byte) []string {
	locals := make(map[string]bool)
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		t := n.Type()
		// Skip nested functions and classes.
		if t == "function_definition" || t == "class_definition" || t == "lambda" {
			return
		}
		if t == "assignment" {
			left := n.ChildByFieldName("left")
			if left != nil && left.Type() == "identifier" {
				locals[left.Content(src)] = true
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	result := make([]string, 0, len(locals))
	for name := range locals {
		result = append(result, name)
	}
	return result
}

// collectPyCapturedVars collects outer variables referenced in the function body.
func collectPyCapturedVars(body *sitter.Node, src []byte, excluded map[string]bool) []string {
	captured := make(map[string]bool)
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		t := n.Type()
		// Skip nested functions, classes, and lambdas.
		if t == "function_definition" || t == "class_definition" || t == "lambda" {
			return
		}
		if t == "identifier" {
			name := n.Content(src)
			if name == "" || name == "self" || name == "cls" || name == "_" ||
				excluded[name] || isPythonBuiltin(name) || captured[name] {
				return
			}
			// Skip identifiers used as call targets: VulnChild(), func_name().
			if parent := n.Parent(); parent != nil {
				if parent.Type() == "call" {
					if fn := parent.ChildByFieldName("function"); fn != nil && fn.Equal(n) {
						return
					}
				}
				// Skip method names in attribute access: run in child.run.
				if parent.Type() == "attribute" {
					if attr := parent.ChildByFieldName("attribute"); attr != nil && attr.Equal(n) {
						return
					}
				}
			}
			captured[name] = true
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	result := make([]string, 0, len(captured))
	for name := range captured {
		result = append(result, name)
	}
	return result
}
