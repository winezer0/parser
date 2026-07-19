package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitJSFunctionShapeSubGraph 发射 JavaScript 函数签名的子图节点和边：
//   - KindParam 节点 + EdgeParamOf（形参）
//   - EdgeTypedAs（形参 → 类型标注，无显式类型时默认 any）
//   - EdgeReturns（函数 → 返回值类型，无显式类型时默认 any）
//
// 与 emitJSFunctionShape（元数据填充）独立运行
func (h *JSHandler) emitJSFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if declNode == nil {
		return
	}
	callable := findJSCallableNode(declNode)
	if callable == nil {
		return
	}
	params := callable.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil {
			continue
		}
		name := extractJSParamName(param, src)
		if name == "" {
			continue
		}
		startLine := int(param.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		paramID := jsParamNodeID(name, pos, filePath, startLine, pc)
		node := &basetypes.Node{
			ID:        paramID,
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			StartCol:  int(param.StartPoint().Column),
			EndLine:   int(param.EndPoint().Row) + 1,
			EndCol:    int(param.EndPoint().Column),
			Language:  "javascript",
			Meta:      map[string]any{basetypes.MetaPosition: pos},
		}
		basetypes.ApplyParserContextToNode(node, pc)
		result.AddNode(node)
		edgeParamOf := &basetypes.Edge{
			From:       paramID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		basetypes.ApplyParserContextToEdge(edgeParamOf, pc)
		result.AddEdge(edgeParamOf)
		// 提取参数类型声明并发射 typed_as 边
		// 无显式类型标注时默认使用 any 类型（JS 动态语言特性）
		typeName := basetypes.TypeNameAny
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			if tn := typeNode.Content(src); tn != "" {
				typeName = tn
			}
		}
		edgeTypedAs := &basetypes.Edge{
			From:       paramID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: typeName, IsResolved: false}, pc),
			Kind:       basetypes.EdgeTypedAs,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTInferred,
		}
		basetypes.ApplyParserContextToEdge(edgeTypedAs, pc)
		result.AddEdge(edgeTypedAs)
		pos++
	}
	// 发射返回类型边
	// 无显式返回类型标注时默认使用 any 类型
	retType := jsReturnType(callable, src)
	if retType == "" {
		retType = basetypes.TypeNameAny
	}
	edge := &basetypes.Edge{
		From:       ownerID,
		To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: retType, IsResolved: false}, pc),
		Kind:       basetypes.EdgeReturns,
		SourceFile: filePath,
		Line:       declLine,
		Origin:     basetypes.OriginASTInferred,
	}
	basetypes.ApplyParserContextToEdge(edge, pc)
	result.AddEdge(edge)
}

// emitJSFunctionShape 提取 JS/TS 函数/方法的参数与返回类型元数据。
func (h *JSHandler) emitJSFunctionShape(node *sitter.Node, src []byte, target *basetypes.Node) {
	if node == nil || target == nil {
		return
	}
	callable := findJSCallableNode(node)
	if callable == nil {
		return
	}
	meta := target.Meta
	if meta == nil {
		meta = map[string]any{}
		target.Meta = meta
	}
	if params := jsParamNames(callable, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	target.ArgCount = langutils.CountFieldNamedChildren(callable, "parameters")
	if ret := jsReturnType(callable, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

func jsParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		return nil
	}
	var params []string
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		child := paramsNode.NamedChild(i)
		if child == nil {
			continue
		}
		name := extractJSParamName(child, src)
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func extractJSParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier":
		return node.Content(src)
	case "required_parameter":
		return node.Content(src)
	case "assignment_pattern":
		left := node.ChildByFieldName("left")
		if left != nil {
			return extractJSParamName(left, src)
		}
		return ""
	case "rest_pattern":
		if named := node.NamedChild(0); named != nil {
			return "..." + named.Content(src)
		}
		return ""
	case "object_pattern":
		return node.Content(src)
	case "array_pattern":
		return node.Content(src)
	}
	return ""
}

func jsReturnType(node *sitter.Node, src []byte) string {
	returnNode := node.ChildByFieldName("return_type")
	if returnNode == nil {
		return ""
	}
	return returnNode.Content(src)
}

func jsCallableArgCount(node *sitter.Node) *int {
	callable := findJSCallableNode(node)
	if callable == nil {
		return nil
	}
	params := callable.ChildByFieldName("parameters")
	if params != nil {
		return langutils.CountNamedChildren(params)
	}
	for index := 0; index < int(callable.NamedChildCount()); index++ {
		child := callable.NamedChild(index)
		if child != nil && child.Type() == "formal_parameters" {
			return langutils.CountNamedChildren(child)
		}
	}
	return nil
}

func jsCallArgCount(node *sitter.Node) *int {
	if node == nil {
		return nil
	}
	args := node.ChildByFieldName("arguments")
	if args != nil {
		return langutils.CountNamedChildren(args)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "arguments" {
			return langutils.CountNamedChildren(child)
		}
	}
	return nil
}

func findJSCallableNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "function_declaration", "function_expression", "arrow_function", "method_definition":
		return node
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if callable := findJSCallableNode(child); callable != nil {
			return callable
		}
	}
	return nil
}
