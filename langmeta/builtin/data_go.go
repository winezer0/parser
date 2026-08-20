package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageGo, map[string]basetypes.NodeKind{
		// Built-in functions.
		"append":           basetypes.KindFunction,
		"cap":              basetypes.KindFunction,
		"clear":            basetypes.KindFunction,
		"close":            basetypes.KindFunction,
		"complex":          basetypes.KindFunction,
		"copy":             basetypes.KindFunction,
		"delete":           basetypes.KindFunction,
		"imag":             basetypes.KindFunction,
		"len":              basetypes.KindFunction,
		"make":             basetypes.KindFunction,
		"max":              basetypes.KindFunction,
		"min":              basetypes.KindFunction,
		"new":              basetypes.KindFunction,
		"panic":            basetypes.KindFunction,
		"print":            basetypes.KindFunction,
		"println":          basetypes.KindFunction,
		"real":             basetypes.KindFunction,
		"recover":          basetypes.KindFunction,
		"*.Query":          basetypes.KindMethod,
		"*.Get":            basetypes.KindMethod,
		"*.Write":          basetypes.KindMethod,
		"*.CombinedOutput": basetypes.KindMethod,

		// Built-in types.
		"bool":       basetypes.KindType,
		"byte":       basetypes.KindType,
		"complex64":  basetypes.KindType,
		"complex128": basetypes.KindType,
		"error":      basetypes.KindType,
		"float32":    basetypes.KindType,
		"float64":    basetypes.KindType,
		"int":        basetypes.KindType,
		"int8":       basetypes.KindType,
		"int16":      basetypes.KindType,
		"int32":      basetypes.KindType,
		"int64":      basetypes.KindType,
		"rune":       basetypes.KindType,
		"string":     basetypes.KindType,
		"uint":       basetypes.KindType,
		"uint8":      basetypes.KindType,
		"uint16":     basetypes.KindType,
		"uint32":     basetypes.KindType,
		"uint64":     basetypes.KindType,
		"uintptr":    basetypes.KindType,

		// Built-in constants.
		"true":           basetypes.KindConstant,
		"false":          basetypes.KindConstant,
		"nil":            basetypes.KindConstant,
		"iota":           basetypes.KindConstant,
		"ResponseWriter": basetypes.KindType,
		"pointer":        basetypes.KindType,
	})
}
