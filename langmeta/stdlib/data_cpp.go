package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageCpp, "std::", "boost::", "cstdlib", "stdlib.h")
}
