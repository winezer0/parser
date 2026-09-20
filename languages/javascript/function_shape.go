package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitJSFunctionShapeSubGraph emits subgraph nodes and edges with a JavaScript function signature:
// - KindParam node + EdgeParamOf (formal parameter)
// JavaScript syntax has no declaration annotations, so no declaration type edges are emitted.
//
// Runs standalone with emitJSFunctionShape (metadata population)
func (h *JSHandler) emitJSFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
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
		paramID := jsParamNodeID(name, pos, filePath, startLine, basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), em)
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(pos)}
		for key, value := range declare.DeclaredTypeMetadata(basetypes.DeclaredTypeRef{
			Annotation: basetypes.TypeAnnotationAbsent,
			Evidence:   basetypes.TypeEvidence{Level: basetypes.TypeEvidenceUnavailable, Source: basetypes.TypeEvidenceSourceFallback, Language: basetypes.LanguageJavaScript},
			Reason:     basetypes.TypeDecisionMissingAnnotation,
		}) {
			meta[key] = value
		}
		node := em.Node(tsemitter.NodeSpec{
			ID: paramID, Kind: basetypes.KindParam, Name: name, FilePath: filePath,
			StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column),
			EndLine: int(param.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(param.EndPoint().Column),
			Language: "javascript", Meta: meta,
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: paramID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		pos++
	}
}

type jsFunctionShape struct {
	Meta     map[string]any
	ArgCount *basetypes.ArityRange
}

// emitJSFunctionShape extracts parameter and return type metadata of JS/TS functions/methods.
func (h *JSHandler) emitJSFunctionShape(node *sitter.Node, src []byte, target *jsFunctionShape) {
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
	target.ArgCount = arity.CountFieldParameterRange(callable, "parameters", src)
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

func jsCallableArgCount(node *sitter.Node, src []byte) *basetypes.ArityRange {
	callable := findJSCallableNode(node)
	if callable == nil {
		return nil
	}
	params := callable.ChildByFieldName("parameters")
	if params != nil {
		return arity.CountParameterRange(params, src)
	}
	for index := 0; index < int(callable.NamedChildCount()); index++ {
		child := callable.NamedChild(index)
		if child != nil && child.Type() == "formal_parameters" {
			return arity.CountParameterRange(child, src)
		}
	}
	return nil
}

func jsCallArgCount(node *sitter.Node) *basetypes.ArityRange {
	if node == nil {
		return nil
	}
	args := node.ChildByFieldName("arguments")
	if args != nil {
		return arity.CountArguments(args)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "arguments" {
			return arity.CountArguments(child)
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
