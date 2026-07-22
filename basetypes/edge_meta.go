package basetypes

// RelationSubtypeMeta constructs relation-subtype metadata.
func RelationSubtypeMeta(subtype string) map[string]any {
	if subtype == "" {
		return nil
	}
	return map[string]any{MetaRelationSubtype: subtype}
}

// SetRelationSubtype writes relation-subtype metadata onto an edge.
func SetRelationSubtype(edge *Edge, subtype string) {
	if edge == nil || subtype == "" {
		return
	}
	if edge.Meta == nil {
		edge.Meta = map[string]any{}
	}
	edge.Meta[MetaRelationSubtype] = subtype
}
