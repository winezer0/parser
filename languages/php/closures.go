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
		closureNode := em.Node(tsemitter.NodeSpec{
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
	body := closure.ChildByFieldName("body")
	if body == nil {
		body = closure
	}
	params := phpClosureParamNames(closure, src)
	locals := phpClosureLocalNames(body, src)
	excluded := make(map[string]bool, len(params)+len(locals))
	for _, name := range params {
		excluded[name] = true
	}
	for _, name := range locals {
		excluded[name] = true
	}

	var captured []string
	explicitUse := false
	if closure.Type() == "anonymous_function" {
		// tree-sitter-php names the closure capture clause
		// "anonymous_function_use_clause". It is distinct from a namespace
		// "use_declaration" and must be queried explicitly.
		if useClause := phpFindDescendant(closure, "anonymous_function_use_clause"); useClause != nil {
			captured = phpVariableNames(useClause, src)
			explicitUse = true
		}
	} else {
		captured = phpClosureBodyVariables(body, src, excluded)
	}
	seen := make(map[string]bool, len(captured))
	for _, name := range captured {
		name = strings.TrimPrefix(strings.TrimSpace(name), "$")
		// An explicit use clause is authoritative. A captured variable may also
		// be assigned in the closure body (especially with use (&$name)), so it
		// must not be discarded as a local assignment.
		if name == "" || name == "this" || (!explicitUse && excluded[name]) || seen[name] {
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

func phpFindDescendant(root *sitter.Node, typ string) *sitter.Node {
	if root == nil {
		return nil
	}
	if root.Type() == typ {
		return root
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		if found := phpFindDescendant(root.NamedChild(i), typ); found != nil {
			return found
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
