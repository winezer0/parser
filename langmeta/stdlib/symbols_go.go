package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctions = []Function{
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", Name: "Command", Kind: basetypes.KindFunction, ArgCount: arityRange(1, nil)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", Name: "CommandContext", Kind: basetypes.KindFunction, ArgCount: arityRange(2, nil)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", Name: "LookPath", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "os", Name: "Create", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "os", Name: "Mkdir", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "os", Name: "MkdirAll", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "os", Name: "Open", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "os", Name: "Remove", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "os", Name: "StartProcess", Kind: basetypes.KindFunction, ArgCount: exactArity(3)},
	{Language: basetypes.LanguageGo, PackagePath: "path", Name: "Dir", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "io", Name: "Copy", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "syscall", Name: "Exec", Kind: basetypes.KindFunction, ArgCount: exactArity(3)},
	{Language: basetypes.LanguageGo, PackagePath: "net", Name: "Dial", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "net", Name: "DialTimeout", Kind: basetypes.KindFunction, ArgCount: exactArity(3)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", Name: "Get", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", Name: "Post", Kind: basetypes.KindFunction, ArgCount: exactArity(3)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", Name: "Head", Kind: basetypes.KindFunction, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", Name: "NewRequest", Kind: basetypes.KindFunction, ArgCount: exactArity(3)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", Name: "NewRequestWithContext", Kind: basetypes.KindFunction, ArgCount: exactArity(4)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", Name: "NewServeMux", Kind: basetypes.KindFunction, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", Name: "ListenAndServe", Kind: basetypes.KindFunction, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", Name: "ListenAndServeTLS", Kind: basetypes.KindFunction, ArgCount: exactArity(4)},
}

var standardFactories = []Factory{
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "database/sql", Name: "Open", Kind: basetypes.KindFunction, ArgCount: exactArity(2)}, ReturnType: "DB"},
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "database/sql", Name: "OpenDB", Kind: basetypes.KindFunction, ArgCount: exactArity(1)}, ReturnType: "DB"},
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "html/template", Name: "New", Kind: basetypes.KindFunction, ArgCount: exactArity(1)}, ReturnType: "Template"},
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "text/template", Name: "New", Kind: basetypes.KindFunction, ArgCount: exactArity(1)}, ReturnType: "Template"},
}

