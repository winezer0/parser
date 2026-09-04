package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoStructFields traverses the field_declaration list of struct_type nodes
// And emit a KindField node for each declared field, while collecting field-level Shape information
// Return value: the externally visible field structure of the type, nil means it cannot be extracted
func (h *GoHandler) emitGoStructFields(structNode *sitter.Node, src []byte, ownerID, ownerName, fileID string, em *tsemitter.NodeEmitter) *basetypes.Shape {
	fieldList := goStructDeclarationFieldList(structNode)
	if fieldList == nil {
		return nil
	}
	ctx := goStructFieldEmitCtx{
		src:       src,
		ownerID:   ownerID,
		ownerName: ownerName,
		fileID:    fileID,
		em:        em,
	}
	shape := &basetypes.Shape{Kind: basetypes.SubKindStruct}
	for i := 0; i < int(fieldList.NamedChildCount()); i++ {
		h.emitGoStructFieldDecl(fieldList.NamedChild(i), ctx, shape)
	}
	if len(shape.Fields) == 0 {
		return nil
	}
	return shape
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
	jsonTag   string
	required  bool
	pointer   bool
	repeated  bool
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
func (h *GoHandler) emitGoStructFieldDecl(decl *sitter.Node, ctx goStructFieldEmitCtx, shape *basetypes.Shape) {
	field := parseGoStructFieldDecl(decl, ctx.src)
	if field.decl == nil {
		return
	}
	if len(field.nameNodes) > 0 {
		h.emitNamedGoStructFields(field, ctx, shape)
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
	var tagNode *sitter.Node
	for j := 0; j < int(decl.NamedChildCount()); j++ {
		collectGoStructFieldChild(decl.NamedChild(j), src, &field, &tagNode)
	}
	if field.typeNode != nil {
		field.fieldType = strings.TrimSpace(field.typeNode.Content(src))
		field.pointer, field.repeated = parseGoFieldFlags(field.typeNode)
		field.pointer = field.pointer || strings.HasPrefix(strings.TrimSpace(decl.Content(src)), "*")
	}
	if tagNode != nil {
		field.jsonTag, field.required = parseGoJSONTag(strings.Trim(tagNode.Content(src), "\"`"))
	}
	return field
}

// collectGoStructFieldChild collects the name, type, and tag nodes in the field declaration
func collectGoStructFieldChild(c *sitter.Node, src []byte, field *goStructFieldDecl, tagNode **sitter.Node) {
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
	case "interpreted_string_literal", "raw_string_literal":
		if *tagNode == nil && strings.Contains(c.Content(src), ":") {
			*tagNode = c
		}
	}
}

// emitNamedGoStructFields emits named field nodes and collects Shape
func (h *GoHandler) emitNamedGoStructFields(field goStructFieldDecl, ctx goStructFieldEmitCtx, shape *basetypes.Shape) {
	// Export fields are added to the Shape only (lowercase fields do not appear in the serialized output)
	for _, nm := range field.nameNodes {
		fieldName := nm.Content(ctx.src)
		fieldID := h.emitGoFieldNode(field.decl, nm, fieldName, field.fieldType, ctx.ownerID, ctx.ownerName, ctx.fileID, ctx.src, ctx.em)
		h.emitGoFieldTypeEdge(fieldID, field.typeNode, ctx)
		if isExportedGoName(fieldName) {
			appendGoStructShapeField(shape, field, fieldName, nm, ctx.src)
		}
	}
}

// appendGoStructShapeField appends structure Shape field information
func appendGoStructShapeField(shape *basetypes.Shape, field goStructFieldDecl, fieldName string, nameNode *sitter.Node, src []byte) {
	wireName := field.jsonTag
	if wireName == "" {
		wireName = fieldName
	}
	comment := ExtractDocAbove(src, int(nameNode.StartPoint().Row), DocLangSlashSlash)
	shape.Fields = append(shape.Fields, basetypes.ShapeField{
		Name:     fieldName,
		Type:     stripPointerPrefix(field.fieldType),
		JSONTag:  field.jsonTag,
		Required: field.required,
		Repeated: field.repeated,
		Comment:  truncateFieldComment(comment),
	})
	_ = wireName // Preserve the semantic value for potential future MetaWireName usage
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
	edge := ctx.em.Edge(tsemitter.EdgeSpec{
		From: ctx.ownerID, To: toNode, Kind: basetypes.EdgeComposes, Line: int(field.typeNode.StartPoint().Row) + 1,
		Meta: map[string]any{
			basetypes.MetaCompositionKind: basetypes.CompositionKindEmbedded,
			basetypes.MetaPromotesMethods: true,
			basetypes.MetaEmbeddedPointer: field.pointer,
		},
	})
	if !toNode.IsResolved {
		edge.ResolutionState = basetypes.ResolutionUnresolved
	}
	edge.Origin = basetypes.OriginASTInferred
	ctx.em.Result.AddEdge(ctx.em.PrepareEdge(edge))
}

// parseGoFieldFlags parses pointer/slice flags of field types
func parseGoFieldFlags(typeNode *sitter.Node) (isPointer, isRepeated bool) {
	cur := typeNode
	if cur.Type() == "pointer_type" {
		isPointer = true
		// Continue to look at the bottom layer
		for i := 0; i < int(cur.NamedChildCount()); i++ {
			c := cur.NamedChild(i)
			if c != nil && c.Type() != "type_identifier" {
				_, subRepeated := parseGoFieldFlags(c)
				isRepeated = isRepeated || subRepeated
			}
		}
		return
	}
	if cur.Type() == "slice_type" || cur.Type() == "array_type" {
		isRepeated = true
	}
	return
}

// parseGoJSONTag parses tags in json:"name,omitempty" format and returns the json name and whether it is required
func parseGoJSONTag(rawTag string) (name string, required bool) {
	idx := strings.Index(rawTag, "json:\"")
	if idx < 0 {
		return "", false
	}
	start := idx + 6 // len("json:\"")
	end := strings.IndexByte(rawTag[start:], '"')
	if end < 0 {
		return "", false
	}
	parts := strings.Split(rawTag[start:start+end], ",")
	if len(parts) > 0 && parts[0] != "" {
		name = parts[0]
	}
	// Go requires fields to exist by default unless there is omitempty and it is not a pointer
	hasOmitempty := false
	for _, p := range parts[1:] {
		if strings.TrimSpace(p) == "omitempty" {
			hasOmitempty = true
		}
	}
	required = !hasOmitempty
	return
}

// isExportedGoName determines whether the Go identifier is exported (the first letter is capitalized)
func isExportedGoName(name string) bool {
	if len(name) == 0 {
		return false
	}
	return name[0] >= 'A' && name[0] <= 'Z'
}

// stripPointerPrefix removes the leading * from type expressions for Shape.Type
func stripPointerPrefix(typ string) string {
	return strings.TrimLeft(typ, "*")
}

// truncateFieldComment truncates field comments to a reasonable length
func truncateFieldComment(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return s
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
	node := &basetypes.Node{
		Kind:     basetypes.KindField,
		Name:     fieldName,
		TypeName: ownerName, PkgName: em.PkgName,
		FilePath: em.FilePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageGo, Meta: meta,
	}
	em.PrepareNode(node)
	node.UpdateQualName(fieldName, basetypes.KindField)
	em.Result.AddNode(em.PrepareNode(node))
	definesEdge := &basetypes.Edge{
		From: fileID, To: node.ID, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: startLine,
	}
	em.Result.AddEdge(em.PrepareEdge(definesEdge))
	memberOfEdge := &basetypes.Edge{
		From: node.ID, To: ownerID, Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: startLine,
	}
	em.Result.AddEdge(em.PrepareEdge(memberOfEdge))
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
