package langutils

import "github.com/winezer0/parser/basetypes"

var builtinTypeNames = map[string]map[string]bool{
	basetypes.LanguageGo: {
		"bool": true, "byte": true, "complex64": true, "complex128": true,
		"error": true, "float32": true, "float64": true, "int": true,
		"int8": true, "int16": true, "int32": true, "int64": true,
		"rune": true, "string": true, "uint": true, "uint8": true,
		"uint16": true, "uint32": true, "uint64": true, "uintptr": true,
		"any": true, "comparable": true, "pointer": true, "slice": true,
	},
	basetypes.LanguageC: {
		"void": true, "char": true, "short": true, "int": true, "long": true,
		"float": true, "double": true, "signed": true, "unsigned": true,
		"bool": true, "size_t": true, "ssize_t": true,
	},
	basetypes.LanguageCpp: {
		"void": true, "bool": true, "char": true, "short": true, "int": true,
		"long": true, "float": true, "double": true, "size_t": true,
		"signed": true, "unsigned": true,
		"std::string": true, "string": true,
	},
	basetypes.LanguageCSharp: {
		"string": true, "bool": true, "int": true, "long": true, "float": true,
		"double": true, "decimal": true, "void": true, "object": true,
		"String": true, "Boolean": true, "Int32": true, "Task": true,
	},
	basetypes.LanguageJava: {
		"void": true, "boolean": true, "byte": true, "char": true, "short": true,
		"int": true, "long": true, "float": true, "double": true, "String": true,
		"Object": true, "List": true, "Map": true, "Set": true, "Optional": true,
		"any": true,
	},
	basetypes.LanguageKotlin: {
		"Unit": true, "Any": true, "Nothing": true, "Boolean": true, "Byte": true,
		"Short": true, "Int": true, "Long": true, "Float": true, "Double": true,
		"Char": true, "String": true, "List": true, "Map": true, "Set": true,
	},
	basetypes.LanguagePython: {
		"str": true, "int": true, "float": true, "bool": true, "bytes": true,
		"None": true, "Any": true, "List": true, "Dict": true, "Tuple": true,
		"Set": true, "Optional": true, "any": true,
		"BaseException": true, "Exception": true, "ValueError": true,
		"TypeError": true, "KeyError": true, "IndexError": true,
		"RuntimeError": true, "OSError": true, "IOError": true, "StopIteration": true,
	},
	basetypes.LanguageRust: {
		"bool": true, "char": true, "str": true, "String": true, "usize": true,
		"isize": true, "u8": true, "u16": true, "u32": true, "u64": true,
		"i8": true, "i16": true, "i32": true, "i64": true, "f32": true,
		"f64": true, "Vec": true, "Option": true, "Result": true,
	},
	basetypes.LanguageJavaScript: {
		"string": true, "number": true, "boolean": true, "undefined": true,
		"null": true, "object": true, "Array": true, "Promise": true,
		"any": true,
	},
	basetypes.LanguageTypeScript: {
		"string": true, "number": true, "boolean": true, "void": true,
		"any": true, "unknown": true, "never": true, "undefined": true,
		"null": true, "object": true, "Array": true, "Promise": true,
		"Record": true, "Map": true, "Set": true, "Date": true,
		"Generator": true, "PropertyDescriptor": true, "Error": true,
	},
	basetypes.LanguagePHP: {
		"string": true, "int": true, "float": true, "bool": true, "array": true,
		"object": true, "mixed": true, "void": true, "null": true,
	},
}

var builtinFunctionNames = map[string]map[string]bool{
	basetypes.LanguageGo: {
		"append": true, "cap": true, "clear": true, "close": true,
		"complex": true, "copy": true, "delete": true, "imag": true,
		"len": true, "make": true, "max": true, "min": true,
		"new": true, "panic": true, "print": true, "println": true,
		"real": true, "recover": true, "string": true,
	},
	basetypes.LanguageC: {
		"printf": true, "strcmp": true, "fprintf": true, "sprintf": true,
		"snprintf": true, "strlen": true, "strcpy": true, "strncpy": true,
		"malloc": true, "free": true,
	},
	basetypes.LanguageCpp: {
		"printf": true, "strcmp": true, "strlen": true,
	},
	basetypes.LanguageCSharp: {
		"WriteLine": true,
	},
	basetypes.LanguageJava: {
		"equals": true, "println": true, "getRuntime": true,
	},
	basetypes.LanguageKotlin: {
		"println": true, "getOrElse": true, "trim": true, "uppercase": true,
	},
	basetypes.LanguagePython: {
		"list": true, "map": true, "sum": true,
	},
	basetypes.LanguageRust: {
		"args": true, "collect": true, "get": true, "map": true,
		"as_str": true, "unwrap_or": true, "to_string": true,
	},
	basetypes.LanguageJavaScript: {
		"fetch": true, "trim": true, "toUpperCase": true,
	},
	basetypes.LanguageTypeScript: {
		"fetch": true, "Date": true, "trim": true, "toUpperCase": true,
		"toISOString": true, "reduce": true, "filter": true, "map": true,
	},
	basetypes.LanguagePHP: {
		"shell_exec": true,
	},
}
