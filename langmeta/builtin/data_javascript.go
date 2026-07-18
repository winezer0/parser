package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	// JavaScript builtins
	jsBuiltins := map[string]BuiltinKind{
		// Global functions
		"eval":                   BuiltinFunc,
		"execSync":               BuiltinFunc,
		"child_process.execSync": BuiltinFunc,
		"isFinite":               BuiltinFunc,
		"isNaN":                  BuiltinFunc,
		"parseFloat":             BuiltinFunc,
		"parseInt":               BuiltinFunc,
		"decodeURI":              BuiltinFunc,
		"decodeURIComponent":     BuiltinFunc,
		"encodeURI":              BuiltinFunc,
		"encodeURIComponent":     BuiltinFunc,

		// Global objects
		"Array":    BuiltinType,
		"Boolean":  BuiltinType,
		"Date":     BuiltinType,
		"Error":    BuiltinType,
		"Function": BuiltinType,
		"JSON":     BuiltinType,
		"Map":      BuiltinType,
		"Number":   BuiltinType,
		"Object":   BuiltinType,
		"Promise":  BuiltinType,
		"Proxy":    BuiltinType,
		"RegExp":   BuiltinType,
		"Set":      BuiltinType,
		"String":   BuiltinType,
		"Symbol":   BuiltinType,
		"WeakMap":  BuiltinType,
		"WeakSet":  BuiltinType,

		// Primitive aliases
		"string":  BuiltinType,
		"number":  BuiltinType,
		"boolean": BuiltinType,
		"void":    BuiltinType,
		"any":     BuiltinType,

		// Global constants
		"undefined":  BuiltinConst,
		"NaN":        BuiltinConst,
		"Infinity":   BuiltinConst,
		"globalThis": BuiltinConst,
	}

	Register(basetypes.LanguageJavaScript, jsBuiltins)
	Register(basetypes.LanguageTypeScript, jsBuiltins)
}
