package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoStructFields 遍历 struct_type 节点的 field_declaration 列表
// 并为每个声明的字段发射一个 KindField 节点，同时收集字段级 Shape 信息
// 返回值: 类型的外部可见字段结构，nil 表示无法提取
func (h *GoHandler) emitGoStructFields(structNode *sitter.Node, src []byte, ownerID, ownerName, fileID string, em *basetypes.NodeEmitter) *basetypes.Shape {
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
	shape := &basetypes.Shape{Kind: "struct"}
	for i := 0; i < int(fieldList.NamedChildCount()); i++ {
		h.emitGoStructFieldDecl(fieldList.NamedChild(i), ctx, shape)
	}
	if len(shape.Fields) == 0 {
		return nil
	}
	return shape
}

// goStructFieldEmitCtx 聚合结构体字段发射上下文
type goStructFieldEmitCtx struct {
	src       []byte
	ownerID   string
	ownerName string
	fileID    string
	em        *basetypes.NodeEmitter
}

// goStructFieldDecl 保存单个 field_declaration 的解析结果
type goStructFieldDecl struct {
	decl      *sitter.Node
	nameNodes []*sitter.Node
	typeNode  *sitter.Node
	fieldType string
	jsonTag   string
	required  bool
	repeated  bool
}

// goStructDeclarationFieldList 查找 struct_type 下的 field_declaration_list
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

// emitGoStructFieldDecl 处理单个 Go struct 字段声明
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

// parseGoStructFieldDecl 解析 Go struct 字段声明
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
		_, field.repeated = parseGoFieldFlags(field.typeNode)
	}
	if tagNode != nil {
		field.jsonTag, field.required = parseGoJSONTag(strings.Trim(tagNode.Content(src), "\"`"))
	}
	return field
}

// collectGoStructFieldChild 收集字段声明中的名称、类型和 tag 节点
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

// emitNamedGoStructFields 发射具名字段节点并收集 Shape
func (h *GoHandler) emitNamedGoStructFields(field goStructFieldDecl, ctx goStructFieldEmitCtx, shape *basetypes.Shape) {
	// 导出字段才加入 Shape（小写字段不出现在序列化输出中）
	for _, nm := range field.nameNodes {
		fieldName := nm.Content(ctx.src)
		h.emitGoFieldNode(field.decl, nm, fieldName, field.fieldType, ctx.ownerID, ctx.ownerName, ctx.fileID, ctx.src, ctx.em)
		if isExportedGoName(fieldName) {
			appendGoStructShapeField(shape, field, fieldName, nm, ctx.src)
		}
	}
}

// appendGoStructShapeField 追加结构体 Shape 字段信息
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
	_ = wireName // 保留语意，后续可用 MetaWireName
}

// emitEmbeddedGoStructField 发射嵌入字段和组合关系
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

// emitGoEmbeddedComposeEdge 发射嵌入字段的 composes 边
func (h *GoHandler) emitGoEmbeddedComposeEdge(field goStructFieldDecl, ctx goStructFieldEmitCtx) {
	target := canonicalizeGoTypeRef(field.fieldType)
	if target == "" {
		return
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageGo, IsResolved: false}
	if existingID := ctx.em.FindNodeID(basetypes.KindType, target); existingID != "" {
		toNode = basetypes.ToNode{ID: existingID, IsResolved: true}
	}
	edge := basetypes.MakeEdge(ctx.ownerID, toNode, basetypes.EdgeComposes, ctx.em.FilePath, int(field.typeNode.StartPoint().Row)+1)
	if !toNode.IsResolved {
		edge.Source = basetypes.SourceUnknown
	}
	edge.Origin = basetypes.OriginASTInferred
	ctx.em.Result.AddEdge(ctx.em.PrepareEdgeObj(edge))
}

// parseGoFieldFlags 解析字段类型的指针 / 切片标记
func parseGoFieldFlags(typeNode *sitter.Node) (isPointer, isRepeated bool) {
	cur := typeNode
	if cur.Type() == "pointer_type" {
		isPointer = true
		// 继续查看底层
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

// parseGoJSONTag 解析 json:"name,omitempty" 格式的标签，返回 json 名称和是否必须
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
	// Go 默认要求字段存在，除非有 omitempty 且非指针
	hasOmitempty := false
	for _, p := range parts[1:] {
		if strings.TrimSpace(p) == "omitempty" {
			hasOmitempty = true
		}
	}
	required = !hasOmitempty
	return
}

// isExportedGoName 判断 Go 标识符是否导出（首字母大写）
func isExportedGoName(name string) bool {
	if len(name) == 0 {
		return false
	}
	return name[0] >= 'A' && name[0] <= 'Z'
}

// stripPointerPrefix 去除类型表达式的前导 * 用于 Shape.Type
func stripPointerPrefix(typ string) string {
	return strings.TrimLeft(typ, "*")
}

// truncateFieldComment 截断字段注释到合理长度
func truncateFieldComment(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return s
}

// emitGoFieldNode 发射单个字段节点
func (h *GoHandler) emitGoFieldNode(decl, anchor *sitter.Node, fieldName, fieldType, ownerID, ownerName, fileID string, src []byte, em *basetypes.NodeEmitter) {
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
	em.InitNodeID(node)
	node.UpdateQualName(fieldName, basetypes.KindField)
	em.Result.AddPreparedNode(em.PrepareNodeObj(node))
	definesEdge := &basetypes.Edge{
		From: fileID, To: node.ID, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: startLine,
	}
	em.Result.AddEdge(em.PrepareEdgeObj(definesEdge))
	memberOfEdge := &basetypes.Edge{
		From: node.ID, To: ownerID, Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: startLine,
	}
	em.Result.AddEdge(em.PrepareEdgeObj(memberOfEdge))
}

// embeddedFieldName 返回嵌入字段类型的尾部标识符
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
