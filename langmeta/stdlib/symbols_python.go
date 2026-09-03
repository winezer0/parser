package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsPython = []Function{
	{Language: basetypes.LanguagePython, PackagePath: "os", Name: "system", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguagePython, PackagePath: "os", Name: "popen", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(2))},
	{Language: basetypes.LanguagePython, PackagePath: "os", Name: "execv", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
	{Language: basetypes.LanguagePython, PackagePath: "os", Name: "execve", Kind: basetypes.KindFunction, ArgCount: exactArity(3)},
	{Language: basetypes.LanguagePython, PackagePath: "builtins", Name: "eval", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguagePython, PackagePath: "builtins", Name: "exec", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", Name: "run", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", Name: "call", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", Name: "check_call", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", Name: "check_output", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)},
	{Language: basetypes.LanguagePython, PackagePath: "urllib.request", Name: "urlopen", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)},
}

var standardFactoriesPython = []Factory{
	{Function: Function{Language: basetypes.LanguagePython, PackagePath: "subprocess", Name: "Popen", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)}, ReturnType: "Popen"},
}

var standardMethodsPython = []Method{
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "communicate", Kind: basetypes.KindMethod, ArgCount: arityRange(0, exactArityPtr(2))},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "wait", Kind: basetypes.KindMethod, ArgCount: arityRange(0, exactArityPtr(1))},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "kill", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "terminate", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "poll", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "send_signal", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
}
