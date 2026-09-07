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
		h.emitGoParamNodes(ownerID, paramsCap.Node, src, em, line, imports)
	}
	h.emitGoReturnEdges(ownerID, resultCap, src, em, line, imports)
	h.emitGoGenericParamNodes(ownerID, declNode, src, em, line)
}

// emitGoParamNodes emit parameter nodes
func (h *GoHandler) emitGoParamNodes(ownerID string, paramList *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int, imports map[string]string) {
	if paramList == nil {
		return
	}
	ctx := &goParamEmitCtx{ownerID: ownerID, src: src, em: em, ownerLine: line, imports: imports}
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
	imports   map[string]string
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
		meta := map[string]any{basetypes.MetaPosition: ctx.nextPos}
		if typeNode != nil {
			if declaredType := strings.TrimSpace(typeNode.Content(ctx.src)); declaredType != "" {
				meta[basetypes.MetaDeclaredType] = declaredType
			}
		}
		node := ctx.em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindParam, Name: name,
			FilePath: ctx.em.FilePath, StartLine: line, StartCol: col,
			EndLine: line, EndCol: int(c.EndPoint().Column),
			Language: basetypes.LanguageGo, Meta: meta,
		})
		ctx.em.Result.AddNode(node)
		ctx.em.Result.AddEdge(ctx.em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNodeFromID(ctx.ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: ctx.em.FilePath, Line: ctx.ownerLine,
		}))
		h.emitParamTypeEdge(node.ID, typeNode, ctx.src, ctx.em, line, ctx.imports)
		ctx.nextPos++
	}
}

// emitParamTypeEdge binds a parameter to its named type and keeps pointer syntax as metadata.
func (h *GoHandler) emitParamTypeEdge(paramID string, typeNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int, imports map[string]string) {
	targetNode, pointerDepth := goNamedParamType(typeNode)
	if targetNode == nil {
		return
	}
	rawType := strings.TrimSpace(typeNode.Content(src))
	typeName := canonicalizeGoTypeRef(targetNode.Content(src))
	if typeName == "" {
		return
	}
	alias, qualifiedName := splitGoQualifiedType(targetNode.Content(src))
	if qualifiedName != "" {
		typeName = qualifiedName
	}
	pkgName := alias
	if importPath := strings.TrimSpace(imports[alias]); importPath != "" {
		pkgName = importPath
	}
	toNode := h.resolveTypeToNode(typeName, pkgName, paramTypeLookupFile(alias, em.FilePath), em)
	meta := map[string]any{basetypes.MetaDeclaredType: rawType}
	if pointerDepth > 0 {
		meta[basetypes.MetaTypeModifier] = "pointer"
		meta[basetypes.MetaPointerDepth] = pointerDepth
	}
	edge := em.Edge(tsemitter.EdgeSpec{
		From: paramID, To: toNode, Kind: basetypes.EdgeTypedAs, Line: line, Meta: meta,
		Origin: basetypes.OriginASTInferred, Classification: goTypeEdgeClassification(pkgName, toNode),
	})
	em.Result.AddEdge(edge)
}

// goNamedParamType unwraps pointer syntax and returns a named parameter type.
func goNamedParamType(typeNode *sitter.Node) (*sitter.Node, int) {
	pointerDepth := 0
	for typeNode != nil && typeNode.Type() == "pointer_type" {
		if typeNode.NamedChildCount() == 0 {
			return nil, pointerDepth
		}
		pointerDepth++
		typeNode = typeNode.NamedChild(0)
	}
	if typeNode == nil {
		return nil, pointerDepth
	}
	switch typeNode.Type() {
	case "type_identifier", "qualified_type", "generic_type":
		return typeNode, pointerDepth
	default:
		return nil, pointerDepth
	}
}

func paramTypeLookupFile(alias, filePath string) string {
	if alias != "" {
		return ""
	}
	return filePath
}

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
		edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeReturns, Line: line, Meta: meta, Classification: classification, Origin: basetypes.OriginASTInferred})

		em.Result.AddEdge(edge)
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
