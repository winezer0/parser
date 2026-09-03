package builtin

import "github.com/winezer0/parser/basetypes"

// languageIntrinsicFunctions identifies functions that are intrinsic to the language runtime.
var languageIntrinsicFunctions = map[string]map[string]bool{
	basetypes.LanguageGo: {
		"append": true, "cap": true, "clear": true, "close": true,
		"complex": true, "copy": true, "delete": true, "imag": true,
		"len": true, "make": true, "max": true, "min": true,
		"new": true, "panic": true, "print": true, "println": true,
		"real": true, "recover": true, "string": true,
	},
	basetypes.LanguagePython: {
		"list": true, "map": true, "sum": true,
	},
	basetypes.LanguagePHP: {
		"shell_exec": true,
	},
}

// IsLanguageIntrinsic reports whether name is intrinsic to the language runtime.
func IsLanguageIntrinsic(language, name string) bool {
	return languageIntrinsicFunctions[language][name]
}
