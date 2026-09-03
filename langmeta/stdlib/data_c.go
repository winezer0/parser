package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageC, "stdlib.h", "stdio.h", "string.h")
}
