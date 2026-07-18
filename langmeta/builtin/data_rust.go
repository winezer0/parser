package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageRust, map[string]BuiltinKind{
		"Command::new":  BuiltinFunc,
		"new":           BuiltinFunc,
		"*.collect":     BuiltinMethod,
		"*.len":         BuiltinMethod,
		"*.unwrap":      BuiltinMethod,
		"Command.arg":   BuiltinFunc,
		"Command.spawn": BuiltinFunc,
		"*.arg":         BuiltinFunc,
		"*.spawn":       BuiltinFunc,
		"str":           BuiltinType,
	})
}
