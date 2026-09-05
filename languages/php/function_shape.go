package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPHPFunctionShapeSubGraph emits the subgraph nodes and edges for a PHP function signature:
//   - KindParam nodes + EdgeParamOf + EdgeTypedAs (parameters)
//   - EdgeReturns (return value type)
//
// It runs independently from emitPHPFunctionShape (metadata population) without interfering with it.
func (h *PhpHandler) emitPHPFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	if declNode == nil {
		return
	}
	params := declNode.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for _, declaration := range parsePHPParameterDeclarations(params, src) {
		param := declaration.node
		startLine := declaration.startLine
		if startLine == 0 {
			startLine = declLine
		}
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindParam, Name: declaration.name, FilePath: filePath,
			StartLine: startLine, StartCol: declaration.startCol, EndLine: declaration.endLine, EndCol: declaration.endCol, Language: basetypes.LanguagePHP,
			Meta: map[string]any{basetypes.MetaPosition: declaration.ordinal},
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		// Extract parameter type declarations and emit typed_as edges.
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			typeName := strings.TrimSpace(typeNode.Content(src))
			if typeName != "" {
				result.AddEdge(em.Edge(tsemitter.EdgeSpec{
					From: node.ID, To: basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, IsResolved: false},
					Kind: basetypes.EdgeTypedAs, SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTInferred,
				}))
			}
		}
	}
	// Emit the return type edge.
	if ret := phpReturnType(declNode, src); ret != "" {
		line := declLine
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: ownerID, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: ret, IsResolved: false},
			Kind: basetypes.EdgeReturns, SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
		}))
	}
}

// emitPHPFunctionShape extracts parameter and return type metadata for PHP functions and methods.
func (h *PhpHandler) emitPHPFunctionShape(node *sitter.Node, src []byte, target *basetypes.Node) {
	if node == nil || target == nil {
		return
	}
	meta := target.Meta
	if meta == nil {
		meta = map[string]any{}
		target.Meta = meta
	}
	if params := phpParamNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	target.ArgCount = langutils.CountFieldParameterRange(node, "parameters", src)
	if ret := phpReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

func phpParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		return nil
	}
	declarations := parsePHPParameterDeclarations(paramsNode, src)
	params := make([]string, 0, len(declarations))
	for _, declaration := range declarations {
		params = append(params, declaration.name)
	}
	return params
}

type phpParameterDeclaration struct {
	node                *sitter.Node
	name                string
	ordinal             int
	startLine, startCol int
	endLine, endCol     int
}

// parsePHPParameterDeclarations returns the canonical supported parameter sequence.
func parsePHPParameterDeclarations(parameters *sitter.Node, src []byte) []phpParameterDeclaration {
	if parameters == nil {
		return nil
	}
	declarations := make([]phpParameterDeclaration, 0, parameters.NamedChildCount())
	for i := 0; i < int(parameters.NamedChildCount()); i++ {
		declaration, ok := parsePHPParameterDeclaration(parameters.NamedChild(i), len(declarations), src)
		if ok {
			declarations = append(declarations, declaration)
		}
	}
	return declarations
}

func parsePHPParameterDeclaration(node *sitter.Node, ordinal int, src []byte) (phpParameterDeclaration, bool) {
	if node == nil || !phpIsParameterNode(node) {
		return phpParameterDeclaration{}, false
	}
	nameNode := findPHPParamName(node)
	if nameNode == nil {
		return phpParameterDeclaration{}, false
	}
	name := strings.TrimPrefix(strings.TrimSpace(nameNode.Content(src)), "$")
	if name == "" {
		return phpParameterDeclaration{}, false
	}
	return phpParameterDeclaration{
		node: node, name: name, ordinal: ordinal,
		startLine: int(nameNode.StartPoint().Row) + 1, startCol: int(nameNode.StartPoint().Column),
		endLine: int(nameNode.EndPoint().Row) + 1, endCol: int(nameNode.EndPoint().Column),
	}, true
}

func findPHPParamName(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		if nameNode.Type() == "variable_name" {
			return nameNode
		}
		if nameNode.Type() == "by_ref" {
			return phpFindNamedChild(nameNode, "variable_name")
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "variable_name" {
			return child
		}
	}
	return nil
}

// phpIsParameterNode reports whether a node declares a supported PHP parameter.
func phpIsParameterNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "simple_parameter", "property_promotion_parameter", "variadic_parameter":
		return true
	default:
		return false
	}
}

func phpReturnType(node *sitter.Node, src []byte) string {
	returnNode := node.ChildByFieldName("return_type")
	if returnNode == nil {
		return ""
	}
	return strings.TrimSpace(returnNode.Content(src))
}
