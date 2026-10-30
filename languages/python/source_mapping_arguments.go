package python

import "github.com/winezer0/parser/tsitter"

const (
	operationMappingString        = "string"
	operationMappingStringStart   = "string_start"
	operationMappingStringContent = "string_content"
	operationMappingStringEnd     = "string_end"
	operationMappingSingleQuote   = "'"
	operationMappingDoubleQuote   = "\""
	operationMappingTripleSingle  = "'''"
	operationMappingTripleDouble  = "\"\"\""
)

// sourceMappingKey reads unprefixed, unescaped static string content from the registered Python grammar.
func sourceMappingKey(node *tsitter.Node, source []byte) (string, bool) {
	if node == nil || node.Type() != operationMappingString || node.NamedChildCount() != 3 {
		return "", false
	}
	start, content, end := node.NamedChild(0), node.NamedChild(1), node.NamedChild(2)
	if start.Type() != operationMappingStringStart || content.Type() != operationMappingStringContent || end.Type() != operationMappingStringEnd || content.NamedChildCount() != 0 {
		return "", false
	}
	quote := start.Content(source)
	if quote != end.Content(source) {
		return "", false
	}
	switch quote {
	case operationMappingSingleQuote, operationMappingDoubleQuote, operationMappingTripleSingle, operationMappingTripleDouble:
		return content.Content(source), true
	default:
		return "", false
	}
}
