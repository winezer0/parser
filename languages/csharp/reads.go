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

// record keeps conflicting receiver spellings unresolved, independently of order.
func (index csharpFieldInfoIndex) record(key string, field csharpFieldInfo) {
	if previous, exists := index[key]; exists && previous.id != field.id {
		index[key] = csharpFieldInfo{}
		return
	}
	index[key] = field
}

type csharpReadContext struct {
	src         []byte
	result      *basetypes.ExtractionResult
	expressions csharpExpressionContext
	em          *tsemitter.NodeEmitter
	owners      csharpFunctionBodyIndex
	ranges      *funcRange
	methods     csharpMethodInfoIndex
	fields      csharpFieldInfoIndex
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
				index.record(receiver+"::"+node.Name, csharpFieldInfo{id: node.ID, fieldType: normalizeCSharpTypeName(fieldType), isStatic: isStatic})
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
		index.record(receiver+"::"+node.Name, csharpFieldInfo{
			id:        node.ID,
			fieldType: normalizeCSharpTypeName(fieldType),
			isStatic:  isStatic,
		})
	}
	return index
}

func (h *CSharpHandler) emitCSharpReads(expressions csharpExpressionContext, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	src, result := expressions.src, expressions.result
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
	if expressions.owners != nil {
		owners = expressions.owners
	}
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
		receiverType := expressions.forCaller(callerID).valueType(receiverNode)
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		field := fieldInfoIndex[receiverType+"::"+name]
		toNode, meta := csharpFieldAccessEvidence(field, receiverType, strings.TrimSpace(receiverNode.Content(src)), name)
		expressions.stampAliasEvidence(meta, receiverNode, strings.TrimSpace(receiverNode.Content(src)))
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, SourceNode: node, Meta: meta})
		result.AddEdge(edge)
	}
	context := csharpReadContext{
		src: src, result: result, expressions: expressions, em: em,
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
	receiverType := context.expressions.forCaller(callerID).valueType(receiverNode)
	name := strings.TrimSpace(nameNode.Content(context.src))
	if name == "" {
		return
	}
	field := context.fields[receiverType+"::"+name]
	toNode, meta := csharpFieldAccessEvidence(field, receiverType, strings.TrimSpace(receiverNode.Content(context.src)), name)
	context.expressions.stampAliasEvidence(meta, receiverNode, strings.TrimSpace(receiverNode.Content(context.src)))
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
