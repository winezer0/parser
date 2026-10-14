package csharp

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func normalizeCSharpTypeName(raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return ""
	}
	if index := strings.Index(name, "<"); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndex(name, "."); index >= 0 {
		name = name[index+1:]
	}
	return strings.TrimSuffix(strings.TrimSpace(name), "?")
}

func resolveCSharpReceiverTypeFromText(receiver string, node *sitter.Node, src []byte, callerID string, result *basetypes.ExtractionResult, tenv typeEnv, aliases csharpAliasMap) string {
	if node != nil {
		aliases = csharpAliasesVisibleAt(node, src)
	}
	receiver = strings.TrimSpace(receiver)
	if receiver == "" || receiver == "this" {
		return csharpCallerReceiverType(callerID, result)
	}
	if receiverType, scoped := csharpReceiverTypeAtSite(csharpReceiverSite{node: node, src: src, name: receiver, callerID: callerID, result: result, tenv: tenv, aliases: aliases}); scoped {
		if receiverType != "" {
			return receiverType
		}
		return csharpCallQualifierFallback(node, receiver, aliases)
	}
	if t := tenv[receiver]; t != "" {
		return t
	}
	if src != nil && node != nil && node.Type() == "invocation_expression" {
		return inferCSharpInvocationReturnType(node, src, callerID, result, tenv, buildCSharpMethodInfoIndex(result), aliases)
	}
	return resolveCSharpTypeReference(receiver, aliases)
}

func csharpCallerReceiverType(callerID string, result *basetypes.ExtractionResult) string {
	if result != nil && result.FileFactIndex != nil {
		return result.FileFactIndex.Receiver(callerID)
	}
	for _, node := range result.Nodes {
		if node.ID != callerID {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		return receiver
	}
	return ""
}

func findEnclosingCSharpContainerNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	for current := node.Parent(); current != nil; current = current.Parent() {
		switch current.Type() {
		case "class_declaration", "interface_declaration", "struct_declaration", "record_declaration", "enum_declaration":
			return current
		}
	}
	return nil
}

func csharpContainerName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return strings.TrimSpace(nameNode.Content(src))
}

func csharpContainerKind(node *sitter.Node) basetypes.NodeKind {
	if node == nil {
		return basetypes.KindType
	}
	if node.Type() == "interface_declaration" {
		return basetypes.KindInterface
	}
	return basetypes.KindType
}

func csharpContainerID(filePath string, node *sitter.Node, src []byte, pkgName string, em *tsemitter.NodeEmitter) string {
	name := csharpContainerName(node, src)
	if name == "" {
		return ""
	}
	kind := csharpContainerKind(node)
	startLine := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{
		NodeKind:   kind,
		Name:       name,
		FilePath:   filePath,
		StartLine:  startLine,
		PkgName:    pkgName,
		Language:   basetypes.LanguageCSharp,
		IsResolved: true,
	}
	return em.ToNodeID(toNode)
}

// funcRange is the shared read-only function range index.
type funcRange = basetypes.FuncRangeIndex

// buildFuncRanges builds the shared function range index.
func buildFuncRanges(result *basetypes.ExtractionResult) *funcRange {
	return basetypes.BuildFuncRangeIndex(result)
}

// findEnclosingFunc finds the function containing the given line number.
func findEnclosingFunc(ranges *funcRange, line int) string {
	if ranges == nil {
		return ""
	}
	return ranges.FindEnclosingFunc(line)
}

// buildCSharpDeferredCall uses grammar fields to retain callable names and receiver evidence.
func buildCSharpDeferredCall(node *sitter.Node, src []byte) csharpDeferredCall {
	if node == nil {
		return csharpDeferredCall{}
	}
	function := node.ChildByFieldName("function")
	for function != nil && function.Type() == "parenthesized_expression" {
		function = function.NamedChild(0)
	}
	if function == nil {
		return csharpDeferredCall{}
	}
	if function.Type() == "identifier" || function.Type() == "generic_name" {
		return csharpDeferredCall{name: csharpCallableName(function, src)}
	}
	receiver, name := csharpCallMemberParts(function)
	if receiver == nil || name == nil {
		return csharpDeferredCall{name: strings.TrimSpace(function.Content(src))}
	}
	return csharpDeferredCall{name: csharpCallableName(name, src), receiver: strings.TrimSpace(receiver.Content(src)), isMember: true}
}

// csharpCallableName extracts a generic callable's identifier without its type arguments.
func csharpCallableName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "generic_name" {
		node = firstCSharpIdentifier(node)
	}
	if node == nil {
		return ""
	}
	return strings.TrimSpace(node.Content(src))
}

