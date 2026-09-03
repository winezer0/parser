package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsRust []Function

var standardFactoriesRust = []Factory{
	{Function: Function{Language: basetypes.LanguageRust, PackagePath: "std::process", Name: "new", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)}, ReturnType: "Command"},
}

var standardMethodsRust = []Method{
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "status", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "output", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "spawn", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "kill", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "wait", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "arg", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "args", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
}
