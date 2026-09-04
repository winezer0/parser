package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyFunctionShape emits structured edges for a Python function signature.
func (h *PyHandler) emitPyFunctionShape(ownerID string, funcNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	if funcNode == nil {
		return
	}
	if params := funcNode.ChildByFieldName("parameters"); params != nil {
		h.emitPyParamNodes(ownerID, params, src, em, declLine)
	}
	if rt := pyReturnTypeRaw(funcNode, src); rt != "" {
		h.emitPyReturnEdges(ownerID, rt, declLine, em)
	}
	h.emitPyGenericParamNodes(ownerID, funcNode, src, em, declLine)
}

// emitPyParamNodes emits Python parameter nodes.
func (h *PyHandler) emitPyParamNodes(ownerID string, paramList *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	if paramList == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		param := paramList.NamedChild(i)
		if param == nil {
			continue
		}
		name := extractPyParamName(param, src)
		if name == "" || name == "self" || name == "cls" || name == "_" {
			continue
		}
		meta := map[string]any{basetypes.MetaPosition: pos}
		// Variadic marker: *args / **kwargs.
		if name == "*args" || name == "**kwargs" {
			meta[basetypes.MetaVariadic] = true
		}
		// Type metadata: parameter type text.
		if typeText := extractPyParamTypeText(param, src); typeText != "" {
			meta[basetypes.MetaType] = canonicalizePyTypeRef(typeText)
		}
		node := &basetypes.Node{
			Kind: basetypes.KindParam, Name: name,
			FilePath: filePath, StartLine: line, EndLine: line,
			StartCol: int(param.StartPoint().Column),
			Language: basetypes.LanguagePython, Meta: meta,
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From: node.ID, To: ownerID, Kind: basetypes.EdgeParamOf,
			SourceFile: filePath, Line: line,
		}
		result.AddEdge(em.PrepareEdge(edge))
		h.emitPyParamTypeEdge(node.ID, param, src, em, line)
		pos++
	}
}

// extractPyParamTypeText extracts the parameter type annotation text.
func extractPyParamTypeText(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	switch param.Type() {
	case "typed_parameter", "typed_default_parameter":
		// Try NamedChild first to find the type child node.
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "type" {
				return child.Content(src)
			}
		}
		// Fallback: scan all child nodes.
		for i := 0; i < int(param.ChildCount()); i++ {
			child := param.Child(i)
			if child != nil && child.Type() == "type" {
				return child.Content(src)
			}
		}
	}
	return ""
}

// extractPyParamName extracts the parameter name.
func extractPyParamName(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	switch param.Type() {
	case "identifier":
		return param.Content(src)
	case "typed_parameter", "default_parameter", "typed_default_parameter":
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "identifier" {
				return child.Content(src)
			}
		}
	case "list_splat_pattern":
		return "*args"
	case "dictionary_splat_pattern":
		return "**kwargs"
	}
	return ""
}

// emitPyParamTypeEdge emits a parameter type edge.
// When a parameter has a type annotation, it emits a typed_as edge to that type.
// When a parameter has no type annotation, such as identifier/default_parameter/list_splat_pattern,
// it falls back to TypeNameAny so every parameter still has a type edge.
func (h *PyHandler) emitPyParamTypeEdge(paramID string, param *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	result := em.Result
	if param == nil {
		return
	}
	var typeNode *sitter.Node
	switch param.Type() {
	case "typed_parameter":
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "type" {
				typeNode = child
				break
			}
		}
	case "typed_default_parameter":
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "type" {
				typeNode = child
				break
			}
		}
	}
	var typeName string
	if typeNode != nil {
		typeName = normalizePyTypeName(typeNode.Content(src))
	}
	if typeName == "" {
		// No type annotation or not resolvable: fall back to TypeNameAny.
		typeName = basetypes.TypeNameAny
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindType, Name: typeName,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: paramID, To: toNode, Kind: basetypes.EdgeTypedAs, Line: line})
	edge.ResolutionState = basetypes.ResolutionUnresolved
	edge.Origin = basetypes.OriginASTInferred
	result.AddEdge(em.PrepareEdge(edge))
}

// pyReturnTypeRaw gets the raw return type text of a Python function.
func pyReturnTypeRaw(funcNode *sitter.Node, src []byte) string {
	if funcNode == nil {
		return ""
	}
	for i := 0; i < int(funcNode.NamedChildCount()); i++ {
		child := funcNode.NamedChild(i)
		if child != nil && child.Type() == "type" {
			return strings.TrimSpace(child.Content(src))
		}
	}
	return ""
}

// emitPyReturnEdges emits return edges and supports PEP-604 union splitting.
func (h *PyHandler) emitPyReturnEdges(ownerID, returnType string, line int, em *tsemitter.NodeEmitter) {
	result := em.Result
	types := pyResolveUnionType(returnType)
	if len(types) == 0 {
		// Fallback: handle it as a single type.
		rt := canonicalizePyTypeRef(returnType)
		if rt == "" {
			return
		}
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: rt,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeReturns, Line: line})
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		result.AddEdge(em.PrepareEdge(edge))
		return
	}
	for i, t := range types {
		rt := canonicalizePyTypeRef(t)
		if rt == "" {
			continue
		}
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: rt,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeReturns, Line: line, Meta: map[string]any{basetypes.MetaPosition: i}})
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitPyGenericParamNodes emits generic parameter nodes (PEP-695).
func (h *PyHandler) emitPyGenericParamNodes(ownerID string, funcNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
	if funcNode == nil {
		return
	}
	typeParams := funcNode.ChildByFieldName("type_parameters")
	if typeParams == nil {
		return
	}
	for i := 0; i < int(typeParams.NamedChildCount()); i++ {
		param := typeParams.NamedChild(i)
		if param == nil || param.Type() != "type_parameter" {
			continue
		}
		nameNode := param.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(src)
		if name == "" {
			continue
		}
		tn := basetypes.ToNode{NodeKind: basetypes.KindGenericParam, FilePath: filePath, TypeName: "", Name: name, IsResolved: true}
		tn.StartLine = line
		gpID := basetypes.ToNodeIDWithContext(tn, pc)
		node := &basetypes.Node{
			ID: gpID, Kind: basetypes.KindGenericParam, Name: name,
			FilePath: filePath, StartLine: line, EndLine: line,
			Language: basetypes.LanguagePython,
		}
		result.AddNode(node)
		edge := &basetypes.Edge{
			From: gpID, To: ownerID, Kind: basetypes.EdgeMemberOf,
			SourceFile: filePath, Line: line, Origin: basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		// typed_as edge: Python generic parameters have no explicit constraint syntax in PEP-695,
		// so they consistently fall back to TypeNameAny to ensure every generic parameter has a type edge.
		toNodeGP := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: basetypes.TypeNameAny,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		edgeGP := em.Edge(tsemitter.EdgeSpec{From: gpID, To: toNodeGP, Kind: basetypes.EdgeTypedAs, Line: line})
		edgeGP.ResolutionState = basetypes.ResolutionUnresolved
		edgeGP.Origin = basetypes.OriginASTInferred
		result.AddEdge(edgeGP)
	}
}
