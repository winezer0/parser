package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoFunctionShape emit function signature structured edge
func (h *GoHandler) emitGoFunctionShape(ownerID string, declNode *sitter.Node, paramsCap, resultCap *prequery.CapturedNode, src []byte, em *tsemitter.NodeEmitter, line int, imports map[string]string) {
	if paramsCap != nil && paramsCap.Node != nil {
		h.emitGoParamNodes(ownerID, paramsCap.Node, src, em, line)
	}
	h.emitGoReturnEdges(ownerID, resultCap, src, em, line, imports)
	h.emitGoGenericParamNodes(ownerID, declNode, src, em, line)
}

// emitGoParamNodes emit parameter nodes
func (h *GoHandler) emitGoParamNodes(ownerID string, paramList *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if paramList == nil {
		return
	}
	ctx := &goParamEmitCtx{ownerID: ownerID, src: src, em: em, ownerLine: line}
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		decl := paramList.NamedChild(i)
		if decl == nil {
			continue
		}
		if t := decl.Type(); t != "parameter_declaration" && t != "variadic_parameter_declaration" {
			continue
		}
		h.emitSingleParam(ctx, decl)
	}
}

type goParamEmitCtx struct {
	ownerID   string
	src       []byte
	em        *tsemitter.NodeEmitter
	ownerLine int
	nextPos   int
}

// emitSingleParam emits a single parameter node
func (h *GoHandler) emitSingleParam(ctx *goParamEmitCtx, decl *sitter.Node) {
	typeNode := decl.ChildByFieldName("type")
	for j := 0; j < int(decl.NamedChildCount()); j++ {
		c := decl.NamedChild(j)
		if c == nil || c == typeNode {
			continue
		}
		if c.Type() != "identifier" {
			continue
		}
		name := c.Content(ctx.src)
		if name == "" || name == "_" {
			continue
		}
		line := int(c.StartPoint().Row) + 1
		col := int(c.StartPoint().Column)
		node := &basetypes.Node{
			Kind:     basetypes.KindParam,
			Name:     name,
			FilePath: ctx.em.FilePath, StartLine: line, StartCol: col, EndLine: line, EndCol: int(c.EndPoint().Column),
			Language: basetypes.LanguageGo, Meta: map[string]any{basetypes.MetaPosition: ctx.nextPos},
		}
		ctx.em.PrepareNode(node)
		ctx.em.Result.AddNode(ctx.em.PrepareNode(node))
		edge := &basetypes.Edge{
			From: node.ID, To: ctx.ownerID, Kind: basetypes.EdgeParamOf,
			SourceFile: ctx.em.FilePath, Line: ctx.ownerLine,
		}
		ctx.em.Result.AddEdge(ctx.em.PrepareEdge(edge))
		h.emitParamTypeEdge(node.ID, typeNode, ctx.src, ctx.em, line)
		ctx.nextPos++
	}
}

// emitParamTypeEdge Error type_identifier/qualified_type param --typed_as--> type
// lice/pointer/map/array param --typed_as--> container_concept
//
// container --composes--> element(s)?
func (h *GoHandler) emitParamTypeEdge(paramID string, typeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if typeNode == nil {
		return
	}
	switch typeNode.Type() {
	case "type_identifier", "qualified_type":
		h.emitParamSimpleType(paramID, typeNode, src, em, line)
	case "pointer_type":
		h.emitTypedAsConceptPtr(paramID, "pointer", typeNode, src, em, line)
	case "slice_type":
		h.emitTypedAsConcept(paramID, "slice", typeNode, src, em, line)
	case "array_type":
		h.emitTypedAsConcept(paramID, "array", typeNode, src, em, line)
	case "map_type":
		h.emitTypedAsConceptMulti(paramID, "map", typeNode, src, em, line)
	default:
		// Unknown types such as generic_type fall back to text specification processing
		h.emitParamSimpleType(paramID, typeNode, src, em, line)
	}
}

// emitParamSimpleType emit simple parameter type edge (text extraction)
func (h *GoHandler) emitParamSimpleType(paramID string, typeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	typeName := canonicalizeGoTypeRef(typeNode.Content(src))
	if typeName == "" {
		return
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageGo, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: paramID, To: toNode, Kind: basetypes.EdgeTypedAs, Line: line})
	edge.ResolutionState = basetypes.ResolutionUnresolved
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// EmitTypedAsConcept
func (h *GoHandler) emitTypedAsConcept(paramID, concept string, typeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	child := typeNode.ChildByFieldName("element")
	if child == nil {
		return
	}
	containerNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: concept, Language: basetypes.LanguageGo, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: paramID, To: containerNode, Kind: basetypes.EdgeTypedAs, Line: line})
	edge.ResolutionState = basetypes.ResolutionUnresolved
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitGoCompositeType(containerNode, child, src, em, line)
}

// emitTypedAsConceptPtr Luanfeng
func (h *GoHandler) emitTypedAsConceptPtr(paramID, concept string, typeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if typeNode.NamedChildCount() == 0 {
		return
	}
	containerNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: concept, Language: basetypes.LanguageGo, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: paramID, To: containerNode, Kind: basetypes.EdgeTypedAs, Line: line})
	edge.ResolutionState = basetypes.ResolutionUnresolved
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitGoCompositeType(containerNode, typeNode.NamedChild(0), src, em, line)
}

