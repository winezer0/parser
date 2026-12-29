package basetypes

// SystemCallableMetadata projects only immutable catalog evidence and detaches the result map.
func SystemCallableMetadata(meta map[string]any) map[string]any {
	var result map[string]any
	for _, key := range []string{MetaCallableAvailability, MetaCallableSignatures} {
		if value, ok := meta[key].(string); ok && value != "" {
			if result == nil {
				result = make(map[string]any)
			}
			result[key] = value
		}
	}
	return result
}
