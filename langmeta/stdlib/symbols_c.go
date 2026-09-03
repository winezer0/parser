package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsC = []Function{
	{Language: basetypes.LanguageC, PackagePath: "stdlib.h", Name: "system", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageC, PackagePath: "stdio.h", Name: "popen", Kind: basetypes.KindFunction},
}

var standardMethodsC []Method

var standardFactoriesC []Factory
