package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type phpDeferredPropExpr struct {
	name    string
	objName string
	node    *sitter.Node
	line    int
	col     int
	isRead  bool
	isWrite bool
}

func phpIsPropExprWrite(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return false
	}
	switch parent.Type() {
	case "assignment_expression", "augmented_assignment_expression":
		left := parent.ChildByFieldName("left")
		return left != nil && node.Equal(left)
	case "update_expression":
		argument := parent.ChildByFieldName("argument")
		return argument != nil && node.Equal(argument)
	}
	return false
}

// phpIsPropExprRead reports reads including read-modify-write operations.
func phpIsPropExprRead(node *sitter.Node) bool {
	if !phpIsPropExprWrite(node) {
		return true
	}
	return node.Parent().Type() != "assignment_expression"
}

func phpCapturePropExpr(node *sitter.Node, src []byte) phpDeferredPropExpr {
	objName := ""
	if objNode := node.ChildByFieldName("object"); objNode != nil {
		objName = objNode.Content(src)
	}
	name := ""
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		name = nameNode.Content(src)
	}
	return phpDeferredPropExpr{
		name:    name,
		objName: objName,
		node:    node,
		line:    int(node.StartPoint().Row) + 1,
		col:     basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		isRead:  phpIsPropExprRead(node),
		isWrite: phpIsPropExprWrite(node),
	}
}

func (h *PhpHandler) phpEmitFieldReads(propExprs []phpDeferredPropExpr, tenv *phpExpressionContext, em *tsemitter.NodeEmitter, closureBodies map[string]*sitter.Node) {
	for _, expr := range propExprs {
		if !expr.isRead {
			continue
		}
		callerID := phpAccessOwnerAt(expr.node, em.Result, closureBodies)
		if callerID == "" {
			continue
		}
		toTarget, meta := phpFieldTargetAt(expr, tenv)
		edge := em.Edge(tsemitter.EdgeSpec{Kind: basetypes.EdgeReads, Line: expr.line, SourceCol: expr.col, From: callerID, To: toTarget, Meta: meta})
		em.Result.AddEdge(edge)
	}
}

func (h *PhpHandler) phpEmitFieldWrites(propExprs []phpDeferredPropExpr, tenv *phpExpressionContext, em *tsemitter.NodeEmitter, closureBodies map[string]*sitter.Node) {
	for _, expr := range propExprs {
		if !expr.isWrite {
			continue
		}
		callerID := phpAccessOwnerAt(expr.node, em.Result, closureBodies)
		if callerID == "" {
			continue
		}
		toTarget, meta := phpFieldTargetAt(expr, tenv)
		edge := em.Edge(tsemitter.EdgeSpec{Kind: basetypes.EdgeWrites, Line: expr.line, SourceCol: expr.col, From: callerID, To: toTarget, Meta: meta})
		em.Result.AddEdge(edge)
	}
}

// phpFieldTargetAt builds a field endpoint from site-visible type evidence.
func phpFieldTargetAt(expr phpDeferredPropExpr, tenv *phpExpressionContext) (basetypes.ToNode, map[string]any) {
	receiverType := tenv.lookupAt(expr.objName, expr.node)
	recv := expr.objName
	var meta map[string]any
	if receiverType != "" {
		recv = receiverType
		meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	}
	return basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, Language: basetypes.LanguagePHP, IsResolved: false}, meta
}

// phpAccessOwnerAt selects the exact enclosing closure or named callable.
func phpAccessOwnerAt(site *sitter.Node, result *basetypes.ExtractionResult, closureBodies map[string]*sitter.Node) string {
	if site == nil || result == nil {
		return ""
	}
	if owner := phpClosureOwnerAt(closureBodies, site); owner != "" {
		return owner
	}
	for parent := site.Parent(); parent != nil; parent = parent.Parent() {
		kind := basetypes.KindFunction
		if parent.Type() == "method_declaration" {
			kind = basetypes.KindMethod
		}
		if parent.Type() != "method_declaration" && parent.Type() != "function_definition" {
			continue
		}
		line := int(parent.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(parent.StartPoint().Column)
		for _, node := range result.Nodes {
			if node != nil && node.Kind == kind && node.StartLine == line && node.StartCol == col {
				return node.ID
			}
		}
	}
	return ""
}

// phpClosureOwnerAt selects the innermost closure containing an AST site.
func phpClosureOwnerAt(closureBodies map[string]*sitter.Node, site *sitter.Node) string {
	ownerID := ""
	bestSpan := uint32(^uint32(0))
	for id, closure := range closureBodies {
		if closure == nil || site == nil {
			continue
		}
		start, end := closure.StartByte(), closure.EndByte()
		if site.StartByte() < start || site.EndByte() > end || end-start >= bestSpan {
			continue
		}
		ownerID = id
		bestSpan = end - start
	}
	return ownerID
}
