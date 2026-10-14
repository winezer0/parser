package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type kotlinBranchContext struct {
	aliases kotlinAliasMap
	src     []byte
}

// kotlinAssignedFieldID resolves a member assignment against declared file fields.
func (w *ktFlowWalker) kotlinAssignedFieldID(receiver *sitter.Node, fieldName string) string {
	if receiver == nil || fieldName == "" {
		return ""
	}
	name := receiver.Content(w.src)
	receiverType := kotlinReceiverTypeForCall(receiver, name, nil, w.src)
	if receiverType == "" && receiver.Type() != "simple_identifier" {
		receiverType = w.resolveKotlinExprType(receiver)
	}
	return w.fieldIndex[receiverType+"::"+fieldName].id
}

// kotlinJoinReceiverBranches retains a receiver type only when every path agrees.
func kotlinJoinReceiverBranches(node *sitter.Node, receiver, incoming string, found bool, context kotlinBranchContext) (string, bool) {
	branches := []*sitter.Node{}
	complete := false
	switch node.Type() {
	case "if_expression":
		branches = append(branches, node.ChildByFieldName("consequence"))
		alternative := node.ChildByFieldName("alternative")
		if alternative != nil {
			branches = append(branches, alternative)
			complete = true
		}
	case "when_expression":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			entry := node.NamedChild(i)
			if entry == nil || entry.Type() != "when_entry" {
				continue
			}
			branches = append(branches, kotlinFindChild(entry, "control_structure_body"))
			if kotlinWhenElseEntry(entry, context.src) {
				complete = true
			}
		}
	}
	if len(branches) == 0 {
		return incoming, found
	}
	joined, anyFound := "", found
	reachable := 0
	for _, branch := range branches {
		if kotlinBranchExits(branch, context.src) {
			continue
		}
		branchType, branchFound := incoming, found
		if kotlinBranchShadowsReceiver(branch, receiver, context.src) {
			if kotlinBranchWritesReceiver(branch, receiver, context.src) {
				branchType, branchFound = "", true
			}
		} else {
			branchType, branchFound = kotlinBranchReceiverState(branch, receiver, incoming, found, context)
		}
		anyFound = anyFound || branchFound
		if reachable == 0 {
			joined = branchType
		} else if joined != branchType {
			joined = ""
		}
		reachable++
	}
	if reachable == 0 {
		if !complete {
			return incoming, found
		}
		return "", true
	}
	if !complete && joined != incoming {
		joined = ""
	}
	return joined, anyFound
}

// kotlinWhenElseEntry recognizes only the explicit else keyword token.
func kotlinWhenElseEntry(entry *sitter.Node, src []byte) bool {
	if entry == nil {
		return false
	}
	for i := 0; i < int(entry.ChildCount()); i++ {
		child := entry.Child(i)
		if child != nil && child.Type() == "else" && child.Content(src) == "else" {
			return true
		}
	}
	return false
}

// kotlinBranchWritesReceiver detects assignments that may target an outer binding.
func kotlinBranchWritesReceiver(node *sitter.Node, receiver string, src []byte) bool {
	if node == nil || node.Type() == "function_declaration" || node.Type() == "lambda_literal" || node.Type() == "anonymous_function" {
		return false
	}
	if node.Type() == "assignment" && kotlinAssignedName(node, src) == receiver {
		return true
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if kotlinBranchWritesReceiver(node.NamedChild(i), receiver, src) {
			return true
		}
	}
	return false
}

// kotlinBranchExits reports branches whose final statement cannot reach the join.
func kotlinBranchExits(node *sitter.Node, src []byte) bool {
	for node != nil && (node.Type() == "control_structure_body" || node.Type() == "statements") && node.NamedChildCount() > 0 {
		node = node.NamedChild(int(node.NamedChildCount()) - 1)
	}
	if node == nil || node.Type() != "jump_expression" {
		return false
	}
	statement := strings.TrimSpace(node.Content(src))
	return strings.HasPrefix(statement, "return") || strings.HasPrefix(statement, "throw")
}

