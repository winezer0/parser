package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCFunctionShapeSubGraph 发射 C 函数签名的子图节点和边：
//   - KindParam 节点 + EdgeParamOf + EdgeTypedAs（形参）
//   - EdgeReturns（返回值类型）
//
// 与 stampCFunctionShape（元数据填充）独立运行，互不干扰
func (h *CHandler) emitCFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult) {
	if declNode == nil {
		return
	}
	// 参数列表位于 declarator → function_declarator → parameter_list
	declarator := declNode.ChildByFieldName("declarator")
	if declarator == nil {
		return
	}
	paramList := cFindParameterList(declarator)
	if paramList == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		p := paramList.NamedChild(i)
		if p == nil || p.Type() != "parameter_declaration" {
			continue
		}
		if cParameterIsVoid(p, src) {
			continue
		}
		name := cExtractParamName(p, src)
		if name == "" {
			continue
		}
		paramID := basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: filePath, StartLine: declLine, IsResolved: false}.ToNodeID()
		startLine := int(p.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			ID:        paramID,
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(p.EndPoint().Row) + 1,
			Language:  basetypes.LanguageC,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
			StartCol:  int(p.StartPoint().Column), EndCol: int(p.EndPoint().Column),
		}
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       paramID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(edge)
		// 提取参数类型声明并发射 typed_as 边
		if typeNode := p.ChildByFieldName("type"); typeNode != nil {
			typeName := strings.TrimSpace(typeNode.Content(src))
			if typeName != "" {
				typedAsEdge := &basetypes.Edge{
					From:       paramID,
					To:         basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: typeName, IsResolved: false}.ToNodeID(),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       startLine,
					Origin:     basetypes.OriginASTInferred,
				}
				result.AddEdge(typedAsEdge)
			}
		}
		pos++
	}
	// 发射返回类型边
	if ret := cReturnType(declNode, src); ret != "" {
		edge := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: ret, IsResolved: false}.ToNodeID(),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       declLine,
			Origin:     basetypes.OriginASTInferred,
		}
		result.AddEdge(edge)
	}
}

// stampCFunctionShape 提取 C 函数签名结构并写入 meta
func stampCFunctionShape(node *sitter.Node, src []byte, meta map[string]any) {
	if node == nil || meta == nil {
		return
	}
	if params := cParameterNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	if ret := cReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

// cParameterNames 提取函数声明的参数名列表
func cParameterNames(node *sitter.Node, src []byte) []string {
	declarator := node.ChildByFieldName("declarator")
	if declarator == nil {
		return nil
	}
	paramsNode := findCParameterList(declarator)
	if paramsNode == nil {
		return nil
	}
	var params []string
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil {
			continue
		}
		name := cExtractFuncParamName(param, src)
		params = append(params, name)
	}
	return params
}

// findCParameterList 递归查找 parameter_list 节点
func findCParameterList(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "parameter_list" {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if found := findCParameterList(node.NamedChild(i)); found != nil {
			return found
		}
	}
	return nil
}

// cExtractParamName 提取单个参数名称
func cExtractFuncParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	declarator := node.ChildByFieldName("declarator")
	if declarator != nil {
		if name := cDeclaratorName(declarator, src); name != "" {
			return name
		}
	}
	text := strings.TrimSpace(node.Content(src))
	if text == "" {
		return ""
	}
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return ""
	}
	name := parts[len(parts)-1]
	name = strings.TrimLeft(name, "*")
	return strings.TrimSpace(name)
}

func cDeclaratorName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "identifier" || node.Type() == "field_identifier" {
		return strings.TrimSpace(node.Content(src))
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if name := cDeclaratorName(node.NamedChild(i), src); name != "" {
			return name
		}
	}
	return ""
}

// cReturnType 提取函数声明的返回类型字符串
func cReturnType(node *sitter.Node, src []byte) string {
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	return strings.TrimSpace(typeNode.Content(src))
}

// cIsVoidParam 判断参数是否为 void
func cIsVoidParam(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		if typeNode.Type() == "primitive_type" {
			return strings.TrimSpace(typeNode.Content(src)) == "void"
		}
		return false
	}
	return node.NamedChildCount() == 1 && node.NamedChild(0) != nil &&
		node.NamedChild(0).Type() == "primitive_type" &&
		strings.TrimSpace(node.NamedChild(0).Content(src)) == "void"
}
