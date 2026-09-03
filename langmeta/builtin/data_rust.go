package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	entries := map[string]basetypes.NodeKind{
		"bool":  basetypes.KindType,
		"char":  basetypes.KindType,
		"str":   basetypes.KindType,
		"usize": basetypes.KindType,
		"isize": basetypes.KindType,
		"u8":    basetypes.KindType,
		"u16":   basetypes.KindType,
		"u32":   basetypes.KindType,
		"u64":   basetypes.KindType,
		"i8":    basetypes.KindType,
		"i16":   basetypes.KindType,
		"i32":   basetypes.KindType,
		"i64":   basetypes.KindType,
		"f32":   basetypes.KindType,
		"f64":   basetypes.KindType,
	}
	Register(basetypes.LanguageRust, entries)
}
