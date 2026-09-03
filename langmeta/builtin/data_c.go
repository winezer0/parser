package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	entries := map[string]basetypes.NodeKind{
		"char": basetypes.KindType,
		"int":  basetypes.KindType,
		"void": basetypes.KindType,
	}
	Register(basetypes.LanguageC, entries)
}
