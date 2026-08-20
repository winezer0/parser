package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageCSharp, map[string]basetypes.NodeKind{
		// Dangerous functions (security-analysis focus).
		"Process.Start":    basetypes.KindFunction,
		"ProcessStartInfo": basetypes.KindFunction,

		// Reflection.
		"Type.GetType":      basetypes.KindFunction,
		"MethodInfo.Invoke": basetypes.KindFunction,

		// Serialization.
		"BinaryFormatter.Deserialize":   basetypes.KindFunction,
		"JsonConvert.DeserializeObject": basetypes.KindFunction,

		// File operations.
		"File.ReadAllBytes":      basetypes.KindFunction,
		"File.WriteAllBytes":     basetypes.KindFunction,
		"File.ReadAllText":       basetypes.KindFunction,
		"File.WriteAllText":      basetypes.KindFunction,
		"StreamReader.ReadToEnd": basetypes.KindFunction,

		// Database.
		"SqlCommand.ExecuteNonQuery": basetypes.KindFunction,
		"SqlConnection.Open":         basetypes.KindFunction,

		// Commonly used types.
		"String":        basetypes.KindType,
		"Int32":         basetypes.KindType,
		"Int64":         basetypes.KindType,
		"Double":        basetypes.KindType,
		"Boolean":       basetypes.KindType,
		"Object":        basetypes.KindType,
		"List":          basetypes.KindType,
		"Dictionary":    basetypes.KindType,
		"Array":         basetypes.KindType,
		"Exception":     basetypes.KindType,
		"Task":          basetypes.KindType,
		"StringBuilder": basetypes.KindType,
		"Console":       basetypes.KindType,
		"Math":          basetypes.KindType,
		"Guid":          basetypes.KindType,
		"DateTime":      basetypes.KindType,

		// Constants.
		"null":     basetypes.KindConstant,
		"true":     basetypes.KindConstant,
		"false":    basetypes.KindConstant,
		"string":   basetypes.KindType,
		"string[]": basetypes.KindType,
		"int":      basetypes.KindType,
		"bool":     basetypes.KindType,
		"void":     basetypes.KindType,
	})
}
