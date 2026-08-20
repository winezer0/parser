package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitRustFunctionShapeSubGraph Emits sub-graph nodes and edges for Rust function signatures:
//   - KindParam nodes + EdgeParamOf + EdgeTypedAs (parameters)
//   - EdgeReturns (return type)
//
// Runs independently from stampRustFunctionShape (metadata filling), non-interfering.
func (h *RustHandler) emitRustFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
	if declNode == nil {
		return
	}
	params := declNode.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil {
			continue
		}
		name := rustParamName(param, src)
		if name == "" {
			continue
		}
		startLine := int(param.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   startLine,
			Language:  basetypes.LanguageRust,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
			StartCol:  int(param.StartPoint().Column), EndCol: int(param.StartPoint().Column) + len(name),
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
		// Extract parameter type and emit typed_as edge
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			typeName := normalizeRustTypeName(typeNode.Content(src))
			if typeName != "" {
				edgeTypedAs := &basetypes.Edge{
					From:       node.ID,
					To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageRust, IsResolved: false}, pc),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       startLine,
					Origin:     basetypes.OriginASTInferred,
				}
				result.AddEdge(em.PrepareEdge(edgeTypedAs))
			}
		}
		pos++
	}
	// Emit return type edge
	if ret := rustReturnType(declNode, src); ret != "" {
		edge := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: ret, Language: basetypes.LanguageRust, IsResolved: false}, pc),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       declLine,
			Origin:     basetypes.OriginASTInferred,
		}
		result.AddEdge(em.PrepareEdge(edge))
	}
}

func (h *RustHandler) stampRustFunctionShape(node *sitter.Node, src []byte, meta map[string]any) {
	if node == nil || meta == nil {
		return
	}
	if params := rustParamNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	if ret := rustReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

func rustParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		return nil
	}
	params := make([]string, 0, int(paramsNode.NamedChildCount()))
	for index := 0; index < int(paramsNode.NamedChildCount()); index++ {
		param := paramsNode.NamedChild(index)
		if param == nil {
			continue
		}
		name := rustParamName(param, src)
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func rustParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if nameNode := node.ChildByFieldName("pattern"); nameNode != nil {
		return strings.TrimSpace(nameNode.Content(src))
	}
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		return strings.TrimSpace(nameNode.Content(src))
	}
	text := strings.TrimSpace(node.Content(src))
	if text == "" {
		return ""
	}
	if idx := strings.Index(text, ":"); idx >= 0 {
		text = text[:idx]
	}
	text = strings.TrimSpace(strings.TrimPrefix(text, "mut "))
	text = strings.TrimSpace(strings.TrimPrefix(text, "&"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "mut "))
	return text
}

func rustReturnType(node *sitter.Node, src []byte) string {
	retNode := node.ChildByFieldName("return_type")
	if retNode == nil {
		return ""
	}
	return normalizeRustTypeName(retNode.Content(src))
}

func rustArgCount(node *sitter.Node) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	return langutils.CountFieldNamedChildren(node, "parameters")
}
