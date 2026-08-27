package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// buildRustShapes Post-processing: aggregates Shape from emitted KindField nodes to type nodes
func (h *RustHandler) buildRustShapes(em *tsemitter.NodeEmitter) {
	type fieldInfo struct{ name, typ string }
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
		byType[receiver] = append(byType[receiver], fieldInfo{name: n.Name, typ: fieldType})
	}

	for typeName, fields := range byType {
		shape := &basetypes.Shape{
			Kind:   basetypes.SubKindStruct,
			Fields: make([]basetypes.ShapeField, 0, len(fields)),
		}
		for _, f := range fields {
			shape.Fields = append(shape.Fields, basetypes.ShapeField{
				Name: f.name,
				Type: f.typ,
			})
		}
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
