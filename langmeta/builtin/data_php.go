package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	Register(basetypes.LanguagePHP, map[string]BuiltinKind{
		// 危险函数（安全分析重点）
		"exec":         BuiltinFunc,
		"system":       BuiltinFunc,
		"passthru":     BuiltinFunc,
		"shell_exec":   BuiltinFunc,
		"proc_open":    BuiltinFunc,
		"popen":        BuiltinFunc,
		"pcntl_exec":   BuiltinFunc,
		"eval":         BuiltinFunc,
		"assert":       BuiltinFunc,
		"unserialize":  BuiltinFunc,
		"include":      BuiltinFunc,
		"include_once": BuiltinFunc,
		"require":      BuiltinFunc,
		"require_once": BuiltinFunc,

		// 文件操作
		"file_get_contents": BuiltinFunc,
		"file_put_contents": BuiltinFunc,
		"fopen":             BuiltinFunc,
		"fread":             BuiltinFunc,
		"fwrite":            BuiltinFunc,
		"fclose":            BuiltinFunc,
		"file":              BuiltinFunc,

		// 数据库
		"mysqli_query":   BuiltinFunc,
		"mysqli_connect": BuiltinFunc,
		"PDO::query":     BuiltinFunc,
		"PDO::exec":      BuiltinFunc,

		// 网络
		"curl_exec":              BuiltinFunc,
		"curl_init":              BuiltinFunc,
		"file_get_contents_http": BuiltinFunc,

		// 常用函数
		"strlen":           BuiltinFunc,
		"substr":           BuiltinFunc,
		"str_replace":      BuiltinFunc,
		"preg_match":       BuiltinFunc,
		"preg_replace":     BuiltinFunc,
		"json_encode":      BuiltinFunc,
		"json_decode":      BuiltinFunc,
		"array_push":       BuiltinFunc,
		"array_merge":      BuiltinFunc,
		"isset":            BuiltinFunc,
		"empty":            BuiltinFunc,
		"in_array":         BuiltinFunc,
		"array_key_exists": BuiltinFunc,

		// 类型
		"stdClass":  BuiltinType,
		"DateTime":  BuiltinType,
		"Exception": BuiltinType,
		"PDO":       BuiltinType,
		"mysqli":    BuiltinType,

		// 常量
		"null":        BuiltinConst,
		"true":        BuiltinConst,
		"false":       BuiltinConst,
		"PHP_INT_MAX": BuiltinConst,
		"PHP_EOL":     BuiltinConst,
		"string":      BuiltinType,
		"int":         BuiltinType,
		"bool":        BuiltinType,
		"void":        BuiltinType,
	})
}
