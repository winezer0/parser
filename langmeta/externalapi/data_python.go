package externalapi

import "github.com/winezer0/parser/basetypes"

var externalFunctionsPython = []Function{
	{Language: basetypes.LanguagePython, PackagePath: "requests", Name: "get", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguagePython, PackagePath: "requests", Name: "post", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguagePython, PackagePath: "requests", Name: "request", Kind: basetypes.KindFunction, ArgCount: arityRange(2, -1)},
}

var externalFactoriesPython = []Factory{}
var externalMethodsPython = []Method{}
