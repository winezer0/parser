package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageC, map[string]BuiltinKind{
		"system": BuiltinFunc,
		"popen":  BuiltinFunc,
		"char":   BuiltinType,
		"int":    BuiltinType,
		"void":   BuiltinType,
	})
}