var standardMethods = []Method{
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", ReceiverType: "Cmd", Name: "Run", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", ReceiverType: "Cmd", Name: "Output", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", ReceiverType: "Cmd", Name: "CombinedOutput", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", ReceiverType: "Cmd", Name: "Start", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", ReceiverType: "Cmd", Name: "Wait", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", ReceiverType: "Cmd", Name: "StdinPipe", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", ReceiverType: "Cmd", Name: "StdoutPipe", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "os/exec", ReceiverType: "Cmd", Name: "StderrPipe", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "Query", Kind: basetypes.KindMethod, ArgCount: arityRange(1, nil)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "QueryContext", Kind: basetypes.KindMethod, ArgCount: arityRange(2, nil)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "QueryRow", Kind: basetypes.KindMethod, ArgCount: arityRange(1, nil)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "QueryRowContext", Kind: basetypes.KindMethod, ArgCount: arityRange(2, nil)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "Exec", Kind: basetypes.KindMethod, ArgCount: arityRange(1, nil)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "ExecContext", Kind: basetypes.KindMethod, ArgCount: arityRange(2, nil)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "Prepare", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "PrepareContext", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "Begin", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "BeginTx", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "Ping", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "PingContext", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "database/sql", ReceiverType: "DB", Name: "Close", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "html/template", ReceiverType: "Template", Name: "Parse", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "html/template", ReceiverType: "Template", Name: "Execute", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "text/template", ReceiverType: "Template", Name: "Parse", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "text/template", ReceiverType: "Template", Name: "Execute", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Client", Name: "Get", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Client", Name: "Post", Kind: basetypes.KindMethod, ArgCount: exactArity(3)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Client", Name: "Head", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Client", Name: "Do", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Client", Name: "PostForm", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Client", Name: "CloseIdleConnections", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "ResponseWriter", Name: "Header", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "ResponseWriter", Name: "Write", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"[]byte"}},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "ResponseWriter", Name: "WriteHeader", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Header", Name: "Set", Kind: basetypes.KindMethod, ArgCount: exactArity(2), ParamTypes: []string{"string", "string"}},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "ServeMux", Name: "Handle", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "ServeMux", Name: "HandleFunc", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Request", Name: "FormValue", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Request", Name: "PostFormValue", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Request", Name: "PathValue", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Request", Name: "ParseForm", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Request", Name: "ParseMultipartForm", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Request", Name: "Cookie", Kind: basetypes.KindMethod, ArgCount: exactArity(1)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Request", Name: "BasicAuth", Kind: basetypes.KindMethod, ArgCount: exactArity(0)},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Header", Name: "Add", Kind: basetypes.KindMethod, ArgCount: exactArity(2), ParamTypes: []string{"string", "string"}},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Header", Name: "Del", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"string"}},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Header", Name: "Get", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"string"}},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Header", Name: "Values", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"string"}},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Header", Name: "Write", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"io.Writer"}},
	{Language: basetypes.LanguageGo, PackagePath: "net/http", ReceiverType: "Header", Name: "WriteSubset", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "bytes", ReceiverType: "Buffer", Name: "Write", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"[]byte"}},
	{Language: basetypes.LanguageGo, PackagePath: "bytes", ReceiverType: "Buffer", Name: "WriteByte", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"byte"}},
	{Language: basetypes.LanguageGo, PackagePath: "bytes", ReceiverType: "Buffer", Name: "WriteRune", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"rune"}},
	{Language: basetypes.LanguageGo, PackagePath: "bytes", ReceiverType: "Buffer", Name: "WriteString", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"string"}},
	{Language: basetypes.LanguageGo, PackagePath: "bufio", ReceiverType: "Writer", Name: "Write", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"[]byte"}},
	{Language: basetypes.LanguageGo, PackagePath: "bufio", ReceiverType: "Writer", Name: "WriteByte", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"byte"}},
	{Language: basetypes.LanguageGo, PackagePath: "bufio", ReceiverType: "Writer", Name: "WriteRune", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"rune"}},
	{Language: basetypes.LanguageGo, PackagePath: "bufio", ReceiverType: "Writer", Name: "WriteString", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"string"}},
	{Language: basetypes.LanguageGo, PackagePath: "os", ReceiverType: "File", Name: "Write", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"[]byte"}},
	{Language: basetypes.LanguageGo, PackagePath: "os", ReceiverType: "File", Name: "WriteAt", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "os", ReceiverType: "File", Name: "WriteString", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"string"}},
	{Language: basetypes.LanguageGo, PackagePath: "strings", ReceiverType: "Builder", Name: "Write", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"[]byte"}},
	{Language: basetypes.LanguageGo, PackagePath: "strings", ReceiverType: "Builder", Name: "WriteByte", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"byte"}},
	{Language: basetypes.LanguageGo, PackagePath: "strings", ReceiverType: "Builder", Name: "WriteRune", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"rune"}},
	{Language: basetypes.LanguageGo, PackagePath: "strings", ReceiverType: "Builder", Name: "WriteString", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"string"}},
	{Language: basetypes.LanguageGo, PackagePath: "io", ReceiverType: "PipeWriter", Name: "Write", Kind: basetypes.KindMethod, ArgCount: exactArity(1), ParamTypes: []string{"[]byte"}},
}

func exactArity(count int) *basetypes.ArityRange {
	return basetypes.ArityPtr(basetypes.ExactArity(count))
}

func arityRange(min int, max *int) *basetypes.ArityRange {
	rangeValue, err := basetypes.NewArityRange(min, max)
	if err != nil {
		panic(err)
	}
	return basetypes.ArityPtr(rangeValue)
}
