package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/pipeline"
	sitter "github.com/winezer0/parser/tsitter"
)

// NewPHPExtractor 创建新的 PHP 提取器
func NewPHPExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewPhpHandler())
}

// phpCountArguments 统计调用参数的 named child 数量
func phpCountArguments(argsNode *sitter.Node) *int {
	if argsNode == nil {
		return nil
	}
	n := int(argsNode.NamedChildCount())
	return &n
}

// phpCaptureFunctionCall 捕获函数调用表达式 greet($name)
func phpCaptureFunctionCall(node *sitter.Node, src []byte) phpDeferredCall {
	name := ""
	if fnNode := node.ChildByFieldName("function"); fnNode != nil {
		name = fnNode.Content(src)
	}
	argsNode := node.ChildByFieldName("arguments")
	return phpDeferredCall{
		name:     name,
		line:     int(node.StartPoint().Row) + 1,
		node:     node,
		argCount: phpCountArguments(argsNode),
	}
}

// phpCaptureMemberCall 捕获成员方法调用表达式 $obj->method(...)
func phpCaptureMemberCall(node *sitter.Node, src []byte) phpDeferredCall {
	receiver := ""
	if objNode := node.ChildByFieldName("object"); objNode != nil {
		receiver = objNode.Content(src)
	}
	methodName := ""
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		methodName = nameNode.Content(src)
	}
	argsNode := node.ChildByFieldName("arguments")
	return phpDeferredCall{
		name:     methodName,
		receiver: receiver,
		line:     int(node.StartPoint().Row) + 1,
		isMember: true,
		node:     node,
		argCount: phpCountArguments(argsNode),
	}
}

// phpCaptureScopedCall 捕获静态调用表达式 ClassName::method(...)
func phpCaptureScopedCall(node *sitter.Node, src []byte) phpDeferredCall {
	className := ""
	if scopeNode := node.ChildByFieldName("scope"); scopeNode != nil {
		className = scopeNode.Content(src)
	}
	methodName := ""
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		methodName = nameNode.Content(src)
	}
	argsNode := node.ChildByFieldName("arguments")
	return phpDeferredCall{
		name:     methodName,
		receiver: className,
		line:     int(node.StartPoint().Row) + 1,
		isMember: true,
		isStatic: true,
		node:     node,
		argCount: phpCountArguments(argsNode),
	}
}

// phpCaptureNewExpression 捕获 new 构造表达式 new ClassName(...)
func phpCaptureNewExpression(node *sitter.Node, src []byte) phpDeferredCall {
	className := ""
	var argCount *int
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "name", "qualified_name":
			className = child.Content(src)
		case "arguments":
			argCount = phpCountArguments(child)
		}
	}
	return phpDeferredCall{
		name:     className,
		line:     int(node.StartPoint().Row) + 1,
		isNew:    true,
		argCount: argCount,
	}
}

// emitPhpCallEdges 发射 PHP 调用边
func (h *PhpHandler) emitPhpCallEdges(result *basetypes.ExtractionResult, calls []phpDeferredCall, filePath string) {
	funcRanges := langutils.BuildFuncRanges(result)
	for _, c := range calls {
		callerID := langutils.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			callerID = filePath
		}
		var toNode basetypes.ToNode
		switch {
		case c.isNew:
			toNode = basetypes.ToNode{Name: c.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
		case c.isStatic:
			toNode = basetypes.ToNode{TypeName: c.receiver, Method: c.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
		case c.isMember:
			toNode = basetypes.ToNode{TypeName: "*", Method: c.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
		default:
			toNode = basetypes.ToNode{Name: c.name, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindFunction, IsResolved: false}
		}
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
		result.AddEdge(edge)
	}
}
