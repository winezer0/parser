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
	if structNode == nil {
		return nil
	}
	var fieldList *sitter.Node
	for i := 0; i < int(structNode.ChildCount()); i++ {
		c := structNode.Child(i)
		if c != nil && c.Type() == "field_declaration_list" {
			fieldList = c
			break
		}
	}
	if fieldList == nil {
		return nil
	}
	shape := &basetypes.Shape{Kind: "struct"}
	for i := 0; i < int(fieldList.NamedChildCount()); i++ {
		decl := fieldList.NamedChild(i)
		if decl == nil || decl.Type() != "field_declaration" {
			continue
		}
		var nameNodes []*sitter.Node
		var typeNode *sitter.Node
		var tagNode *sitter.Node
		for j := 0; j < int(decl.NamedChildCount()); j++ {
			c := decl.NamedChild(j)
			if c == nil {
				continue
			}
			switch c.Type() {
			case "field_identifier":
				nameNodes = append(nameNodes, c)
			case "type_identifier", "qualified_type", "pointer_type",
				"generic_type", "slice_type", "array_type", "map_type",
				"channel_type", "function_type", "interface_type", "struct_type":
				if typeNode == nil {
					typeNode = c
				}
			case "interpreted_string_literal", "raw_string_literal":
				if tagNode == nil && strings.Contains(c.Content(src), ":") {
					tagNode = c
				}
			}
		}
		var fieldType string
		var isRepeated bool
		if typeNode != nil {
			fieldType = strings.TrimSpace(typeNode.Content(src))
			_, isRepeated = parseGoFieldFlags(typeNode)
		}
		jsonTag := ""
		isRequired := false
		if tagNode != nil {
			jsonTag, isRequired = parseGoJSONTag(strings.Trim(tagNode.Content(src), "\"`"))
		}
		// 导出字段才加入 Shape（小写字段不出现在序列化输出中）
		if len(nameNodes) > 0 {
			for _, nm := range nameNodes {
				fieldName := nm.Content(src)
				h.emitGoFieldNode(decl, nm, fieldName, fieldType, ownerID, ownerName, fileID, src, em)
				if isExportedGoName(fieldName) {
					wireName := jsonTag
					if wireName == "" {
						wireName = fieldName
					}
					comment := ExtractDocAbove(src, int(nm.StartPoint().Row), DocLangSlashSlash)
					shape.Fields = append(shape.Fields, basetypes.ShapeField{
						Name:     fieldName,
						Type:     stripPointerPrefix(fieldType),
						JSONTag:  jsonTag,
						Required: isRequired,
						Repeated: isRepeated,
						Comment:  truncateFieldComment(comment),
					})
					_ = wireName // 保留语意，后续可用 MetaWireName
				}
			}
			continue
		}
		if typeNode != nil {
			if fieldName := embeddedFieldName(typeNode, src); fieldName != "" {
				h.emitGoFieldNode(decl, typeNode, fieldName, fieldType, ownerID, ownerName, fileID, src, em)
				if target := canonicalizeGoTypeRef(fieldType); target != "" {
					var toNode basetypes.ToNode
					if existingID := em.FindNodeID(basetypes.KindType, target); existingID != "" {
						toNode = basetypes.ToNode{ID: existingID, IsResolved: true}
					} else {
						toNode = basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Source: basetypes.SourceExt, Language: basetypes.LanguageGo, IsResolved: true}
					}
					edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeComposes, em.FilePath, int(typeNode.StartPoint().Row)+1)
					edge.Origin = basetypes.OriginASTInferred
					em.AddEdgeObj(edge)
				}
			}
		}
	}
	if len(shape.Fields) == 0 {
		return nil
	}
	return shape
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
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       ownerName + "." + fieldName,
		NodeKind:   basetypes.KindField,
		StartLine:  startLine,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   ownerName,
		IsResolved: true,
	}.ToNodeID()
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
		ID: id, Kind: basetypes.KindField, Name: fieldName,
		TypeName: ownerName, PkgName: em.PkgName,
		FilePath: em.FilePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageGo, Meta: meta,
	}
	node.UpdateQualName(fieldName, basetypes.KindField)
	em.AddNodeObj(node)
	definesEdge := &basetypes.Edge{
		From: fileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: startLine,
	}
	em.AddEdgeObj(definesEdge)
	memberOfEdge := &basetypes.Edge{
		From: id, To: ownerID, Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: startLine,
	}
	em.AddEdgeObj(memberOfEdge)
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
