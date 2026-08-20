package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageJava, map[string]basetypes.NodeKind{
		// Dangerous functions (security-analysis focus).
		"Runtime.exec":         basetypes.KindFunction,
		"Runtime.getRuntime":   basetypes.KindFunction,
		"String.equals":        basetypes.KindFunction,
		"*.equals":             basetypes.KindMethod,
		"string":               basetypes.KindType,
		"void":                 basetypes.KindType,
		"int":                  basetypes.KindType,
		"boolean":              basetypes.KindType,
		"ProcessBuilder.start": basetypes.KindFunction,

		// Reflection.
		"Class.forName": basetypes.KindFunction,
		"Method.invoke": basetypes.KindFunction,

		// Serialization.
		"ObjectInputStream.readObject": basetypes.KindFunction,

		// File operations.
		"FileInputStream":    basetypes.KindFunction,
		"FileOutputStream":   basetypes.KindFunction,
		"Files.readAllBytes": basetypes.KindFunction,
		"Files.write":        basetypes.KindFunction,

		// Networking.
		"URL.openConnection": basetypes.KindFunction,
		"HttpURLConnection":  basetypes.KindFunction,

		// Commonly used types.
		"String":    basetypes.KindType,
		"Integer":   basetypes.KindType,
		"Long":      basetypes.KindType,
		"Double":    basetypes.KindType,
		"Boolean":   basetypes.KindType,
		"List":      basetypes.KindType,
		"Map":       basetypes.KindType,
		"Set":       basetypes.KindType,
		"ArrayList": basetypes.KindType,
		"HashMap":   basetypes.KindType,
		"HashSet":   basetypes.KindType,
		"Object":    basetypes.KindType,
		"Exception": basetypes.KindType,
		"Throwable": basetypes.KindType,
		"Thread":    basetypes.KindType,
		"System":    basetypes.KindType,

		// Constants.
		"null":    basetypes.KindConstant,
		"true":    basetypes.KindConstant,
		"false":   basetypes.KindConstant,
		"Math.PI": basetypes.KindConstant,
		"Math.E":  basetypes.KindConstant,
	})
}