// kotlinBranchReceiverState evaluates assignments without exporting branch-local shadows.
func kotlinBranchReceiverState(node *sitter.Node, receiver, incoming string, found bool, context kotlinBranchContext) (string, bool) {
	if node == nil {
		return incoming, found
	}
	if node.Type() == "if_expression" || node.Type() == "when_expression" {
		return kotlinJoinReceiverBranches(node, receiver, incoming, found, context)
	}
	if node.Type() == "for_statement" || node.Type() == "while_statement" || node.Type() == "do_while_statement" || node.Type() == "try_expression" {
		if kotlinBranchWritesReceiver(node, receiver, context.src) {
			return "", true
		}
		return incoming, found
	}
	if node.Type() == "function_declaration" || node.Type() == "lambda_literal" || node.Type() == "anonymous_function" {
		return incoming, found
	}
	if node.Type() == "assignment" && kotlinAssignedName(node, context.src) == receiver {
		right := node.NamedChild(1)
		typeName := resolveKotlinTypeName(kotlinConstructorType(right, context.src), context.aliases)
		if typeName == "" && right != nil && right.Type() == "simple_identifier" {
			if right.Content(context.src) == receiver {
				return incoming, true
			}
			typeName = kotlinReceiverTypeForCall(right, right.Content(context.src), context.aliases, context.src)
		}
		return typeName, true
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		incoming, found = kotlinBranchReceiverState(node.NamedChild(i), receiver, incoming, found, context)
	}
	return incoming, found
}

// kotlinBranchShadowsReceiver rejects branch-local declarations of the receiver.
func kotlinBranchShadowsReceiver(node *sitter.Node, receiver string, src []byte) bool {
	if node == nil || node.Type() == "function_declaration" || node.Type() == "lambda_literal" || node.Type() == "anonymous_function" {
		return false
	}
	if node.Type() == "property_declaration" {
		name, _ := kotlinLocalDeclaration(node, nil, src)
		return name == receiver
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if kotlinBranchShadowsReceiver(node.NamedChild(i), receiver, src) {
			return true
		}
	}
	return false
}

// kotlinReceiverRootType resolves an explicit type qualifier's leading name.
func kotlinReceiverRootType(receiver string, aliases kotlinAliasMap) string {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" {
		return ""
	}
	if idx := strings.Index(receiver, "."); idx >= 0 {
		receiver = receiver[:idx]
	}
	return resolveKotlinTypeName(receiver, aliases)
}

// emitKotlinMemberRead emits a resolved or unresolved Kotlin field read.
func (w *ktFlowWalker) emitKotlinMemberRead(node *sitter.Node, line int) {
	receiverNode := kotlinNavigationReceiver(node)
	fieldName := kotlinNavigationFieldName(node, w.src)
	if receiverNode == nil || fieldName == "" {
		return
	}
	receiverText := receiverNode.Content(w.src)
	if receiverText == "" {
		return
	}
	receiverType := kotlinReceiverTypeForCall(node, receiverText, nil, w.src)
	if receiverType == "" && receiverNode.Type() != "simple_identifier" {
		receiverType = w.resolveKotlinExprType(receiverNode)
	}
	toNode := w.handler.kotlinFieldTarget(w.em.Result, receiverType, receiverText, fieldName)
	var meta map[string]any
	if receiverType != "" {
		meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	}
	ownerID := kotlinFieldOwnerAt(node, w.em.Result, w.ownerID)
	edge := w.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeReads, Line: line, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), Meta: meta})
	w.em.Result.AddEdge(edge)
}

// emitKotlinMemberWrite emits a resolved or unresolved Kotlin field write.
func (w *ktFlowWalker) emitKotlinMemberWrite(receiver *sitter.Node, fieldName string, line int) {
	receiverText := ""
	if receiver != nil {
		receiverText = receiver.Content(w.src)
	}
	if receiverText == "" || fieldName == "" {
		return
	}
	receiverType := kotlinReceiverTypeForCall(receiver, receiverText, nil, w.src)
	if receiverType == "" && receiver.Type() != "simple_identifier" {
		receiverType = w.resolveKotlinExprType(receiver)
	}
	toNode := w.handler.kotlinFieldTarget(w.em.Result, receiverType, receiverText, fieldName)
	var meta map[string]any
	if receiverType != "" {
		meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	}
	ownerID := kotlinFieldOwnerAt(receiver, w.em.Result, w.ownerID)
	edge := w.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeWrites, Line: line, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(receiver.StartPoint().Column), Meta: meta})
	w.em.Result.AddEdge(edge)
}
