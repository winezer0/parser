package php

import "github.com/winezer0/parser/basetypes"

// resolveQualifiedTypeEdges projects only unique fully qualified source type evidence.
func (context *phpExpressionContext) resolveQualifiedTypeEdges() {
	for _, edge := range context.result.Edges {
		if edge.Kind != basetypes.EdgeExtends && edge.Kind != basetypes.EdgeImplements {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.QualName == "" {
			continue
		}
		if selected := context.uniqueQualifiedType(target); selected != nil {
			copy := *selected
			copy.InitNodeID()
			edge.To = copy.ID
		}
	}
}
