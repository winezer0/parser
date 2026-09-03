package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageScala, "java.", "javax.", "jakarta.", "jdk.", "sun.", "com.sun.")
}
