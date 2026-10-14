package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type csharpFieldInfo struct {
	id        string
	fieldType string
	isStatic  bool
}

type csharpFieldInfoIndex map[string]csharpFieldInfo

type csharpReadContext struct {
	src     []byte
	result  *basetypes.ExtractionResult
	tenv    typeEnv
	aliases csharpAliasMap
	em      *tsemitter.NodeEmitter
	owners  csharpFunctionBodyIndex
	ranges  *funcRange
	methods csharpMethodInfoIndex
	fields  csharpFieldInfoIndex
}

// csharpFieldAccessEvidence retains unresolved accesses without inventing receiver type evidence.
func csharpFieldAccessEvidence(field csharpFieldInfo, receiverType, rawReceiver, name string) (basetypes.ToNode, map[string]any) {
	meta := map[string]any(nil)
	if receiverType != "" {
		meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		if field.isStatic {
			meta[basetypes.MetaIsStaticAccess] = true
		}
	} else {
		receiverType = rawReceiver
	}
	if field.id != "" {
		return basetypes.ToNode{ID: field.id, IsResolved: true}, meta
	}
	return basetypes.ToNode{NodeKind: basetypes.KindField, Name: name, TypeName: receiverType, Language: basetypes.LanguageCSharp, IsResolved: false}, meta
}

func buildCSharpFieldInfoIndex(result *basetypes.ExtractionResult) csharpFieldInfoIndex {
	index := make(csharpFieldInfoIndex)
	if result != nil && result.FileFactIndex != nil {
		for _, nodes := range result.FileFactIndex.FieldsByReceiver() {
			for _, node := range nodes {
				if node == nil || node.Kind != basetypes.KindField {
					continue
				}
				receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
				if receiver == "" || node.Name == "" {
					continue
				}
				fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
				isStatic, _ := node.Meta[basetypes.MetaIsStatic].(bool)
				index[receiver+"::"+node.Name] = csharpFieldInfo{id: node.ID, fieldType: normalizeCSharpTypeName(fieldType), isStatic: isStatic}
			}
		}
		return index
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" || node.Name == "" {
			continue
		}
		fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
		isStatic, _ := node.Meta[basetypes.MetaIsStatic].(bool)
		index[receiver+"::"+node.Name] = csharpFieldInfo{
			id:        node.ID,
			fieldType: normalizeCSharpTypeName(fieldType),
			isStatic:  isStatic,
		}
	}
	return index
}

func (h *CSharpHandler) emitCSharpReads(filePath string, src []byte, result *basetypes.ExtractionResult, tenv typeEnv, aliases csharpAliasMap, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	root := em.Root
	if root == nil {
		return
	}
	if index == nil {
		if result != nil && result.FileFactIndex != nil && result.FileFactIndex.SyntaxFacts() != nil {
			index = result.FileFactIndex.SyntaxFacts()
		}
	}
	if index == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	owners := buildCSharpFunctionBodyIndex(root, funcRanges, result, src)
	methodInfoIndex := buildCSharpMethodInfoIndex(result)
	fieldInfoIndex := buildCSharpFieldInfoIndex(result)
	for _, node := range index.Nodes("member_access_expression") {
		if !csharpIsReadableMemberAccess(node) {
			continue
		}
		callerID := csharpOwnerIDAt(node, owners, funcRanges)
		if callerID == "" {
			continue
		}
		receiverNode := node.ChildByFieldName("expression")
		nameNode := node.ChildByFieldName("name")
		if receiverNode == nil || nameNode == nil {
			continue
		}
		receiverType := resolveCSharpValueTypeFromNode(receiverNode, src, callerID, result, tenv, methodInfoIndex, fieldInfoIndex, aliases)
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		field := fieldInfoIndex[receiverType+"::"+name]
		toNode, meta := csharpFieldAccessEvidence(field, receiverType, strings.TrimSpace(receiverNode.Content(src)), name)
		csharpStampImportAliasEvidence(meta, receiverNode, strings.TrimSpace(receiverNode.Content(src)), receiverType, src)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, SourceNode: node, Meta: meta})
		result.AddEdge(edge)
	}
	context := csharpReadContext{
		src: src, result: result, tenv: tenv, aliases: aliases, em: em,
		owners: owners, ranges: funcRanges, methods: methodInfoIndex, fields: fieldInfoIndex,
	}
	for _, node := range index.Nodes("conditional_access_expression") {
		context.emitConditionalRead(node)
	}
}

