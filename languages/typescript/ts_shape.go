package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// buildTSShapes post-processing: iterate emitted KindField nodes, aggregate by type into Shape
// and write the Shape into the corresponding type/interface node Meta[basetypes.MetaShape]
func (h *TSHandler) buildTSShapes(em *tsemitter.NodeEmitter) {
	// aggregate fields by receiver (type/interface name)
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

		// determine required: TS field names ending with ? indicate optional
		required := !strings.HasSuffix(n.Name, "?")
		name := strings.TrimSuffix(n.Name, "?")

		// determine repeated: Array<X> or X[]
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

	// build Shape for each type with fields and write to the type node Meta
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
		// find the type node and write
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

// detectTSShapeKind infers the Shape type from emitted nodes
func detectTSShapeKind(em *tsemitter.NodeEmitter, typeName string) string {
	for _, n := range em.Result.Nodes {
		if n.Name != typeName || n.FilePath != em.FilePath {
			continue
		}
		switch n.Kind {
		case basetypes.KindInterface:
			return basetypes.SubKindInterface
		case basetypes.KindType:
			if isAlias, _ := n.Meta[basetypes.MetaTypeAlias].(bool); isAlias {
				return basetypes.SubKindType
			}
			return basetypes.SubKindClass
		}
	}
	return basetypes.SubKindClass
}
