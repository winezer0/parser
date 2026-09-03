package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageKotlin, "java.", "javax.", "jakarta.", "jdk.", "sun.", "com.sun.")
}
