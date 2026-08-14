package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCFunctionShapeSubGraph emits subgraph nodes and edges of a C function signature:
// - KindParam node + EdgeParamOf + EdgeTypedAs (formal parameter)
// - EdgeReturns (return value type)
//
// Runs independently with stampCFunctionShape (metadata filling) without interfering with each other
func (h *CHandler) emitCFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
	if declNode == nil {
		return
	}
	// The parameter list is located in declarator → function_declarator → parameter_list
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
		startLine := int(p.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(p.EndPoint().Row) + 1,
			Language:  basetypes.LanguageC,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
			StartCol:  int(p.StartPoint().Column), EndCol: int(p.EndPoint().Column),
		}
		if declaredType := cParameterTypeText(p, src); declaredType != "" {
			node.Meta[basetypes.MetaFieldType] = declaredType
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       node.ID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		// Extract parameter type declarations and emit the typed_as edge
		if typeNode := p.ChildByFieldName("type"); typeNode != nil {
			typeName := strings.TrimSpace(typeNode.Content(src))
			if typeName != "" {
				typedAsEdge := &basetypes.Edge{
					From:       node.ID,
					To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageC, IsResolved: false}, pc),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       startLine,
					Origin:     basetypes.OriginASTInferred,
				}
				result.AddEdge(em.PrepareEdge(typedAsEdge))
			}
		}
		pos++
	}
	// Emit return type edge
	if ret := cReturnType(declNode, src); ret != "" {
		edge := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: ret, Language: basetypes.LanguageC, IsResolved: false}, pc),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       declLine,
			Origin:     basetypes.OriginASTInferred,
		}
		result.AddEdge(em.PrepareEdge(edge))
	}
}

// cParameterTypeText preserves pointer, array, and function-pointer qualifiers for a parameter.
func cParameterTypeText(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	name := cExtractParamName(node, src)
	if name != "" {
		if index := strings.LastIndex(text, name); index >= 0 {
			text = strings.TrimSpace(text[:index] + text[index+len(name):])
		}
	}
	return strings.TrimSpace(text)
}

// stampCFunctionShape extracts the C function signature structure and writes it into meta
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

// cParameterNames extracts the parameter name list of the function declaration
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

// findCParameterList recursively searches parameter_list nodes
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

// cExtractParamName extracts a single parameter name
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

// cReturnType extracts the return type string of the function declaration
func cReturnType(node *sitter.Node, src []byte) string {
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	return strings.TrimSpace(typeNode.Content(src))
}

// cIsVoidParam determines whether the parameter is void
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