func csharpIsReadableMemberAccess(node *sitter.Node) bool {
	if node == nil || node.Type() != "member_access_expression" {
		return false
	}
	if node.ChildByFieldName("expression") == nil || node.ChildByFieldName("name") == nil {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return true
	}
	if parent.Type() == "invocation_expression" {
		function := parent.ChildByFieldName("function")
		if function != nil && function.Equal(node) {
			return false
		}
	}
	if parent.Type() == "assignment_expression" {
		left := parent.ChildByFieldName("left")
		if left != nil && left.Equal(node) {
			operator := parent.ChildByFieldName("operator")
			if operator == nil && parent.ChildCount() > 1 {
				operator = parent.Child(1)
			}
			return operator != nil && operator.Type() != "="
		}
	}
	return true
}

func resolveCSharpValueTypeFromNode(node *sitter.Node, src []byte, callerID string, result *basetypes.ExtractionResult, tenv typeEnv, methods csharpMethodInfoIndex, fields csharpFieldInfoIndex, aliases csharpAliasMap) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "invocation_expression":
		return inferCSharpInvocationReturnType(node, src, callerID, result, tenv, methods, aliases)
	case "member_access_expression":
		return inferCSharpMemberAccessType(node, src, callerID, result, tenv, methods, fields, aliases)
	default:
		return resolveCSharpReceiverTypeFromText(strings.TrimSpace(node.Content(src)), node, src, callerID, result, tenv, aliases)
	}
}

func inferCSharpMemberAccessType(node *sitter.Node, src []byte, callerID string, result *basetypes.ExtractionResult, tenv typeEnv, methods csharpMethodInfoIndex, fields csharpFieldInfoIndex, aliases csharpAliasMap) string {
	if node == nil || node.Type() != "member_access_expression" {
		return ""
	}
	receiverNode := node.ChildByFieldName("expression")
	nameNode := node.ChildByFieldName("name")
	if receiverNode == nil || nameNode == nil {
		return ""
	}
	receiverType := resolveCSharpValueTypeFromNode(receiverNode, src, callerID, result, tenv, methods, fields, aliases)
	if receiverType == "" {
		return ""
	}
	name := strings.TrimSpace(nameNode.Content(src))
	if name == "" {
		return ""
	}
	field := fields[receiverType+"::"+name]
	return field.fieldType
}

type csharpReceiverSite struct {
	node     *sitter.Node
	src      []byte
	name     string
	callerID string
	result   *basetypes.ExtractionResult
	tenv     typeEnv
	aliases  csharpAliasMap
}

// csharpReceiverTypeAtSite resolves a local or parameter only inside its enclosing callable.
func csharpReceiverTypeAtSite(site csharpReceiverSite) (string, bool) {
	if site.node == nil || site.src == nil || site.node.Type() != "identifier" {
		return "", false
	}
	callable := csharpEnclosingCallable(site.node)
	if callable == nil {
		return "", false
	}
	resolved := ""
	methods := buildCSharpMethodInfoIndex(site.result)
	var walk func(*sitter.Node)
	walk = func(current *sitter.Node) {
		if current == nil || current.StartByte() >= site.node.StartByte() {
			return
		}
		if current != callable && csharpIsCallableNode(current) {
			return
		}
		if current.Type() == "local_declaration_statement" && current.EndByte() <= site.node.StartByte() && csharpIsAncestor(current.Parent(), site.node) {
			name, typeName := inferCSharpLocalType(current, site.src, site.callerID, site.result, site.tenv, methods, site.aliases)
			if name == site.name {
				resolved = typeName
			}
		}
		for i := 0; i < int(current.NamedChildCount()); i++ {
			walk(current.NamedChild(i))
		}
	}
	walk(callable)
	if resolved != "" {
		return resolved, true
	}
	if parameterType := csharpParameterTypeAtSite(callable, site.src, site.name, site.aliases); parameterType != "" {
		return parameterType, true
	}
	resolved = resolveCSharpTypeReference(site.name, site.aliases)
	if site.result != nil && site.result.FileFactIndex != nil && len(site.result.FileFactIndex.TypesNamed(resolved)) > 0 {
		return resolved, true
	}
	if site.aliases[site.name] != "" {
		return resolved, true
	}
	return "", true
}

