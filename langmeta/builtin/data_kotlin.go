package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageKotlin, map[string]BuiltinKind{
		"Runtime.exec":         BuiltinFunc,
		"Runtime.getRuntime":   BuiltinFunc,
		"ProcessBuilder.start": BuiltinFunc,
		"String.equals":        BuiltinFunc,
		"*.isNotEmpty":         BuiltinMethod,
		"String.isNotEmpty":    BuiltinMethod,
		"String":               BuiltinType,
		"Int":                  BuiltinType,
		"Long":                 BuiltinType,
		"Double":               BuiltinType,
		"Boolean":              BuiltinType,
		"List":                 BuiltinType,
		"Map":                  BuiltinType,
		"Set":                  BuiltinType,
		"Any":                  BuiltinType,
		"Throwable":            BuiltinType,
		"Exception":            BuiltinType,
		"Unit":                 BuiltinType,
		"null":                 BuiltinConst,
		"true":                 BuiltinConst,
		"false":                BuiltinConst,
		"Array<String>":        BuiltinType,
	})
}
