package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsJavaScript = []Function{
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "exec", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "execSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(2))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "spawn", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "spawnSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "execFile", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(4))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "execFileSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "fork", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
}

var standardMethodsJavaScript []Method

var standardFactoriesJavaScript []Factory
