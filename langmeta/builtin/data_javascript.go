package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	// JavaScript builtins
	jsBuiltins := map[string]basetypes.NodeKind{
		// Global functions
		"eval":                   basetypes.KindFunction,
		"execSync":               basetypes.KindFunction,
		"child_process.execSync": basetypes.KindFunction,
		"isFinite":               basetypes.KindFunction,
		"isNaN":                  basetypes.KindFunction,
		"parseFloat":             basetypes.KindFunction,
		"parseInt":               basetypes.KindFunction,
		"decodeURI":              basetypes.KindFunction,
		"decodeURIComponent":     basetypes.KindFunction,
		"encodeURI":              basetypes.KindFunction,
		"encodeURIComponent":     basetypes.KindFunction,

		// Global objects
		"Array":    basetypes.KindType,
		"Boolean":  basetypes.KindType,
		"Date":     basetypes.KindType,
		"Error":    basetypes.KindType,
		"Function": basetypes.KindType,
		"JSON":     basetypes.KindType,
		"Map":      basetypes.KindType,
		"Number":   basetypes.KindType,
		"Object":   basetypes.KindType,
		"Promise":  basetypes.KindType,
		"Proxy":    basetypes.KindType,
		"RegExp":   basetypes.KindType,
		"Set":      basetypes.KindType,
		"String":   basetypes.KindType,
		"Symbol":   basetypes.KindType,
		"WeakMap":  basetypes.KindType,
		"WeakSet":  basetypes.KindType,

		// Primitive aliases
		"string":  basetypes.KindType,
		"number":  basetypes.KindType,
		"boolean": basetypes.KindType,
		"void":    basetypes.KindType,
		"any":     basetypes.KindType,

		// Global constants
		"undefined":  basetypes.KindConstant,
		"NaN":        basetypes.KindConstant,
		"Infinity":   basetypes.KindConstant,
		"globalThis": basetypes.KindConstant,

		// Builtin instance methods commonly seen on unresolved receiver calls.
		"Array.push":                basetypes.KindMethod,
		"Array.pop":                 basetypes.KindMethod,
		"Array.shift":               basetypes.KindMethod,
		"Array.unshift":             basetypes.KindMethod,
		"Array.map":                 basetypes.KindMethod,
		"Array.filter":              basetypes.KindMethod,
		"Array.reduce":              basetypes.KindMethod,
		"Array.forEach":             basetypes.KindMethod,
		"Array.concat":              basetypes.KindMethod,
		"Array.slice":               basetypes.KindMethod,
		"Array.includes":            basetypes.KindMethod,
		"Array.indexOf":             basetypes.KindMethod,
		"String.charAt":             basetypes.KindMethod,
		"String.split":              basetypes.KindMethod,
		"String.substring":          basetypes.KindMethod,
		"String.toLowerCase":        basetypes.KindMethod,
		"String.toUpperCase":        basetypes.KindMethod,
		"String.trim":               basetypes.KindMethod,
		"String.concat":             basetypes.KindMethod,
		"String.slice":              basetypes.KindMethod,
		"String.includes":           basetypes.KindMethod,
		"String.indexOf":            basetypes.KindMethod,
		"Promise.then":              basetypes.KindMethod,
		"Promise.catch":             basetypes.KindMethod,
		"Promise.finally":           basetypes.KindMethod,
		"Document.querySelector":    basetypes.KindMethod,
		"Document.querySelectorAll": basetypes.KindMethod,
	}

	Register(basetypes.LanguageJavaScript, jsBuiltins)
	Register(basetypes.LanguageTypeScript, jsBuiltins)
}
