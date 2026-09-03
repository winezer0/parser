package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageJava, "java.", "javax.", "jakarta.", "jdk.", "sun.", "com.sun.")
}
