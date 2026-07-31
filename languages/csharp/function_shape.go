package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func stampCSharpFunctionShape(node *sitter.Node, src []byte, meta map[string]any) {
	if node == nil || meta == nil {
		return
	}
	meta[basetypes.MetaParams] = csharpParameterNames(node, src)
	if returnType := csharpReturnType(node, src); returnType != "" {
		meta[basetypes.MetaReturnType] = returnType
	}
}

func csharpParameterNames(node *sitter.Node, src []byte) []string {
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
		nameNode := param.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func csharpReturnType(node *sitter.Node, src []byte) string {
	typeNode := node.ChildByFieldName("returns")
	if typeNode == nil {
		return ""
	}
	return normalizeCSharpTypeName(typeNode.Content(src))
}

// emitCSFunctionShapeSubGraph emits subgraph nodes and edges with the C# method signature:
// - KindParam node + EdgeParamOf (parameter → method/constructor)
// - EdgeTypedAs(parameter → parameter type)
// - EdgeReturns(method/constructor → return type)
//
// Runs independently with stampCSharpFunctionShape (metadata filling) without interfering with each other
func (h *CSharpHandler) emitCSFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, em *tsemitter.NodeEmitter) {
	if declNode == nil {
		return
	}
	paramsNode := declNode.ChildByFieldName("parameters")
	if paramsNode == nil {
		// Parameterless methods that can still emit return type edges
		if ret := csharpReturnType(declNode, src); ret != "" {
			edge := &basetypes.Edge{
				From:       ownerID,
				To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: ret, IsResolved: false}, em.Context),
				Kind:       basetypes.EdgeReturns,
				SourceFile: filePath,
				Line:       declLine,
				Origin:     basetypes.OriginASTInferred,
			}
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		return
	}
	pos := 0
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil {
			continue
		}
		nameNode := param.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: filePath, StartLine: declLine, IsResolved: false}, em.Context)
		startLine := int(param.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			ID:        paramID,
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(param.EndPoint().Row) + 1,
			Language:  basetypes.LanguageCSharp,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
		}
		em.Result.AddNode(em.PrepareNode(node))
		edge := &basetypes.Edge{
			From:       paramID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
		// Extract parameter type declarations and emit the typed_as edge
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			typeName := normalizeCSharpTypeName(typeNode.Content(src))
			if typeName != "" {
				edgeTypedAs := &basetypes.Edge{
					From:       paramID,
					To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: typeName, IsResolved: false}, em.Context),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       startLine,
					Origin:     basetypes.OriginASTInferred,
				}
				em.Result.AddEdge(em.PrepareEdge(edgeTypedAs))
			}
		}
		pos++
	}
	// Emit return type edge
	if ret := csharpReturnType(declNode, src); ret != "" {
		edgeReturns := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: ret, IsResolved: false}, em.Context),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       declLine,
			Origin:     basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edgeReturns))
	}
}
