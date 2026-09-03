package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsPHP = []Function{
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "exec", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "system", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "shell_exec", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "passthru", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(2))},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "popen", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "proc_open", Kind: basetypes.KindFunction, ArgCount: arityRange(3, exactArityPtr(6))},
}

var standardFactoriesPHP []Factory

var standardMethodsPHP []Method
