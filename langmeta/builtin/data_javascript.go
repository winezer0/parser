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

		// Builtin instance methods commonly seen on unresolved receiver calls.
		"Array.push":                BuiltinMethod,
		"Array.pop":                 BuiltinMethod,
		"Array.shift":               BuiltinMethod,
		"Array.unshift":             BuiltinMethod,
		"Array.map":                 BuiltinMethod,
		"Array.filter":              BuiltinMethod,
		"Array.reduce":              BuiltinMethod,
		"Array.forEach":             BuiltinMethod,
		"Array.concat":              BuiltinMethod,
		"Array.slice":               BuiltinMethod,
		"Array.includes":            BuiltinMethod,
		"Array.indexOf":             BuiltinMethod,
		"String.charAt":             BuiltinMethod,
		"String.split":              BuiltinMethod,
		"String.substring":          BuiltinMethod,
		"String.toLowerCase":        BuiltinMethod,
		"String.toUpperCase":        BuiltinMethod,
		"String.trim":               BuiltinMethod,
		"String.concat":             BuiltinMethod,
		"String.slice":              BuiltinMethod,
		"String.includes":           BuiltinMethod,
		"String.indexOf":            BuiltinMethod,
		"Promise.then":              BuiltinMethod,
		"Promise.catch":             BuiltinMethod,
		"Promise.finally":           BuiltinMethod,
		"Document.querySelector":    BuiltinMethod,
		"Document.querySelectorAll": BuiltinMethod,
	}

	Register(basetypes.LanguageJavaScript, jsBuiltins)
	Register(basetypes.LanguageTypeScript, jsBuiltins)
}
