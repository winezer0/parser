package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageGo, map[string]BuiltinKind{
		// Built-in functions.
		"append":           BuiltinFunc,
		"cap":              BuiltinFunc,
		"clear":            BuiltinFunc,
		"close":            BuiltinFunc,
		"complex":          BuiltinFunc,
		"copy":             BuiltinFunc,
		"delete":           BuiltinFunc,
		"imag":             BuiltinFunc,
		"len":              BuiltinFunc,
		"make":             BuiltinFunc,
		"max":              BuiltinFunc,
		"min":              BuiltinFunc,
		"new":              BuiltinFunc,
		"panic":            BuiltinFunc,
		"print":            BuiltinFunc,
		"println":          BuiltinFunc,
		"real":             BuiltinFunc,
		"recover":          BuiltinFunc,
		"*.Query":          BuiltinMethod,
		"*.Get":            BuiltinMethod,
		"*.Write":          BuiltinMethod,
		"*.CombinedOutput": BuiltinMethod,

		// Built-in types.
		"bool":       BuiltinType,
		"byte":       BuiltinType,
		"complex64":  BuiltinType,
		"complex128": BuiltinType,
		"error":      BuiltinType,
		"float32":    BuiltinType,
		"float64":    BuiltinType,
		"int":        BuiltinType,
		"int8":       BuiltinType,
		"int16":      BuiltinType,
		"int32":      BuiltinType,
		"int64":      BuiltinType,
		"rune":       BuiltinType,
		"string":     BuiltinType,
		"uint":       BuiltinType,
		"uint8":      BuiltinType,
		"uint16":     BuiltinType,
		"uint32":     BuiltinType,
		"uint64":     BuiltinType,
		"uintptr":    BuiltinType,

		// Built-in constants.
		"true":           BuiltinConst,
		"false":          BuiltinConst,
		"nil":            BuiltinConst,
		"iota":           BuiltinConst,
		"ResponseWriter": BuiltinType,
		"pointer":        BuiltinType,
	})
}
