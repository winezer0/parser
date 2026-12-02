package jsts

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	dynamicFunctionField = "function"
	dynamicIndexField    = "index"
	dynamicStringSyntax  = "string"
)

// DynamicPropertyKey shares JS/TS literal admission without interpreting arbitrary quoted expressions.
func DynamicPropertyKey(call *tsitter.Node, source []byte) (string, basetypes.DynamicKeyKind) {
	if call == nil {
		return "", basetypes.DynamicKeyUnknown
	}
	function := call.ChildByFieldName(dynamicFunctionField)
	if function == nil {
		return "", basetypes.DynamicKeyUnknown
	}
	key := function.ChildByFieldName(dynamicIndexField)
	if key == nil {
		return "", basetypes.DynamicKeyUnknown
	}
	raw := key.Content(source)
	// Escape decoding and template evaluation need language proofs; keep unsupported forms unknown.
	if key.Type() != dynamicStringSyntax || len(raw) < 2 || strings.ContainsRune(raw, '\\') {
		return raw, basetypes.DynamicKeyUnknown
	}
	return raw[1 : len(raw)-1], basetypes.DynamicKeyLiteral
}
