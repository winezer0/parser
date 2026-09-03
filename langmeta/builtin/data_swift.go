package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	entries := map[string]basetypes.NodeKind{
		// Built-in functions.
		"print":        basetypes.KindFunction,
		"println":      basetypes.KindFunction,
		"readLine":     basetypes.KindFunction,
		"abs":          basetypes.KindFunction,
		"max":          basetypes.KindFunction,
		"min":          basetypes.KindFunction,
		"stride":       basetypes.KindFunction,
		"swap":         basetypes.KindFunction,
		"assert":       basetypes.KindFunction,
		"precondition": basetypes.KindFunction,
		"fatalError":   basetypes.KindFunction,

		// Built-in types.
		"String":     basetypes.KindType,
		"Int":        basetypes.KindType,
		"Double":     basetypes.KindType,
		"Float":      basetypes.KindType,
		"Bool":       basetypes.KindType,
		"Array":      basetypes.KindType,
		"Dictionary": basetypes.KindType,
		"Set":        basetypes.KindType,
		"Optional":   basetypes.KindType,
		"Any":        basetypes.KindType,
		"AnyObject":  basetypes.KindType,
		"Character":  basetypes.KindType,
		"Range":      basetypes.KindType,
		"Void":       basetypes.KindType,

		// Constants.
		"nil":   basetypes.KindConstant,
		"true":  basetypes.KindConstant,
		"false": basetypes.KindConstant,
	}
	Register(basetypes.LanguageSwift, entries)
}
