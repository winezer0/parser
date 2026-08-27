package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// buildJavaShapes post-processes: traverses emitted KindField nodes, aggregates by type into Shape
// and writes the Shape to the corresponding type node's Meta[basetypes.MetaShape]
func (h *JavaHandler) buildJavaShapes(em *tsemitter.NodeEmitter) {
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
		// Non-public fields are excluded from Shape (not included in API output)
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

		// Java fields are required by default (no Optional wrapping)
		required := !strings.HasPrefix(fieldType, "Optional<")

		byType[receiver] = append(byType[receiver], fieldInfo{
			name: n.Name, typ: typ, required: required,
		})
	}

	for typeName, fields := range byType {
		shape := &basetypes.Shape{
			Kind:   basetypes.SubKindClass,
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
