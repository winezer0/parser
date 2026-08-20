package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageC, map[string]basetypes.NodeKind{
		"system": basetypes.KindFunction,
		"popen":  basetypes.KindFunction,
		"char":   basetypes.KindType,
		"int":    basetypes.KindType,
		"void":   basetypes.KindType,
	})
}
