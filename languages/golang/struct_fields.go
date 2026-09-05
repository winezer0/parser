package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoStructFields traverses the field_declaration list of struct_type nodes
// and emits a KindField node for each declared field.
func (h *GoHandler) emitGoStructFields(structNode *sitter.Node, src []byte, ownerID, ownerName, fileID string, em *tsemitter.NodeEmitter) {
	fieldList := goStructDeclarationFieldList(structNode)
	if fieldList == nil {
		return
	}
	ctx := goStructFieldEmitCtx{
		src:       src,
		ownerID:   ownerID,
		ownerName: ownerName,
		fileID:    fileID,
		em:        em,
	}
	for i := 0; i < int(fieldList.NamedChildCount()); i++ {
		h.emitGoStructFieldDecl(fieldList.NamedChild(i), ctx)
	}
}

// goStructFieldEmitCtx aggregate structure field emission context
type goStructFieldEmitCtx struct {
	src       []byte
	ownerID   string
	ownerName string
	fileID    string
	em        *tsemitter.NodeEmitter
}

// goStructFieldDecl saves the parsing result of a single field_declaration
type goStructFieldDecl struct {
	decl      *sitter.Node
	nameNodes []*sitter.Node
	typeNode  *sitter.Node
	fieldType string
	pointer   bool
}

// goStructDeclarationFieldList finds field_declaration_list under struct_type
func goStructDeclarationFieldList(structNode *sitter.Node) *sitter.Node {
	if structNode == nil {
		return nil
	}
	for i := 0; i < int(structNode.ChildCount()); i++ {
		c := structNode.Child(i)
		if c != nil && c.Type() == "field_declaration_list" {
			return c
		}
	}
	return nil
}

// emitGoStructFieldDecl handles a single Go struct field declaration
func (h *GoHandler) emitGoStructFieldDecl(decl *sitter.Node, ctx goStructFieldEmitCtx) {
	field := parseGoStructFieldDecl(decl, ctx.src)
	if field.decl == nil {
		return
	}
	if len(field.nameNodes) > 0 {
		h.emitNamedGoStructFields(field, ctx)
		return
	}
	h.emitEmbeddedGoStructField(field, ctx)
}

// parseGoStructFieldDecl parses Go struct field declaration
func parseGoStructFieldDecl(decl *sitter.Node, src []byte) goStructFieldDecl {
	if decl == nil || decl.Type() != "field_declaration" {
		return goStructFieldDecl{}
	}
	field := goStructFieldDecl{decl: decl}
	for j := 0; j < int(decl.NamedChildCount()); j++ {
		collectGoStructFieldChild(decl.NamedChild(j), &field)
	}
	if field.typeNode != nil {
		field.fieldType = strings.TrimSpace(field.typeNode.Content(src))
		field.pointer = parseGoFieldFlags(field.typeNode)
		field.pointer = field.pointer || strings.HasPrefix(strings.TrimSpace(decl.Content(src)), "*")
	}
	return field
}

// collectGoStructFieldChild collects the name and type nodes in the field declaration
func collectGoStructFieldChild(c *sitter.Node, field *goStructFieldDecl) {
	if c == nil {
		return
	}
	switch c.Type() {
	case "field_identifier":
		field.nameNodes = append(field.nameNodes, c)
	case "type_identifier", "qualified_type", "pointer_type",
		"generic_type", "slice_type", "array_type", "map_type",
		"channel_type", "function_type", "interface_type", "struct_type":
		if field.typeNode == nil {
			field.typeNode = c
		}
	}
}

// emitNamedGoStructFields emits named field nodes.
func (h *GoHandler) emitNamedGoStructFields(field goStructFieldDecl, ctx goStructFieldEmitCtx) {
	for _, nm := range field.nameNodes {
		fieldName := nm.Content(ctx.src)
		fieldID := h.emitGoFieldNode(field.decl, nm, fieldName, field.fieldType, ctx.ownerID, ctx.ownerName, ctx.fileID, ctx.src, ctx.em)
		h.emitGoFieldTypeEdge(fieldID, field.typeNode, ctx)
	}
}

// emitEmbeddedGoStructField emits embedded fields and combination relationships
func (h *GoHandler) emitEmbeddedGoStructField(field goStructFieldDecl, ctx goStructFieldEmitCtx) {
	if field.typeNode == nil {
		return
	}
	fieldName := embeddedFieldName(field.typeNode, ctx.src)
	if fieldName == "" {
		return
	}
	h.emitGoFieldNode(field.decl, field.typeNode, fieldName, field.fieldType, ctx.ownerID, ctx.ownerName, ctx.fileID, ctx.src, ctx.em)
	h.emitGoEmbeddedComposeEdge(field, ctx)
}

