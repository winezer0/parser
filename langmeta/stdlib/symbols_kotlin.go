package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsKotlin []Function

var standardFactoriesKotlin = []Factory{
	{Function: Function{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", Name: "getRuntime", Kind: basetypes.KindFunction, ArgCount: exactArity(0)}, ReturnType: "Runtime"},
}

var standardMethodsKotlin = []Method{
	{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", ReceiverType: "Runtime", Name: "exec", Kind: basetypes.KindMethod, ArgCount: arityRange(1, exactArityPtr(6))},
	{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", ReceiverType: "ProcessBuilder", Name: "start", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", ReceiverType: "Process", Name: "destroy", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", ReceiverType: "Process", Name: "waitFor", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
}
