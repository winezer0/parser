package php

import (
	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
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
func emitPhpCallEdges(result *basetypes.ExtractionResult, calls []phpDeferredCall, filePath string) {
	funcRanges := langutils2.BuildFuncRanges(result)
	for _, c := range calls {
		callerID := langutils2.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			callerID = filePath
		}
		var toNode basetypes.ToNode
		switch {
		case c.isNew:
			toNode = langutils2.BuildSymbolToNode(c.name, basetypes.LanguagePHP, basetypes.KindType)
		case c.isStatic:
			toNode = langutils2.BuildMemberToNode(c.receiver, c.name, basetypes.LanguagePHP)
		case c.isMember:
			toNode = langutils2.BuildMemberToNode("*", c.name, basetypes.LanguagePHP)
		default:
			toNode = langutils2.BuildSymbolToNode(c.name, basetypes.LanguagePHP, basetypes.KindFunction)
		}
		toNode.ArgCount = c.argCount
		result.Edges = append(result.Edges, basetypes.MakeEdge(
			basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, c.line,
		))
	}
}
