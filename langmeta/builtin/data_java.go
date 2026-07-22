package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageJava, map[string]BuiltinKind{
		// Dangerous functions (security-analysis focus).
		"Runtime.exec":         BuiltinFunc,
		"Runtime.getRuntime":   BuiltinFunc,
		"String.equals":        BuiltinFunc,
		"*.equals":             BuiltinMethod,
		"string":               BuiltinType,
		"void":                 BuiltinType,
		"int":                  BuiltinType,
		"boolean":              BuiltinType,
		"ProcessBuilder.start": BuiltinFunc,

		// Reflection.
		"Class.forName": BuiltinFunc,
		"Method.invoke": BuiltinFunc,

		// Serialization.
		"ObjectInputStream.readObject": BuiltinFunc,

		// File operations.
		"FileInputStream":    BuiltinFunc,
		"FileOutputStream":   BuiltinFunc,
		"Files.readAllBytes": BuiltinFunc,
		"Files.write":        BuiltinFunc,

		// Networking.
		"URL.openConnection": BuiltinFunc,
		"HttpURLConnection":  BuiltinFunc,

		// Commonly used types.
		"String":    BuiltinType,
		"Integer":   BuiltinType,
		"Long":      BuiltinType,
		"Double":    BuiltinType,
		"Boolean":   BuiltinType,
		"List":      BuiltinType,
		"Map":       BuiltinType,
		"Set":       BuiltinType,
		"ArrayList": BuiltinType,
		"HashMap":   BuiltinType,
		"HashSet":   BuiltinType,
		"Object":    BuiltinType,
		"Exception": BuiltinType,
		"Throwable": BuiltinType,
		"Thread":    BuiltinType,
		"System":    BuiltinType,

		// Constants.
		"null":    BuiltinConst,
		"true":    BuiltinConst,
		"false":   BuiltinConst,
		"Math.PI": BuiltinConst,
		"Math.E":  BuiltinConst,
	})
}
