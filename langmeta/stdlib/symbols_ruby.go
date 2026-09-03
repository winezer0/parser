package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsRuby = []Function{
	{Language: basetypes.LanguageRuby, PackagePath: "Marshal", Name: "load", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "YAML", Name: "load", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "YAML", Name: "safe_load", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "JSON", Name: "parse", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "IO", Name: "popen", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "Open3", Name: "popen3", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "Open3", Name: "popen2", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "Open3", Name: "popen2e", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "File", Name: "read", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "File", Name: "write", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "File", Name: "open", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "IO", Name: "read", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageRuby, PackagePath: "IO", Name: "write", Kind: basetypes.KindFunction},
}

var standardFactoriesRuby []Factory

var standardMethodsRuby []Method
