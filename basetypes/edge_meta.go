package basetypes

// RelationSubtypeMeta 构造关系子类型元数据。
func RelationSubtypeMeta(subtype string) map[string]any {
	if subtype == "" {
		return nil
	}
	return map[string]any{MetaRelationSubtype: subtype}
}

// SetRelationSubtype 在边上写入关系子类型元数据。
func SetRelationSubtype(edge *Edge, subtype string) {
	if edge == nil || subtype == "" {
		return
	}
	if edge.Meta == nil {
		edge.Meta = map[string]any{}
	}
	edge.Meta[MetaRelationSubtype] = subtype
}
