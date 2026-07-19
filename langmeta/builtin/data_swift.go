package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguageSwift, map[string]BuiltinKind{
		// 内置函数
		"print":        BuiltinFunc,
		"println":      BuiltinFunc,
		"readLine":     BuiltinFunc,
		"abs":          BuiltinFunc,
		"max":          BuiltinFunc,
		"min":          BuiltinFunc,
		"stride":       BuiltinFunc,
		"swap":         BuiltinFunc,
		"assert":       BuiltinFunc,
		"precondition": BuiltinFunc,
		"fatalError":   BuiltinFunc,

		// 内置类型
		"String":     BuiltinType,
		"Int":        BuiltinType,
		"Double":     BuiltinType,
		"Float":      BuiltinType,
		"Bool":       BuiltinType,
		"Array":      BuiltinType,
		"Dictionary": BuiltinType,
		"Set":        BuiltinType,
		"Optional":   BuiltinType,
		"Any":        BuiltinType,
		"AnyObject":  BuiltinType,
		"Character":  BuiltinType,
		"Range":      BuiltinType,
		"Void":       BuiltinType,

		// 常量
		"nil":   BuiltinConst,
		"true":  BuiltinConst,
		"false": BuiltinConst,
	})
}
