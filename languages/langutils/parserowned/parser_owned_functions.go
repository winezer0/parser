package parserowned

import "github.com/winezer0/parser/basetypes"

// parserOwnedFunctionNames lists callables materialized by a parser without a source package.
var parserOwnedFunctionNames = map[string]map[string]bool{
	basetypes.LanguageC: {
		"printf": true, "strcmp": true, "fprintf": true, "sprintf": true,
		"snprintf": true, "strlen": true, "strcpy": true, "strncpy": true,
		"malloc": true, "free": true, "puts": true, "putchar": true,
	},
	basetypes.LanguageCpp: {
		"printf": true, "strcmp": true, "strlen": true,
		"puts": true, "putchar": true,
	},
	basetypes.LanguageCSharp: {
		"Write": true, "WriteLine": true,
	},
	basetypes.LanguageJava: {
		"equals": true, "print": true, "printf": true, "println": true,
		"getRuntime": true,
	},
	basetypes.LanguageKotlin: {
		"print": true, "println": true, "getOrElse": true, "trim": true,
		"uppercase": true,
	},
	basetypes.LanguageRust: {
		"args": true, "collect": true, "get": true, "map": true,
		"as_str": true, "unwrap_or": true, "to_string": true,
		"print": true, "println": true, "eprint": true, "eprintln": true,
	},
	basetypes.LanguageJavaScript: {
		"fetch": true, "trim": true, "toUpperCase": true,
	},
	basetypes.LanguageTypeScript: {
		"fetch": true, "Date": true, "trim": true, "toUpperCase": true,
		"toISOString": true, "reduce": true, "filter": true, "map": true,
	},
}

// IsParserOwnedFunction reports whether a callable is materialized without a source package.
func IsParserOwnedFunction(language, name string) bool {
	return parserOwnedFunctionNames[language][name]
}
