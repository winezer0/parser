package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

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

// emitPhpClosureNodes walks function or method bodies, finds anonymous and arrow functions, and emits closure nodes and edges.
func (h *PhpHandler) emitPhpClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, closureBodies map[string]*sitter.Node) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkPhpNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "anonymous_function" && n.Type() != "arrow_function" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := &basetypes.Node{
			Kind:      basetypes.KindClosure,
			Name:      basetypes.MakeClosureName(startLine),
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(n.EndPoint().Row) + 1,
			Language:  basetypes.LanguagePHP,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       node.ID,
			To:         ownerID,
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		if closureBodies != nil {
			closureBodies[node.ID] = n
		}
		h.emitPhpClosureCaptures(node.ID, n, src, em)
		return false
	})
}

func indexPhpClosureBodies(root *sitter.Node, em *tsemitter.NodeEmitter) map[string]*sitter.Node {
	bodies := map[string]*sitter.Node{}
	walkPhpNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "anonymous_function" && n.Type() != "arrow_function" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := &basetypes.Node{
			Kind: basetypes.KindClosure, Name: basetypes.MakeClosureName(startLine),
			FilePath: em.FilePath, StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguagePHP, Meta: map[string]any{basetypes.MetaIsClosure: true},
		}
		bodies[em.PrepareNode(node).ID] = n
		return false
	})
	return bodies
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
		target := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			NodeKind: basetypes.KindVariable, Name: name, Language: basetypes.LanguagePHP, IsResolved: false,
		}, em.Context)
		edge := em.Edge(tsemitter.EdgeSpec{From: closureID, To: basetypes.ToNodeFromID(target), Kind: basetypes.EdgeCaptures, Line: int(closure.StartPoint().Row) + 1, Meta: map[string]any{basetypes.MetaCapturedVar: name, basetypes.MetaName: name}})
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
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
