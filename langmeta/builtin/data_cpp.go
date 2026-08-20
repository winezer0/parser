package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageCpp, map[string]basetypes.NodeKind{
		"system":      basetypes.KindFunction,
		"popen":       basetypes.KindFunction,
		"*.c_str":     basetypes.KindMethod,
		"char":        basetypes.KindType,
		"int":         basetypes.KindType,
		"void":        basetypes.KindType,
		"string":      basetypes.KindType,
		"std::string": basetypes.KindType,
	})
}
