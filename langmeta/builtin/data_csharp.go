package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageCSharp, map[string]BuiltinKind{
		// Dangerous functions (security-analysis focus).
		"Process.Start":    BuiltinFunc,
		"ProcessStartInfo": BuiltinFunc,

		// Reflection.
		"Type.GetType":      BuiltinFunc,
		"MethodInfo.Invoke": BuiltinFunc,

		// Serialization.
		"BinaryFormatter.Deserialize":   BuiltinFunc,
		"JsonConvert.DeserializeObject": BuiltinFunc,

		// File operations.
		"File.ReadAllBytes":      BuiltinFunc,
		"File.WriteAllBytes":     BuiltinFunc,
		"File.ReadAllText":       BuiltinFunc,
		"File.WriteAllText":      BuiltinFunc,
		"StreamReader.ReadToEnd": BuiltinFunc,

		// Database.
		"SqlCommand.ExecuteNonQuery": BuiltinFunc,
		"SqlConnection.Open":         BuiltinFunc,

		// Commonly used types.
		"String":        BuiltinType,
		"Int32":         BuiltinType,
		"Int64":         BuiltinType,
		"Double":        BuiltinType,
		"Boolean":       BuiltinType,
		"Object":        BuiltinType,
		"List":          BuiltinType,
		"Dictionary":    BuiltinType,
		"Array":         BuiltinType,
		"Exception":     BuiltinType,
		"Task":          BuiltinType,
		"StringBuilder": BuiltinType,
		"Console":       BuiltinType,
		"Math":          BuiltinType,
		"Guid":          BuiltinType,
		"DateTime":      BuiltinType,

		// Constants.
		"null":     BuiltinConst,
		"true":     BuiltinConst,
		"false":    BuiltinConst,
		"string":   BuiltinType,
		"string[]": BuiltinType,
		"int":      BuiltinType,
		"bool":     BuiltinType,
		"void":     BuiltinType,
	})
}
