package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageSwift, map[string]BuiltinKind{
		// Built-in functions.
		"print":        BuiltinFunc,
		"println":      BuiltinFunc,
		"readLine":     BuiltinFunc,
		"abs":          BuiltinFunc,
		"max":          BuiltinFunc,
		"min":          BuiltinFunc,
		"stride":       BuiltinFunc,
		"swap":         BuiltinFunc,
		"assert":       BuiltinFunc,
		"precondition": BuiltinFunc,
		"fatalError":   BuiltinFunc,

		// Built-in types.
		"String":     BuiltinType,
		"Int":        BuiltinType,
		"Double":     BuiltinType,
		"Float":      BuiltinType,
		"Bool":       BuiltinType,
		"Array":      BuiltinType,
		"Dictionary": BuiltinType,
		"Set":        BuiltinType,
		"Optional":   BuiltinType,
		"Any":        BuiltinType,
		"AnyObject":  BuiltinType,
		"Character":  BuiltinType,
		"Range":      BuiltinType,
		"Void":       BuiltinType,

		// Constants.
		"nil":   BuiltinConst,
		"true":  BuiltinConst,
		"false": BuiltinConst,
	})
}
