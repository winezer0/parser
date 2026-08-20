package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageRust, map[string]basetypes.NodeKind{
		"Command::new":  basetypes.KindFunction,
		"new":           basetypes.KindFunction,
		"*.collect":     basetypes.KindMethod,
		"*.len":         basetypes.KindMethod,
		"*.unwrap":      basetypes.KindMethod,
		"Command.arg":   basetypes.KindFunction,
		"Command.spawn": basetypes.KindFunction,
		"*.arg":         basetypes.KindFunction,
		"*.spawn":       basetypes.KindFunction,
		"str":           basetypes.KindType,
	})
}
