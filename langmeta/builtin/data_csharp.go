package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageCSharp, map[string]BuiltinKind{
		// 危险函数（安全分析重点）
		"Process.Start":    BuiltinFunc,
		"ProcessStartInfo": BuiltinFunc,

		// 反射
		"Type.GetType":      BuiltinFunc,
		"MethodInfo.Invoke": BuiltinFunc,

		// 序列化
		"BinaryFormatter.Deserialize":   BuiltinFunc,
		"JsonConvert.DeserializeObject": BuiltinFunc,

		// 文件
		"File.ReadAllBytes":      BuiltinFunc,
		"File.WriteAllBytes":     BuiltinFunc,
		"File.ReadAllText":       BuiltinFunc,
		"File.WriteAllText":      BuiltinFunc,
		"StreamReader.ReadToEnd": BuiltinFunc,

		// 数据库
		"SqlCommand.ExecuteNonQuery": BuiltinFunc,
		"SqlConnection.Open":         BuiltinFunc,

		// 常用类型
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

		// 常量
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
