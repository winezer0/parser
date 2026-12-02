package basetypes

import (
	"encoding/json"
	"strings"
)

// MetaCallSourceSpan preserves the original AST range of one Calls occurrence.
const MetaCallSourceSpan = "call_source_span"

const (
	callSpanType      = "Type"
	callSpanStartByte = "StartByte"
	callSpanEndByte   = "EndByte"
	callSpanStartLine = "StartLine"
	callSpanStartCol  = "StartCol"
	callSpanEndLine   = "EndLine"
	callSpanEndCol    = "EndCol"
	callSpanText      = "Text"
)

// CallSourceSpanMetadata encodes a valid occurrence without retaining source text.
func CallSourceSpanMetadata(span SyntaxFact) (map[string]any, bool) {
	if !validCallSourceSpan(span) {
		return nil, false
	}
	return map[string]any{
		callSpanType: span.Type, callSpanStartByte: span.StartByte, callSpanEndByte: span.EndByte,
		callSpanStartLine: span.StartLine, callSpanStartCol: span.StartCol,
		callSpanEndLine: span.EndLine, callSpanEndCol: span.EndCol,
	}, true
}

// CallSourceSpanFromMeta reads a complete typed or persisted occurrence without changing metadata.
func CallSourceSpanFromMeta(meta map[string]any) (SyntaxFact, bool) {
	var span SyntaxFact
	switch value := meta[MetaCallSourceSpan].(type) {
	case SyntaxFact:
		span = value
	case map[string]any:
		if !validCallSourceSpanFields(value) {
			return SyntaxFact{}, false
		}
		encoded, err := json.Marshal(value)
		if err != nil || json.Unmarshal(encoded, &span) != nil {
			return SyntaxFact{}, false
		}
	default:
		return SyntaxFact{}, false
	}
	if !validCallSourceSpan(span) {
		return SyntaxFact{}, false
	}
	return span, true
}

// validCallSourceSpanFields rejects omitted coordinates, coercions and hidden semantic fields.
func validCallSourceSpanFields(value map[string]any) bool {
	if len(value) != 7 && len(value) != 8 {
		return false
	}
	if typeName, ok := value[callSpanType].(string); !ok || typeName == "" {
		return false
	}
	for _, key := range []string{callSpanStartByte, callSpanEndByte, callSpanStartLine, callSpanStartCol, callSpanEndLine, callSpanEndCol} {
		if !callSourceSpanNumber(value[key]) {
			return false
		}
	}
	if len(value) == 8 {
		text, ok := value[callSpanText].(string)
		return ok && text == ""
	}
	return true
}

// callSourceSpanNumber permits JSON numeric values while rejecting null and string coercions.
func callSourceSpanNumber(value any) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
		return true
	default:
		return false
	}
}

// validCallSourceSpan validates absolute bytes and ordered one-based source coordinates.
func validCallSourceSpan(span SyntaxFact) bool {
	if span.Text != "" || span.Type == "" || span.Type != strings.TrimSpace(span.Type) ||
		span.EndByte <= span.StartByte || span.StartLine <= 0 || span.EndLine < span.StartLine ||
		span.StartCol <= 0 || span.EndCol <= 0 {
		return false
	}
	if span.StartLine == span.EndLine {
		return span.EndCol > span.StartCol && uint64(span.EndCol-span.StartCol) == uint64(span.EndByte-span.StartByte)
	}
	return true
}
