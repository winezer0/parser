package basetypes

import "strconv"

const (
	MetaCallLiteralArguments = "call_literal_arguments"
	MetaCallBooleanArguments = "call_boolean_arguments"
	MetaCallNilArguments     = "call_nil_arguments"
	MetaCallNilBuiltinProven = "call_nil_builtin_proven"
	GoNilLiteral             = "nil"
)

// CallArgumentIsLiteral reports explicit syntax evidence, never absence of an argument edge.
func CallArgumentIsLiteral(meta map[string]any, position int) bool {
	return callLiteralPosition(meta[MetaCallLiteralArguments], position) ||
		meta[MetaCallNilBuiltinProven] == true && callLiteralPosition(meta[MetaCallNilArguments], position)
}

// CallArgumentBoolean returns only explicitly recorded boolean syntax at an actual positional slot.
func CallArgumentBoolean(meta map[string]any, position int) (bool, bool) {
	value, ok := callArgumentSyntax(meta[MetaCallBooleanArguments], position)
	if !ok || value != "true" && value != "false" {
		return false, false
	}
	return value == "true", true
}

// callLiteralPosition decodes canonical positive positions across JSON persistence.
func callLiteralPosition(stored any, position int) bool {
	if position <= 0 {
		return false
	}
	wanted := strconv.Itoa(position)
	switch values := stored.(type) {
	case []string:
		for _, value := range values {
			if value == wanted {
				return true
			}
		}
	case []any:
		for _, value := range values {
			if value == wanted {
				return true
			}
		}
	}
	return false
}
