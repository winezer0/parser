package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsAdditional = []Function{
	{Language: basetypes.LanguageCpp, PackagePath: "cstdlib", Name: "system", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageCpp, PackagePath: "cstdlib", Name: "popen", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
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
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "exec", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "execSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(2))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "spawn", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "spawnSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "execFile", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(4))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "execFileSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageJavaScript, PackagePath: "child_process", Name: "fork", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageTypeScript, PackagePath: "child_process", Name: "exec", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageTypeScript, PackagePath: "child_process", Name: "execSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(2))},
	{Language: basetypes.LanguageTypeScript, PackagePath: "child_process", Name: "spawn", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageTypeScript, PackagePath: "child_process", Name: "spawnSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageTypeScript, PackagePath: "child_process", Name: "execFile", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(4))},
	{Language: basetypes.LanguageTypeScript, PackagePath: "child_process", Name: "execFileSync", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguageTypeScript, PackagePath: "child_process", Name: "fork", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "exec", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(3))},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "system", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "shell_exec", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "passthru", Kind: basetypes.KindFunction, ArgCount: arityRange(1, exactArityPtr(2))},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "popen", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
	{Language: basetypes.LanguagePHP, PackagePath: "builtins", Name: "proc_open", Kind: basetypes.KindFunction, ArgCount: arityRange(3, exactArityPtr(6))},
}

var standardMethodsAdditional = []Method{
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "communicate", Kind: basetypes.KindMethod, ArgCount: arityRange(0, exactArityPtr(2))},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "wait", Kind: basetypes.KindMethod, ArgCount: arityRange(0, exactArityPtr(1))},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "kill", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "terminate", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "poll", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguagePython, PackagePath: "subprocess", ReceiverType: "Popen", Name: "send_signal", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "Runtime", Name: "exec", Kind: basetypes.KindMethod, ArgCount: arityRange(1, exactArityPtr(6))},
	{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", ReceiverType: "Runtime", Name: "exec", Kind: basetypes.KindMethod, ArgCount: arityRange(1, exactArityPtr(6))},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "ProcessBuilder", Name: "start", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", ReceiverType: "ProcessBuilder", Name: "start", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "Process", Name: "destroy", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageJava, PackagePath: "java.lang", ReceiverType: "Process", Name: "waitFor", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", ReceiverType: "Process", Name: "destroy", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", ReceiverType: "Process", Name: "waitFor", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "status", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "output", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "spawn", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "kill", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "wait", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "arg", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageRust, PackagePath: "std::process", ReceiverType: "Command", Name: "args", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
}

var standardFactoriesAdditional = []Factory{
	{Function: Function{Language: basetypes.LanguagePython, PackagePath: "subprocess", Name: "Popen", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)}, ReturnType: "Popen"},
	{Function: Function{Language: basetypes.LanguageJava, PackagePath: "java.lang", Name: "getRuntime", Kind: basetypes.KindFunction, ArgCount: exactArity(0)}, ReturnType: "Runtime"},
	{Function: Function{Language: basetypes.LanguageKotlin, PackagePath: "java.lang", Name: "getRuntime", Kind: basetypes.KindFunction, ArgCount: exactArity(0)}, ReturnType: "Runtime"},
	{Function: Function{Language: basetypes.LanguageRust, PackagePath: "std::process", Name: "new", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)}, ReturnType: "Command"},
}

func exactArityPtr(count int) *int { return intPtr(count) }

func intPtr(value int) *int { return &value }
