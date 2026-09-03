package externalapi

import "github.com/winezer0/parser/basetypes"

var externalFunctionsTypeScript = []Function{
	{Language: basetypes.LanguageTypeScript, PackagePath: "axios", Name: "get", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageTypeScript, PackagePath: "axios", Name: "post", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
}

var externalFactoriesTypeScript = []Factory{}
var externalMethodsTypeScript = []Method{}