// emitGoEmbeddedComposeEdge emits the composes edge of the embedded field
func (h *GoHandler) emitGoEmbeddedComposeEdge(field goStructFieldDecl, ctx goStructFieldEmitCtx) {
	target := canonicalizeGoTypeRef(field.fieldType)
	if target == "" {
		return
	}
	alias, qualifiedTarget := splitGoQualifiedType(field.fieldType)
	if qualifiedTarget != "" {
		target = qualifiedTarget
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, PkgName: alias, Language: basetypes.LanguageGo, IsResolved: false}
	if alias == "" {
		if existingID := ctx.em.FindNodeID(basetypes.KindType, target); existingID != "" {
			toNode = basetypes.ToNode{ID: existingID, IsResolved: true}
		}
	}
	var resolutionState basetypes.ResolutionState
	if !toNode.IsResolved {
		resolutionState = basetypes.ResolutionUnresolved
	}
	edge := ctx.em.Edge(tsemitter.EdgeSpec{
		From: ctx.ownerID, To: toNode, Kind: basetypes.EdgeComposes, Line: int(field.typeNode.StartPoint().Row) + 1,
		Meta: map[string]any{
			basetypes.MetaCompositionKind: basetypes.CompositionKindEmbedded,
			basetypes.MetaPromotesMethods: true,
			basetypes.MetaEmbeddedPointer: field.pointer,
		}, Origin: basetypes.OriginASTInferred, Classification: basetypes.TargetClassification{

			// parseGoFieldFlags reports whether a field type is a pointer or contains a pointer.
			State: resolutionState},
	})
	ctx.em.Result.AddEdge(edge)
}

func parseGoFieldFlags(typeNode *sitter.Node) bool {
	return typeNode != nil && typeNode.Type() == "pointer_type"
}

// emitGoFieldNode emits a single field node
func (h *GoHandler) emitGoFieldNode(decl, anchor *sitter.Node, fieldName, fieldType, ownerID, ownerName, fileID string, src []byte, em *tsemitter.NodeEmitter) string {
	startLine := int(anchor.StartPoint().Row) + 1
	endLine := int(decl.EndPoint().Row) + 1
	meta := map[string]any{
		basetypes.MetaReceiver:   ownerName,
		basetypes.MetaVisibility: VisibilityByCase(fieldName),
	}
	if fieldType != "" {
		meta[basetypes.MetaFieldType] = fieldType
	}
	if doc := ExtractDocAbove(src, int(anchor.StartPoint().Row), DocLangSlashSlash); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	node := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindField, Name: fieldName,
		TypeName: ownerName, PkgName: em.PkgName,
		FilePath: em.FilePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageGo, Meta: meta,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: fileID, To: basetypes.ToNodeFromID(node.ID), Kind: basetypes.EdgeDefines,
		SourceFile: em.FilePath, Line: startLine,
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: node.ID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeMemberOf,
		SourceFile: em.FilePath, Line: startLine,
	}))
	return node.ID
}

// emitGoFieldTypeEdge emits typed_as for named struct field types.
func (h *GoHandler) emitGoFieldTypeEdge(fieldID string, typeNode *sitter.Node, ctx goStructFieldEmitCtx) {
	if fieldID == "" || !isGoDirectNamedType(typeNode) {
		return
	}
	typeName := typeNode.Content(ctx.src)
	alias, target := splitGoQualifiedType(typeName)
	if target != "" {
		h.emitTypeRefEdge(fieldID, target, alias, ctx.em.FilePath, int(typeNode.StartPoint().Row)+1, basetypes.EdgeTypedAs, ctx.em)
		return
	}
	h.emitGoTypedAsEdge(fieldID, typeName, ctx.em.FilePath, int(typeNode.StartPoint().Row)+1, ctx.em)
}

// embeddedFieldName returns the trailing identifier of the embedded field type
func embeddedFieldName(typeNode *sitter.Node, src []byte) string {
	if typeNode == nil {
		return ""
	}
	switch typeNode.Type() {
	case "type_identifier":
		return typeNode.Content(src)
	case "pointer_type":
		for i := 0; i < int(typeNode.NamedChildCount()); i++ {
			if n := embeddedFieldName(typeNode.NamedChild(i), src); n != "" {
				return n
			}
		}
	case "qualified_type":
		for i := int(typeNode.NamedChildCount()) - 1; i >= 0; i-- {
			c := typeNode.NamedChild(i)
			if c != nil && c.Type() == "type_identifier" {
				return c.Content(src)
			}
		}
	case "generic_type":
		for i := 0; i < int(typeNode.NamedChildCount()); i++ {
			if n := embeddedFieldName(typeNode.NamedChild(i), src); n != "" {
				return n
			}
		}
	}
	return ""
}
