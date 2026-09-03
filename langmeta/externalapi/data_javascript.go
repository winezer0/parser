package externalapi

import "github.com/winezer0/parser/basetypes"

var externalFunctionsJavaScript = []Function{
	{Language: basetypes.LanguageJavaScript, PackagePath: "axios", Name: "get", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageJavaScript, PackagePath: "axios", Name: "post", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
}

var externalFactoriesJavaScript = []Factory{}
var externalMethodsJavaScript = []Method{}
