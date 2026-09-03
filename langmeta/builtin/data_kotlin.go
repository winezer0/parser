package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	entries := map[string]basetypes.NodeKind{
		"Unit":          basetypes.KindType,
		"Any":           basetypes.KindType,
		"Nothing":       basetypes.KindType,
		"Boolean":       basetypes.KindType,
		"Byte":          basetypes.KindType,
		"Short":         basetypes.KindType,
		"Int":           basetypes.KindType,
		"Long":          basetypes.KindType,
		"Float":         basetypes.KindType,
		"Double":        basetypes.KindType,
		"Char":          basetypes.KindType,
		"Array<String>": basetypes.KindType,
		"null":          basetypes.KindConstant,
		"true":          basetypes.KindConstant,
		"false":         basetypes.KindConstant,
	}
	Register(basetypes.LanguageKotlin, entries)
}
