package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// buildJavaShapes 后处理：遍历已发射的 KindField 节点，按类型聚合为 Shape
// 并将 Shape 写入对应类型节点的 Meta[basetypes.MetaShape]
func (h *JavaHandler) buildJavaShapes(em *basetypes.NodeEmitter) {
	type fieldInfo struct {
		name     string
		typ      string
		required bool
	}
	byType := map[string][]fieldInfo{}

	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := n.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" || n.Name == "" {
			continue
		}
		fieldType, _ := n.Meta[basetypes.MetaFieldType].(string)
		visibility, _ := n.Meta[basetypes.MetaVisibility].(string)
		// 非公开字段不入 Shape（不会出现在 API 输出中）
		if visibility != "" && visibility != basetypes.VisibilityPublic {
			continue
		}

		repeated := false
		if strings.HasPrefix(fieldType, "List<") || strings.HasSuffix(fieldType, "[]") {
			repeated = true
		}
		typ := strings.TrimSpace(fieldType)
		if repeated && strings.HasPrefix(typ, "List<") && strings.HasSuffix(typ, ">") {
			typ = strings.TrimSpace(typ[5 : len(typ)-1])
		}
		if repeated && strings.HasSuffix(typ, "[]") {
			typ = strings.TrimSpace(typ[:len(typ)-2])
		}

		// Java 字段默认 required（没有 Optional 包装）
		required := !strings.HasPrefix(fieldType, "Optional<")

		byType[receiver] = append(byType[receiver], fieldInfo{
			name: n.Name, typ: typ, required: required,
		})
	}

	for typeName, fields := range byType {
		shape := &basetypes.Shape{
			Kind:   "class",
			Fields: make([]basetypes.ShapeField, 0, len(fields)),
		}
		for _, f := range fields {
			shape.Fields = append(shape.Fields, basetypes.ShapeField{
				Name:     f.name,
				Type:     f.typ,
				Required: f.required,
				Repeated: strings.HasPrefix(f.typ, "List<") || strings.HasSuffix(f.typ, "[]"),
			})
		}
		for _, n := range em.Result.Nodes {
			if n.Kind == basetypes.KindType && n.Name == typeName && n.FilePath == em.FilePath {
				if n.Meta == nil {
					n.Meta = map[string]any{}
				}
				n.Meta[basetypes.MetaShape] = shape
				break
			}
		}
	}
}
