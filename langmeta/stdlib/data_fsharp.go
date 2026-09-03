package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageFSharp, "System", "Microsoft.", "mscorlib", "netstandard")
}
