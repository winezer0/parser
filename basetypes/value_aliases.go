package basetypes

// MetaValuePossibleObjects preserves actual conditional reference targets across persistence.
const MetaValuePossibleObjects = "value_possible_objects"

// ValuePossibleObjects decodes parser-owned alias evidence before or after JSON persistence.
func ValuePossibleObjects(meta map[string]any) []string {
	switch objects := meta[MetaValuePossibleObjects].(type) {
	case []string:
		return append([]string(nil), objects...)
	case []any:
		var result []string
		for _, object := range objects {
			if identity, ok := object.(string); ok && identity != "" {
				result = append(result, identity)
			}
		}
		return result
	default:
		return nil
	}
}
