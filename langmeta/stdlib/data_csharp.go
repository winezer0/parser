package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageCSharp, "System", "Microsoft.", "mscorlib", "netstandard")
}
