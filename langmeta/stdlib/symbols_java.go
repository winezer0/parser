package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsJava = []Function{
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", Name: "Class.forName", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", Name: "Method.invoke", Kind: basetypes.KindFunction},
	{Language: basetypes.LanguageJava, PackagePath: "java.io", Name: "ObjectInputStream.readObject", Kind: basetypes.KindFunction},
}

var standardFactoriesJava = []Factory{
	{Function: Function{Language: basetypes.LanguageJava, PackagePath: "java.lang", Name: "getRuntime", Kind: basetypes.KindFunction, ArgCount: exactArity(0)}, ReturnType: "Runtime"},
}

var standardMethodsJava = []Method{
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "Runtime", Name: "exec", Kind: basetypes.KindMethod, ArgCount: arityRange(1, exactArityPtr(6))},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "ProcessBuilder", Name: "start", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "Process", Name: "destroy", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "Process", Name: "waitFor", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "Class", Name: "forName", Kind: basetypes.KindMethod},
}
