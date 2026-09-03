package builtin

import "github.com/winezer0/parser/basetypes"

func init() {
	entries := map[string]basetypes.NodeKind{
		// Dangerous functions (security-analysis focus).
		"exec":         basetypes.KindFunction,
		"system":       basetypes.KindFunction,
		"passthru":     basetypes.KindFunction,
		"shell_exec":   basetypes.KindFunction,
		"proc_open":    basetypes.KindFunction,
		"popen":        basetypes.KindFunction,
		"pcntl_exec":   basetypes.KindFunction,
		"eval":         basetypes.KindFunction,
		"assert":       basetypes.KindFunction,
		"unserialize":  basetypes.KindFunction,
		"include":      basetypes.KindFunction,
		"include_once": basetypes.KindFunction,
		"require":      basetypes.KindFunction,
		"require_once": basetypes.KindFunction,

		// File operations.
		"file_get_contents": basetypes.KindFunction,
		"file_put_contents": basetypes.KindFunction,
		"fopen":             basetypes.KindFunction,
		"fread":             basetypes.KindFunction,
		"fwrite":            basetypes.KindFunction,
		"fclose":            basetypes.KindFunction,
		"file":              basetypes.KindFunction,

		// Database.
		"mysqli_query":   basetypes.KindFunction,
		"mysqli_connect": basetypes.KindFunction,
		"PDO::query":     basetypes.KindFunction,
		"PDO::exec":      basetypes.KindFunction,

		// Networking.
		"curl_exec":              basetypes.KindFunction,
		"curl_init":              basetypes.KindFunction,
		"file_get_contents_http": basetypes.KindFunction,

		// Common functions.
		"strlen":           basetypes.KindFunction,
		"substr":           basetypes.KindFunction,
		"str_replace":      basetypes.KindFunction,
		"preg_match":       basetypes.KindFunction,
		"preg_replace":     basetypes.KindFunction,
		"json_encode":      basetypes.KindFunction,
		"json_decode":      basetypes.KindFunction,
		"array_push":       basetypes.KindFunction,
		"array_merge":      basetypes.KindFunction,
		"isset":            basetypes.KindFunction,
		"empty":            basetypes.KindFunction,
		"in_array":         basetypes.KindFunction,
		"array_key_exists": basetypes.KindFunction,
		"var_dump":         basetypes.KindFunction,
		"print_r":          basetypes.KindFunction,

		// Types.
		"stdClass":  basetypes.KindType,
		"DateTime":  basetypes.KindType,
		"Exception": basetypes.KindType,
		"PDO":       basetypes.KindType,
		"mysqli":    basetypes.KindType,

		// Constants.
		"null":        basetypes.KindConstant,
		"true":        basetypes.KindConstant,
		"false":       basetypes.KindConstant,
		"PHP_INT_MAX": basetypes.KindConstant,
		"PHP_EOL":     basetypes.KindConstant,
		"string":      basetypes.KindType,
		"int":         basetypes.KindType,
		"bool":        basetypes.KindType,
		"void":        basetypes.KindType,
	}
	Register(basetypes.LanguagePHP, entries)
}
