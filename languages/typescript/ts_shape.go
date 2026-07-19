package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// buildTSShapes 后处理：遍历已发射的 KindField 节点，按类型聚合为 Shape
// 并将 Shape 写入对应类型/接口节点的 Meta[basetypes.MetaShape]
func (h *TSHandler) buildTSShapes(em *basetypes.NodeEmitter) {
	// 按 receiver（类型/接口名）聚合字段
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
		isInterface, _ := n.Meta[basetypes.MetaIsInterface].(bool)
		_ = isInterface

		// 判断 required：TS 字段名以 ? 结尾表示可选
		required := !strings.HasSuffix(n.Name, "?")
		name := strings.TrimSuffix(n.Name, "?")

		// 判断 repeated：Array<X> 或 X[]
		repeated := false
		if strings.HasPrefix(fieldType, "Array<") || strings.HasSuffix(fieldType, "[]") {
			repeated = true
		}

		typ := strings.TrimSpace(fieldType)
		if repeated && strings.HasPrefix(typ, "Array<") && strings.HasSuffix(typ, ">") {
			typ = strings.TrimSpace(typ[6 : len(typ)-1])
		}
		if repeated && strings.HasSuffix(typ, "[]") {
			typ = strings.TrimSpace(typ[:len(typ)-2])
		}

		byType[receiver] = append(byType[receiver], fieldInfo{
			name: name, typ: typ, required: required,
		})
	}

	// 为每个有字段的类型构建 Shape 并写入类型节点 Meta
	for typeName, fields := range byType {
		shape := &basetypes.Shape{
			Kind:   detectTSShapeKind(em, typeName),
			Fields: make([]basetypes.ShapeField, 0, len(fields)),
		}
		for _, f := range fields {
			shape.Fields = append(shape.Fields, basetypes.ShapeField{
				Name:     f.name,
				Type:     f.typ,
				Required: f.required,
			})
		}
		// 找到类型节点并写入
		for _, n := range em.Result.Nodes {
			if (n.Kind == basetypes.KindType || n.Kind == basetypes.KindInterface) &&
				n.Name == typeName && n.FilePath == em.FilePath {
				if n.Meta == nil {
					n.Meta = map[string]any{}
				}
				n.Meta[basetypes.MetaShape] = shape
				break
			}
		}
	}
}

// detectTSShapeKind 从已发射的节点推断 Shape 类型
func detectTSShapeKind(em *basetypes.NodeEmitter, typeName string) string {
	for _, n := range em.Result.Nodes {
		if n.Name != typeName || n.FilePath != em.FilePath {
			continue
		}
		switch n.Kind {
		case basetypes.KindInterface:
			return "interface"
		case basetypes.KindType:
			if isAlias, _ := n.Meta[basetypes.MetaAlias].(bool); isAlias {
				return "type"
			}
			return "class"
		}
	}
	return "class"
}
