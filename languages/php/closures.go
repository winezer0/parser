package php

import (
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// phpOrderedClosureIDs returns closure IDs in lexical source order.
func phpOrderedClosureIDs(closures map[string]*sitter.Node) []string {
	ids := make([]string, 0, len(closures))
	for id := range closures {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		left, right := closures[ids[i]], closures[ids[j]]
		if left.StartByte() != right.StartByte() {
			return left.StartByte() < right.StartByte()
		}
		return ids[i] < ids[j]
	})
	return ids
}

// walkPhpNodes recursively walks AST nodes and invokes fn for each node.
// When fn returns false, recursion stops for that node's children.
func walkPhpNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkPhpNodes(node.NamedChild(i), fn)
	}
}

// emitPhpClosureDeclarations emits closure and parameter declarations during P0.
func (h *PhpHandler) emitPhpClosureDeclarations(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, closureBodies map[string]*sitter.Node) {
	if body == nil {
		return
	}
	walkPhpNodes(body, func(n *sitter.Node) bool {
		if n != body && (n.Type() == "function_definition" || n.Type() == "method_declaration") {
			return false
		}
		if n.Type() != "anonymous_function" && n.Type() != "arrow_function" {
			return true
		}
		closureNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(int(n.StartPoint().Row) + 1), FilePath: em.FilePath,
			StartLine: int(n.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
			EndLine: int(n.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(n.EndPoint().Column),
			Language: basetypes.LanguagePHP, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		h.emitPHPFunctionShape(n, src, closureNode)
		em.Result.AddNode(closureNode)
		emitPHPClosureOwnership(ownerID, closureNode.ID, n, em)
		h.emitPHPFunctionShapeSubGraph(closureNode.ID, n, src, em, closureNode.StartLine)
		closureBodies[closureNode.ID] = n
		if closureBody := n.ChildByFieldName("body"); closureBody != nil {
			h.emitPhpClosureDeclarations(closureNode.ID, closureBody, src, em, closureBodies)
		}
		return false
	})
}

func emitPHPClosureOwnership(ownerID, closureID string, sourceNode *sitter.Node, em *tsemitter.NodeEmitter) {
	spec := tsemitter.EdgeSpec{
		From: closureID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeMemberOf,
		SourceNode: sourceNode, Origin: basetypes.OriginASTResolved,
	}
	if basetypes.ToNodeFromID(ownerID).NodeKind == basetypes.KindFile {
		spec.From = ownerID
		spec.To = basetypes.ToNodeFromID(closureID)
		spec.Kind = basetypes.EdgeDefines
	}
	em.Result.AddEdge(em.Edge(spec))
}

// emitPhpClosureCaptures emits capture edges for explicit anonymous-function
// use clauses and implicit arrow-function captures.
func (h *PhpHandler) emitPhpClosureCaptures(closureID string, closure *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	if closure == nil || closureID == "" {
		return
	}
	var captured []string
	if closure.Type() == "anonymous_function" {
		captured, _ = phpClosureUseNames(closure, src)
	} else {
		captured = phpArrowCaptureNames(closure, src)
	}
	seen := make(map[string]bool, len(captured))
	for _, name := range captured {
		name = strings.TrimPrefix(strings.TrimSpace(name), "$")
		// An explicit use clause is authoritative. A captured variable may also
		// be assigned in the closure body (especially with use (&$name)), so it
		// must not be discarded as a local assignment.
		if name == "" || name == "this" || seen[name] {
			continue
		}
		seen[name] = true
		target :=

			em.ToNodeID(basetypes.ToNode{
				NodeKind: basetypes.KindVariable, Name: name, Language: basetypes.LanguagePHP, IsResolved: false,
			})

		edge := em.Edge(tsemitter.EdgeSpec{From: closureID, To: basetypes.ToNodeFromID(target), Kind: basetypes.EdgeCaptures, Line: int(closure.StartPoint().Row) + 1, Meta: map[string]any{basetypes.MetaCapturedVar: name, basetypes.MetaName: name}, Origin: basetypes.OriginASTInferred})

		em.Result.AddEdge(edge)
	}
}

// phpArrowCaptureNames finds direct and nested by-value arrow captures.
func phpArrowCaptureNames(closure *sitter.Node, src []byte) []string {
	if closure == nil || closure.Type() != "arrow_function" {
		return nil
	}
	body := closure.ChildByFieldName("body")
	if body == nil {
		body = closure
	}
	excluded := map[string]bool{}
	for _, name := range phpClosureParamNames(closure, src) {
		excluded[name] = true
	}
	for _, name := range phpClosureLocalNames(body, src) {
		excluded[name] = true
	}
	names := phpClosureBodyVariables(body, src, excluded)
	walkPhpNodes(body, func(node *sitter.Node) bool {
		if node == closure {
			return true
		}
		var nested []string
		switch node.Type() {
		case "arrow_function":
			nested = phpArrowCaptureNames(node, src)
		case "anonymous_function":
			nested, _ = phpClosureUseNames(node, src)
		default:
			return true
		}
		for _, name := range nested {
			name = strings.TrimPrefix(name, "$")
			if !excluded[name] && name != "this" {
				names = append(names, name)
			}
		}
		return false
	})
	return names
}

// phpClosureUseNames reads only this closure's explicit use clause.
func phpClosureUseNames(closure *sitter.Node, src []byte) ([]string, bool) {
	if clause := phpClosureUseClause(closure); clause != nil {
		return phpVariableNames(clause, src), true
	}
	return nil, false
}

// phpClosureValueUseNames excludes by-reference captures from fixed type evidence.
func phpClosureValueUseNames(closure *sitter.Node, src []byte) []string {
	clause := phpClosureUseClause(closure)
	if clause == nil {
		return nil
	}
	var names []string
	for i := 0; i < int(clause.NamedChildCount()); i++ {
		child := clause.NamedChild(i)
		if child != nil && child.Type() == "variable_name" {
			names = append(names, child.Content(src))
		}
	}
	return names
}

// phpClosureUseClause returns the direct use clause of an anonymous function.
func phpClosureUseClause(closure *sitter.Node) *sitter.Node {
	if closure == nil || closure.Type() != "anonymous_function" {
		return nil
	}
	for i := 0; i < int(closure.NamedChildCount()); i++ {
		child := closure.NamedChild(i)
		if child != nil && child.Type() == "anonymous_function_use_clause" {
			return child
		}
	}
	return nil
}

func phpVariableNames(root *sitter.Node, src []byte) []string {
	if root == nil {
		return nil
	}
	var names []string
	walkPhpNodes(root, func(node *sitter.Node) bool {
		if node.Type() == "variable_name" {
			name := strings.TrimSpace(node.Content(src))
			if name != "" {
				names = append(names, name)
			}
		}
		return true
	})
	return names
}

func phpClosureParamNames(closure *sitter.Node, src []byte) []string {
	params := closure.ChildByFieldName("parameters")
	var names []string
	for _, raw := range phpVariableNames(params, src) {
		names = append(names, strings.TrimPrefix(raw, "$"))
	}
	return names
}

func phpClosureLocalNames(body *sitter.Node, src []byte) []string {
	if body == nil || body.Type() == "arrow_function" || body.Type() == "anonymous_function" {
		return nil
	}
	var names []string
	walkPhpNodes(body, func(node *sitter.Node) bool {
		if node != body && (node.Type() == "anonymous_function" || node.Type() == "arrow_function") {
			return false
		}
		if node.Type() != "assignment_expression" {
			return true
		}
		left := node.ChildByFieldName("left")
		if left != nil && (left.Type() == "variable_name" || left.Type() == "variable") {
			name := strings.TrimPrefix(strings.TrimSpace(left.Content(src)), "$")
			if name != "" {
				names = append(names, name)
			}
		}
		return true
	})
	return names
}

func phpClosureBodyVariables(body *sitter.Node, src []byte, excluded map[string]bool) []string {
	if body == nil || body.Type() == "arrow_function" || body.Type() == "anonymous_function" {
		return nil
	}
	var names []string
	walkPhpNodes(body, func(node *sitter.Node) bool {
		if node != body && (node.Type() == "anonymous_function" || node.Type() == "arrow_function") {
			return false
		}
		if node.Type() != "variable_name" {
			return true
		}
		name := strings.TrimPrefix(strings.TrimSpace(node.Content(src)), "$")
		if name == "" || excluded[name] || name == "this" {
			return true
		}
		parent := node.Parent()
		if parent != nil && parent.Type() == "assignment_expression" && parent.ChildByFieldName("left") != nil && parent.ChildByFieldName("left").Equal(node) {
			return true
		}
		names = append(names, name)
		return true
	})
	return names
}