// csharpCallMemberParts returns receiver and name nodes for direct or conditional member calls.
func csharpCallMemberParts(function *sitter.Node) (*sitter.Node, *sitter.Node) {
	if function == nil {
		return nil, nil
	}
	switch function.Type() {
	case "member_access_expression":
		return function.ChildByFieldName("expression"), function.ChildByFieldName("name")
	case "conditional_access_expression":
		return csharpConditionalMemberParts(function)
	case "member_binding_expression":
		parent := function.Parent()
		if parent != nil && parent.Type() == "conditional_access_expression" {
			return parent.ChildByFieldName("condition"), function.ChildByFieldName("name")
		}
	}
	return nil, nil
}
func buildCSharpCallKey(call csharpDeferredCall) string {
	return fmt.Sprintf("%d|%t|%s|%s", call.line, call.isMember, call.receiver, call.name)
}

func inferCSharpInvocationReturnType(node *sitter.Node, src []byte, callerID string, result *basetypes.ExtractionResult, tenv typeEnv, methods csharpMethodInfoIndex, aliases csharpAliasMap) string {
	if node == nil || node.Type() != "invocation_expression" {
		return ""
	}
	call := buildCSharpDeferredCall(node, src)
	if call.name == "" {
		return ""
	}
	receiverType := ""
	if call.isMember {
		function := node.ChildByFieldName("function")
		var receiverNode *sitter.Node
		if function != nil && function.Type() == "member_access_expression" {
			receiverNode = function.ChildByFieldName("expression")
		}
		receiverType = resolveCSharpReceiverTypeFromText(call.receiver, receiverNode, src, callerID, result, tenv, aliases)
	} else {
		receiverType = csharpCallerReceiverType(callerID, result)
	}
	if receiverType == "" {
		return ""
	}
	method := methods[receiverType+"::"+call.name]
	if method.returnType == "" {
		return ""
	}
	return method.returnType
}

func isStaticMember(node *sitter.Node, src []byte) bool {
	for current := node; current != nil; current = current.Parent() {
		for index := 0; index < int(current.NamedChildCount()); index++ {
			child := current.NamedChild(index)
			if child == nil || child.Type() != "modifier" {
				continue
			}
			if strings.TrimSpace(child.Content(src)) == "static" {
				return true
			}
		}
		if current.Type() == "field_declaration" || current.Type() == "property_declaration" || current.Type() == "method_declaration" {
			break
		}
	}
	return false
}

func inferCSharpLocalType(node *sitter.Node, src []byte, callerID string, result *basetypes.ExtractionResult, tenv typeEnv, methodInfoIndex csharpMethodInfoIndex, aliases csharpAliasMap) (string, string) {
	if node == nil || node.Type() != "local_declaration_statement" {
		return "", ""
	}
	var decl *sitter.Node
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "variable_declaration" {
			decl = child
			break
		}
	}
	if decl == nil {
		return "", ""
	}
	typeNode := decl.ChildByFieldName("type")
	if typeNode == nil {
		return "", ""
	}
	declType := resolveCSharpTypeReference(typeNode.Content(src), aliases)
	var declarator *sitter.Node
	for index := 0; index < int(decl.NamedChildCount()); index++ {
		child := decl.NamedChild(index)
		if child != nil && child.Type() == "variable_declarator" {
			declarator = child
			break
		}
	}
	if declarator == nil {
		return "", ""
	}
	nameNode := declarator.ChildByFieldName("name")
	if nameNode == nil {
		return "", ""
	}
	name := strings.TrimSpace(nameNode.Content(src))
	if name == "" {
		return "", ""
	}
	if declType != "var" {
		return name, declType
	}
	valueNode := declarator.ChildByFieldName("value")
	if valueNode == nil {
		for index := 0; index < int(declarator.NamedChildCount()); index++ {
			child := declarator.NamedChild(index)
			if child != nil && (child.Type() == "object_creation_expression" || child.Type() == "invocation_expression") {
				valueNode = child
				break
			}
		}
	}
	if valueNode == nil {
		return "", ""
	}
	if valueNode.Type() == "object_creation_expression" {
		initType := valueNode.ChildByFieldName("type")
		if initType == nil {
			return "", ""
		}
		resolvedType := resolveCSharpTypeReference(initType.Content(src), aliases)
		if resolvedType == "" {
			return "", ""
		}
		return name, resolvedType
	}
	if valueNode.Type() != "invocation_expression" {
		return "", ""
	}
	resolvedType := inferCSharpInvocationReturnType(valueNode, src, callerID, result, tenv, methodInfoIndex, aliases)
	if resolvedType == "" {
		return "", ""
	}
	return name, resolvedType
}
