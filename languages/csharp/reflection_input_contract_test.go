package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpReflectionKeysRejectIncompleteInput distinguishes known names from incomplete dynamic expressions.
func TestCSharpReflectionKeysRejectIncompleteInput(t *testing.T) {
	for _, tc := range []struct {
		expr, key string
		kind      basetypes.DynamicKeyKind
		ok        bool
	}{
		{`type.GetMethod("Run").Invoke()`, "Run", basetypes.DynamicKeyLiteral, true},
		{`type.GetMethod(nameof(Type.Run)).Invoke()`, "Run", basetypes.DynamicKeyConstant, true},
		{`type.Invoke()`, "", basetypes.DynamicKeyUnknown, false},
		{`type.GetMethod("unfinished`, "", basetypes.DynamicKeyUnknown, false},
		{`type.GetMethod("\q").Invoke()`, "", basetypes.DynamicKeyUnknown, false},
		{`type.GetMethod("").Invoke()`, "", basetypes.DynamicKeyUnknown, false},
		{`type.GetMethod(value).Invoke()`, "", basetypes.DynamicKeyUnknown, false},
		{`type.GetMethod(nameof()).Invoke()`, "", basetypes.DynamicKeyUnknown, false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			key, kind, ok := csharpReflectionKey(tc.expr)
			if key != tc.key || kind != tc.kind || ok != tc.ok {
				t.Errorf("key=%q kind=%s ok=%t", key, kind, ok)
			}
		})
	}
}
