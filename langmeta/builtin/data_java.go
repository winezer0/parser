package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	entries := map[string]basetypes.NodeKind{
		"void":    basetypes.KindType,
		"int":     basetypes.KindType,
		"boolean": basetypes.KindType,
		"byte":    basetypes.KindType,
		"char":    basetypes.KindType,
		"short":   basetypes.KindType,
		"long":    basetypes.KindType,
		"float":   basetypes.KindType,
		"double":  basetypes.KindType,
		"null":    basetypes.KindConstant,
		"true":    basetypes.KindConstant,
		"false":   basetypes.KindConstant,
	}
	Register(basetypes.LanguageJava, entries)
}
