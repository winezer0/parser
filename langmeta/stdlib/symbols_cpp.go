package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsCpp = []Function{
	{Language: basetypes.LanguageCpp, PackagePath: "cstdlib", Name: "system", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageCpp, PackagePath: "cstdlib", Name: "popen", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
}

var standardMethodsCpp = []Method{
	{Language: basetypes.LanguageCpp, PackagePath: "std::string", ReceiverType: "string", Name: "c_str", Kind: basetypes.KindMethod},
}

var standardFactoriesCpp []Factory
