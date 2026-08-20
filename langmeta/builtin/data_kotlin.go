package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageKotlin, map[string]basetypes.NodeKind{
		"Runtime.exec":         basetypes.KindFunction,
		"Runtime.getRuntime":   basetypes.KindFunction,
		"ProcessBuilder.start": basetypes.KindFunction,
		"String.equals":        basetypes.KindFunction,
		"*.isNotEmpty":         basetypes.KindMethod,
		"String.isNotEmpty":    basetypes.KindMethod,
		"String":               basetypes.KindType,
		"Int":                  basetypes.KindType,
		"Long":                 basetypes.KindType,
		"Double":               basetypes.KindType,
		"Boolean":              basetypes.KindType,
		"List":                 basetypes.KindType,
		"Map":                  basetypes.KindType,
		"Set":                  basetypes.KindType,
		"Any":                  basetypes.KindType,
		"Throwable":            basetypes.KindType,
		"Exception":            basetypes.KindType,
		"Unit":                 basetypes.KindType,
		"null":                 basetypes.KindConstant,
		"true":                 basetypes.KindConstant,
		"false":                basetypes.KindConstant,
		"Array<String>":        basetypes.KindType,
	})
}