// csharpEnclosingCallable finds the declaration that owns a receiver expression.
func csharpEnclosingCallable(node *sitter.Node) *sitter.Node {
	for current := node.Parent(); current != nil; current = current.Parent() {
		if csharpIsCallableNode(current) {
			return current
		}
	}
	return nil
}

// csharpIsCallableNode separates local type lookup from sibling and nested callables.
func csharpIsCallableNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "method_declaration", "constructor_declaration", "local_function_statement", "lambda_expression", "anonymous_method_expression":
		return true
	}
	return false
}

// csharpIsAncestor checks whether a local declaration's block contains the access.
func csharpIsAncestor(scope, node *sitter.Node) bool {
	for current := node; current != nil; current = current.Parent() {
		if current.Equal(scope) {
			return true
		}
	}
	return false
}

// csharpParameterTypeAtSite recovers a direct parameter type without a file-global fallback.
func csharpParameterTypeAtSite(callable *sitter.Node, src []byte, name string, aliases csharpAliasMap) string {
	parameters := callable.ChildByFieldName("parameters")
	if parameters == nil {
		return ""
	}
	for _, parameter := range csharpParameterNodes(callable) {
		paramName, paramType := parameter.ChildByFieldName("name"), parameter.ChildByFieldName("type")
		if paramName != nil && paramType != nil && strings.TrimSpace(paramName.Content(src)) == name {
			return resolveCSharpTypeReference(paramType.Content(src), aliases)
		}
	}
	return ""
}

// csharpCallQualifierFallback preserves unresolved static call qualifiers without typing field access.
func csharpCallQualifierFallback(node *sitter.Node, receiver string, aliases csharpAliasMap) string {
	if node == nil {
		return ""
	}
	member := node.Parent()
	if member == nil || member.Type() != "member_access_expression" {
		return ""
	}
	call := member.Parent()
	if call == nil || call.Type() != "invocation_expression" {
		return ""
	}
	function := call.ChildByFieldName("function")
	if function == nil || !function.Equal(member) {
		return ""
	}
	return resolveCSharpTypeReference(receiver, aliases)
}

// emitConditionalRead emits a resolved field read for receiver?.Member syntax.
func (context csharpReadContext) emitConditionalRead(node *sitter.Node) {
	if !csharpIsReadableConditionalAccess(node) {
		return
	}
	receiverNode, nameNode := csharpConditionalMemberParts(node)
	if receiverNode == nil || nameNode == nil {
		return
	}
	callerID := csharpOwnerIDAt(node, context.owners, context.ranges)
	if callerID == "" {
		return
	}
	receiverType := resolveCSharpValueTypeFromNode(receiverNode, context.src, callerID, context.result, context.tenv, context.methods, context.fields, context.aliases)
	name := strings.TrimSpace(nameNode.Content(context.src))
	if name == "" {
		return
	}
	field := context.fields[receiverType+"::"+name]
	toNode, meta := csharpFieldAccessEvidence(field, receiverType, strings.TrimSpace(receiverNode.Content(context.src)), name)
	csharpStampImportAliasEvidence(meta, receiverNode, strings.TrimSpace(receiverNode.Content(context.src)), receiverType, context.src)
	context.result.AddEdge(context.em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, SourceNode: node, Meta: meta}))
}

// csharpConditionalMemberParts returns the condition and member binding of receiver?.Member.
func csharpConditionalMemberParts(node *sitter.Node) (*sitter.Node, *sitter.Node) {
	if node == nil || node.Type() != "conditional_access_expression" {
		return nil, nil
	}
	receiver := node.ChildByFieldName("condition")
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "member_binding_expression" {
			return receiver, child.ChildByFieldName("name")
		}
	}
	return receiver, nil
}

// csharpIsReadableConditionalAccess rejects a conditional member used as an invocation target.
func csharpIsReadableConditionalAccess(node *sitter.Node) bool {
	if node == nil || node.Type() != "conditional_access_expression" {
		return false
	}
	parent := node.Parent()
	if parent == nil || parent.Type() != "invocation_expression" {
		return true
	}
	function := parent.ChildByFieldName("function")
	return function == nil || !function.Equal(node)
}
