package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageJava, map[string]BuiltinKind{
		// 危险函数（安全分析重点）
		"Runtime.exec":         BuiltinFunc,
		"Runtime.getRuntime":   BuiltinFunc,
		"ProcessBuilder.start": BuiltinFunc,

		// 反射
		"Class.forName": BuiltinFunc,
		"Method.invoke": BuiltinFunc,

		// 序列化
		"ObjectInputStream.readObject": BuiltinFunc,

		// 文件
		"FileInputStream":    BuiltinFunc,
		"FileOutputStream":   BuiltinFunc,
		"Files.readAllBytes": BuiltinFunc,
		"Files.write":        BuiltinFunc,

		// 网络
		"URL.openConnection": BuiltinFunc,
		"HttpURLConnection":  BuiltinFunc,

		// 常用类型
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

		// 常量
		"null":    BuiltinConst,
		"true":    BuiltinConst,
		"false":   BuiltinConst,
		"Math.PI": BuiltinConst,
		"Math.E":  BuiltinConst,
	})
}
