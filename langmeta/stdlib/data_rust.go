package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageRust, "std", "core", "alloc", "proc_macro", "test")
}