// emitTypedAsConceptMulti emits a composite type edge with multiple sub-elements
// param --typed_as--> [concept]; [concept] --composes--> [child1], [concept] --composes--> [child2]
func (h *GoHandler) emitTypedAsConceptMulti(paramID, concept string, typeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	containerNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: concept, Language: basetypes.LanguageGo, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: paramID, To: containerNode, Kind: basetypes.EdgeTypedAs, Line: line})
	edge.ResolutionState = basetypes.ResolutionUnresolved
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
	if key := typeNode.ChildByFieldName("key"); key != nil {
		h.emitGoCompositeType(containerNode, key, src, em, line)
	}
	if val := typeNode.ChildByFieldName("value"); val != nil {
		h.emitGoCompositeType(containerNode, val, src, em, line)
	}
}

// emitGoCompositeType recursively emits element relationships of composite types (composes edges)
// parentNode is the container ToNode of the upper layer, and typeNode is the subtype AST node.
func (h *GoHandler) emitGoCompositeType(parentNode basetypes.ToNode, typeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if typeNode == nil {
		return
	}
	switch typeNode.Type() {
	case "type_identifier", "qualified_type":
		typeName := canonicalizeGoTypeRef(typeNode.Content(src))
		if typeName == "" {
			return
		}
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageGo, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(parentNode, em.Context), To: childNode, Kind: basetypes.EdgeComposes, Line: line})
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))

	case "pointer_type":
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "pointer", Language: basetypes.LanguageGo, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(parentNode, em.Context), To: childNode, Kind: basetypes.EdgeComposes, Line: line})
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
		if typeNode.NamedChildCount() > 0 {
			h.emitGoCompositeType(childNode, typeNode.NamedChild(0), src, em, line)
		}

	case "slice_type":
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "slice", Language: basetypes.LanguageGo, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(parentNode, em.Context), To: childNode, Kind: basetypes.EdgeComposes, Line: line})
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
		if elem := typeNode.ChildByFieldName("element"); elem != nil {
			h.emitGoCompositeType(childNode, elem, src, em, line)
		}

	case "array_type":
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "array", Language: basetypes.LanguageGo, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(parentNode, em.Context), To: childNode, Kind: basetypes.EdgeComposes, Line: line})
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
		if elem := typeNode.ChildByFieldName("element"); elem != nil {
			h.emitGoCompositeType(childNode, elem, src, em, line)
		}

	case "map_type":
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "map", Language: basetypes.LanguageGo, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(parentNode, em.Context), To: childNode, Kind: basetypes.EdgeComposes, Line: line})
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
		if key := typeNode.ChildByFieldName("key"); key != nil {
			h.emitGoCompositeType(childNode, key, src, em, line)
		}
		if val := typeNode.ChildByFieldName("value"); val != nil {
			h.emitGoCompositeType(childNode, val, src, em, line)
		}

	default:
		typeName := canonicalizeGoTypeRef(typeNode.Content(src))
		if typeName == "" {
			return
		}
		childNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageGo, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(parentNode, em.Context), To: childNode, Kind: basetypes.EdgeComposes, Line: line})
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitGoReturnEdges emits return value edges (supports multiple return values)
func (h *GoHandler) emitGoReturnEdges(ownerID string, resultCap *prequery.CapturedNode, src []byte, em *tsemitter.NodeEmitter, line int, imports map[string]string) {
	if resultCap == nil || resultCap.Text == "" {
		return
	}
	types := splitGoReturnTypes(resultCap.Text)
	for i, t := range types {
		toNode, classification := goReturnTypeToNode(t, imports)
		if toNode.Name == "" {
			continue
		}
		meta := map[string]any(nil)
		if len(types) > 1 {
			meta = map[string]any{basetypes.MetaReturnPosition: i}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeReturns, Line: line, Meta: meta})
		classification.ApplyToEdge(edge)
		edge.Origin = basetypes.OriginASTInferred
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func goReturnTypeToNode(raw string, imports map[string]string) (basetypes.ToNode, basetypes.TargetClassification) {
	typeName := canonicalizeGoTypeRef(raw)
	if typeName == "" {
		return basetypes.ToNode{}, basetypes.UnresolvedTargetClassification()
	}
	toNode := basetypes.ToNode{
		NodeKind:   basetypes.KindType,
		Name:       typeName,
		Language:   basetypes.LanguageGo,
		IsResolved: false,
	}
	alias, name := splitGoQualifiedType(raw)
	if alias == "" || name == "" {
		return toNode, basetypes.UnresolvedTargetClassification()
	}
	importPath := imports[alias]
	if !stdlib.IsStdLib(basetypes.LanguageGo, importPath) {
		return toNode, basetypes.UnresolvedTargetClassification()
	}
	toNode.Name = name
	toNode.PkgName = importPath
	return toNode, basetypes.TargetClassification{ModuleClass: basetypes.ModuleStandardLibrary, State: basetypes.ResolutionExternal, Relation: basetypes.RelationExternalModule, Evidence: basetypes.EvidenceExplicitImport}
}

func splitGoQualifiedType(raw string) (string, string) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "*")
	s = strings.TrimPrefix(s, "[]")
	if idx := strings.IndexByte(s, '['); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}

// splitGoReturnTypes splits multiple return value type strings
func splitGoReturnTypes(text string) []string {
	s := strings.TrimSpace(text)
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = s[1 : len(s)-1]
	}
	return strings.Split(s, ",")
}
