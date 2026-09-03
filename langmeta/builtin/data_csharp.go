package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	entries := map[string]basetypes.NodeKind{
		"null":     basetypes.KindConstant,
		"true":     basetypes.KindConstant,
		"false":    basetypes.KindConstant,
		"string":   basetypes.KindType,
		"string[]": basetypes.KindType,
		"int":      basetypes.KindType,
		"bool":     basetypes.KindType,
		"void":     basetypes.KindType,
		"object":   basetypes.KindType,
	}
	Register(basetypes.LanguageCSharp, entries)
}
