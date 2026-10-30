package javascript

import (
	"strings"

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
	pos := 0
	for _, param := range jsCallableParameters(callable) {
		if param == nil {
			continue
		}
		name := extractJSParamName(param, src)
		if name == "" {
			continue
		}
		name = jsParameterBindingName(name)
		startLine := int(param.StartPoint().Row) + 1
		paramID := jsParamNodeID(name, pos, filePath, startLine, basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), em)
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(pos)}
		if param.Type() == jsRestPattern {
			meta[basetypes.MetaVariadic] = true
			meta[basetypes.MetaParameterKind] = basetypes.ParameterVarPositional
		}
		for key, value := range declare.DeclaredTypeMetadata(basetypes.DeclaredTypeRef{
			Annotation: basetypes.TypeAnnotationAbsent,
			Evidence:   basetypes.TypeEvidence{Level: basetypes.TypeEvidenceUnavailable, Source: basetypes.TypeEvidenceSourceFallback, Language: basetypes.LanguageJavaScript},
			Reason:     basetypes.TypeDecisionMissingAnnotation,
		}) {
			meta[key] = value
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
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

// stampJSDeclarationMeta records callable export, visibility and static attributes.
func stampJSDeclarationMeta(node *sitter.Node, src []byte, shape *jsFunctionShape, member bool, name string) {
	if shape.Meta == nil {
		shape.Meta = make(map[string]any)
	}
	if member {
		shape.Meta[basetypes.MetaReceiverBinding] = basetypes.CallReceiverNone
		visibility := basetypes.VisibilityPublic
		if strings.HasPrefix(name, "#") {
			visibility = basetypes.VisibilityPrivate
		}
		shape.Meta[basetypes.MetaVisibility] = visibility
		header := node.Content(src)
		if index := strings.IndexAny(header, "({="); index >= 0 {
			header = header[:index]
		}
		for _, token := range strings.Fields(header) {
			if token == "static" {
				shape.Meta[basetypes.MetaIsStatic] = true
				break
			}
		}
	}
	if jsIsExported(node) {
		shape.Meta[basetypes.MetaIsExported] = true
		shape.Meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
	} else if !member {
		shape.Meta[basetypes.MetaIsExported] = false
	}
}

// jsIsExported reports whether a callable is directly wrapped by an export statement.
func jsIsExported(node *sitter.Node) bool {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "export_statement" {
			return true
		}
		if current.Type() == "program" {
			return false
		}
	}
	return false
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
	target.ArgCount = jsCallableArgCount(callable, src)
}

func jsParamNames(node *sitter.Node, src []byte) []string {
	var params []string
	for _, child := range jsCallableParameters(node) {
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

// jsParameterBindingName separates the rest marker from the lexical identifier.
func jsParameterBindingName(name string) string {
	return strings.TrimPrefix(name, jsRestPrefix)
}

func extractJSParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier":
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

func jsCallableArgCount(node *sitter.Node, src []byte) *basetypes.ArityRange {
	callable := findJSCallableNode(node)
	if callable == nil {
		return nil
	}
	params := callable.ChildByFieldName("parameters")
	if params != nil {
		return arity.CountParameterRange(params, src)
	}
	if callable.ChildByFieldName("parameter") != nil {
		return basetypes.ArityPtr(basetypes.ExactArity(1))
	}
	return nil
}

// jsCallableParameters returns both parenthesized and single-arrow parameters.
func jsCallableParameters(callable *sitter.Node) []*sitter.Node {
	if callable == nil {
		return nil
	}
	if params := callable.ChildByFieldName("parameters"); params != nil {
		result := make([]*sitter.Node, 0, params.NamedChildCount())
		for i := 0; i < int(params.NamedChildCount()); i++ {
			result = append(result, params.NamedChild(i))
		}
		return result
	}
	if param := callable.ChildByFieldName("parameter"); param != nil {
		return []*sitter.Node{param}
	}
	return nil
}

func jsCallArgCount(node *sitter.Node) *basetypes.ArityRange {
	args := node.ChildByFieldName("arguments")
	if args != nil {
		return arity.CountArguments(args)
	}
	if node.Type() == "new_expression" {
		return basetypes.ArityPtr(basetypes.ExactArity(0))
	}
	return nil
}

func findJSCallableNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "function_declaration", "generator_function_declaration", "function_expression", "generator_function", "arrow_function", "method_definition":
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
