package callsutils

import (
	"strconv"

	"github.com/winezer0/parser/tsitter"
)

const (
	cLookupIdentifier     = "identifier"
	cLookupString         = "string_literal"
	cLookupComment        = "comment"
	cLookupFunctionField  = "function"
	cLookupArgumentsField = "arguments"
	cLookupDlsym          = "dlsym"
	cLookupGetProcAddress = "GetProcAddress"
)

// CSymbolLookupKey admits a direct C-family lookup and its actual second literal argument.
// Language adapters must separately reject occupied or source-defined lookup identifiers.
func CSymbolLookupKey(call *tsitter.Node, source []byte) string {
	if call == nil {
		return ""
	}
	function := call.ChildByFieldName(cLookupFunctionField)
	if function == nil || function.Type() != cLookupIdentifier {
		return ""
	}
	name := function.Content(source)
	if name != cLookupDlsym && name != cLookupGetProcAddress {
		return ""
	}
	arguments := call.ChildByFieldName(cLookupArgumentsField)
	var values []*tsitter.Node
	for i := 0; arguments != nil && i < int(arguments.NamedChildCount()); i++ {
		if child := arguments.NamedChild(i); child.Type() != cLookupComment {
			values = append(values, child)
		}
	}
	if len(values) != 2 || values[1].Type() != cLookupString {
		return ""
	}
	// Reject unsupported C literal forms rather than treating their source spelling as a symbol.
	key, err := strconv.Unquote(values[1].Content(source))
	if err != nil {
		return ""
	}
	return key
}
