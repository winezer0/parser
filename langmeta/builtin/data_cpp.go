package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageCpp, map[string]BuiltinKind{
		"system":      BuiltinFunc,
		"popen":       BuiltinFunc,
		"*.c_str":     BuiltinMethod,
		"char":        BuiltinType,
		"int":         BuiltinType,
		"void":        BuiltinType,
		"string":      BuiltinType,
		"std::string": BuiltinType,
	})
}
