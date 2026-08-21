package stdlib

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestLookupStandardLibrarySymbols(t *testing.T) {
	tests := []struct {
		name       string
		lookup     func() (string, string, bool)
		wantName   string
		wantReturn string
	}{
		{name: "factory", lookup: func() (string, string, bool) {
			got, ok := LookupFactoryReturn(basetypes.LanguageGo, "database/sql", "Open")
			return got.Name, got.ReturnType, ok
		}, wantName: "Open", wantReturn: "DB"},
		{name: "receiver method", lookup: func() (string, string, bool) {
			got, ok := LookupReceiverMethod(basetypes.LanguageGo, "net/http", "ResponseWriter", "Write")
			return got.Name, "", ok
		}, wantName: "Write"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, returnType, ok := tt.lookup()
			if !ok || name != tt.wantName || returnType != tt.wantReturn {
				t.Fatalf("lookup = %q, %q, %v", name, returnType, ok)
			}
		})
	}
}

func TestLookupStandardLibrarySymbolsRequiresExactIdentity(t *testing.T) {
	if _, ok := LookupReceiverMethod(basetypes.LanguageGo, "example.com/net/http", "ResponseWriter", "Write"); ok {
		t.Fatal("unrelated package matched standard-library API")
	}
	if _, ok := LookupReceiverMethod(basetypes.LanguageGo, "net/http", "OtherWriter", "Write"); ok {
		t.Fatal("unrelated receiver matched standard-library API")
	}
}

func TestLookupStandardLibraryExecutionAPI(t *testing.T) {
	function, ok := LookupFunction(basetypes.LanguageGo, "os/exec", "Command")
	if !ok || function.Name != "Command" {
		t.Fatalf("function = %#v, %v", function, ok)
	}
	method, ok := LookupReceiverMethod(basetypes.LanguageGo, "os/exec", "Cmd", "CombinedOutput")
	if !ok || method.Name != "CombinedOutput" {
		t.Fatalf("method = %#v, %v", method, ok)
	}
	if function, ok := LookupFunction(basetypes.LanguageGo, "database/sql", "Open"); !ok || function.ArgCount == nil || !function.ArgCount.Contains(2) {
		t.Fatalf("factory function lookup = %#v, %v", function, ok)
	}
}

func TestStandardLibraryCallableArity(t *testing.T) {
	command, ok := LookupFunction(basetypes.LanguageGo, "os/exec", "Command")
	if !ok || command.ArgCount == nil || !command.ArgCount.Contains(1) || !command.ArgCount.Contains(4) {
		t.Fatalf("Command arity = %#v, want 1..*", command.ArgCount)
	}
	if command.ArgCount.Contains(0) {
		t.Fatal("Command must require a command name")
	}
	write, ok := LookupReceiverMethod(basetypes.LanguageGo, "net/http", "ResponseWriter", "Write")
	if !ok || write.ArgCount == nil || !write.ArgCount.IsExact() || !write.ArgCount.Contains(1) {
		t.Fatalf("ResponseWriter.Write arity = %#v, want 1", write.ArgCount)
	}
}

func TestStandardLibraryCatalogCoversFactoryAndSecurityMethods(t *testing.T) {
	factory, ok := LookupFactoryReturn(basetypes.LanguageGo, "database/sql", "OpenDB")
	if !ok || factory.ReturnType != "DB" || factory.ArgCount == nil || !factory.ArgCount.IsExact() || !factory.ArgCount.Contains(1) {
		t.Fatalf("OpenDB factory = %#v, %v", factory, ok)
	}

	tests := []struct {
		packagePath string
		receiver    string
		name        string
		argCount    int
		wantExact   bool
	}{
		{packagePath: "database/sql", receiver: "DB", name: "ExecContext", argCount: 2},
		{packagePath: "database/sql", receiver: "DB", name: "Prepare", argCount: 1, wantExact: true},
		{packagePath: "os/exec", receiver: "Cmd", name: "Wait", argCount: 0, wantExact: true},
		{packagePath: "net/http", receiver: "Client", name: "PostForm", argCount: 2, wantExact: true},
	}
	for _, tt := range tests {
		t.Run(tt.packagePath+"/"+tt.receiver+"."+tt.name, func(t *testing.T) {
			method, ok := LookupReceiverMethod(basetypes.LanguageGo, tt.packagePath, tt.receiver, tt.name)
			if !ok || method.ArgCount == nil || !method.ArgCount.Contains(tt.argCount) {
				t.Fatalf("method = %#v, %v", method, ok)
			}
			if tt.wantExact != method.ArgCount.IsExact() {
				t.Fatalf("method arity = %#v, exact=%v, want exact=%v", method.ArgCount, method.ArgCount.IsExact(), tt.wantExact)
			}
		})
	}
}
