package stdlib

import (
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta"
	"github.com/winezer0/parser/langmeta/internal/catalog"
	"github.com/winezer0/parser/langmeta/internal/metaconfig"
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
			return got.Name, langmeta.ReturnTypeAt(got.ReturnTypes, 0), ok
		}, wantName: "Open", wantReturn: "*database/sql.DB"},
		{name: "receiver method", lookup: func() (string, string, bool) {
			got, ok := LookupReceiverMethod(basetypes.LanguageGo, "net/http", "ResponseWriter", "Write")
			return got.Name, "", ok
		}, wantName: "Write"},
		{name: "Go context error", lookup: func() (string, string, bool) {
			got, ok := LookupReceiverMethod(basetypes.LanguageGo, "context", "Context", "Err")
			return got.Name, langmeta.ReturnTypeAt(got.ReturnTypes, 0), ok
		}, wantName: "Err", wantReturn: "error"},
		{name: "Java list size", lookup: func() (string, string, bool) {
			got, ok := LookupReceiverMethod(basetypes.LanguageJava, "java.util", "List", "size")
			return got.Name, langmeta.ReturnTypeAt(got.ReturnTypes, 0), ok
		}, wantName: "size", wantReturn: "int"},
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

func TestGoCommonCallableCatalog(t *testing.T) {
	tests := []struct {
		packagePath string
		name        string
	}{
		{packagePath: "log", name: "Println"},
		{packagePath: "path/filepath", name: "Join"},
		{packagePath: "io/ioutil", name: "ReadFile"},
		{packagePath: "strings", name: "Contains"},
	}
	for _, test := range tests {
		t.Run(test.packagePath+"/"+test.name, func(t *testing.T) {
			if _, ok := LookupFunction(basetypes.LanguageGo, test.packagePath, test.name); !ok {
				t.Fatalf("missing Go stdlib function %s.%s", test.packagePath, test.name)
			}
		})
	}
	if factory, ok := LookupFactoryReturn(basetypes.LanguageGo, "compress/gzip", "NewReader"); !ok || langmeta.ReturnTypeAt(factory.ReturnTypes, 0) != "*compress/gzip.Reader" {
		t.Fatalf("gzip.NewReader factory = %#v, %v", factory, ok)
	}
}

func TestGoSprintfModelsArgumentContentInReturn(t *testing.T) {
	function, ok := LookupFunction(basetypes.LanguageGo, "fmt", "Sprintf")
	if !ok || function.ContentModel == nil {
		t.Fatalf("fmt.Sprintf content model = %#v, %v", function.ContentModel, ok)
	}
	model := function.ContentModel
	if model.ID != "go.fmt.Sprintf" || len(model.CompleteReturns) != 1 || model.CompleteReturns[0] != 0 || len(model.Effects) != 1 {
		t.Fatalf("fmt.Sprintf content model = %#v", model)
	}
	effect := model.Effects[0]
	if effect.From.Kind != basetypes.ContentPortArgument || !effect.From.AllArguments || effect.To.Kind != basetypes.ContentPortReturn || effect.To.Position != 0 {
		t.Fatalf("fmt.Sprintf content effect = %#v", effect)
	}
}

func TestGoQualifiedGlobalCatalog(t *testing.T) {
	tests := []struct {
		packagePath string
		name        string
		kind        basetypes.NodeKind
	}{
		{packagePath: "syscall", name: "SIGINT", kind: basetypes.KindConstant},
		{packagePath: "os", name: "ModePerm", kind: basetypes.KindConstant},
		{packagePath: "os", name: "O_CREATE", kind: basetypes.KindConstant},
		{packagePath: "os", name: "O_RDWR", kind: basetypes.KindConstant},
		{packagePath: "archive/tar", name: "TypeDir", kind: basetypes.KindConstant},
		{packagePath: "io", name: "EOF", kind: basetypes.KindVariable},
		{packagePath: "net/http", name: "DefaultTransport", kind: basetypes.KindVariable},
		{packagePath: "net/http", name: "ErrUseLastResponse", kind: basetypes.KindVariable},
	}
	for _, test := range tests {
		t.Run(test.packagePath+"/"+test.name, func(t *testing.T) {
			global, ok := LookupGlobal(basetypes.LanguageGo, test.packagePath, test.name)
			if !ok || global.Kind != test.kind {
				t.Fatalf("global = %#v, %v", global, ok)
			}
		})
	}
}

// TestGoQualifiedConstantCatalog preserves constant kinds and exact package identities.
func TestGoQualifiedConstantCatalog(t *testing.T) {
	for _, test := range []struct{ packagePath, name string }{
		{"time", "Second"},
		{"math", "MaxInt64"},
	} {
		t.Run(test.packagePath+"/"+test.name, func(t *testing.T) {
			got, ok := LookupGlobal(basetypes.LanguageGo, test.packagePath, test.name)
			want := Global{
				Language: basetypes.LanguageGo, PackagePath: test.packagePath,
				Qualifier: test.packagePath, Name: test.name, Kind: basetypes.KindConstant,
				Visibility: VisibilityQualified, CanonicalName: test.packagePath + "." + test.name,
			}
			if !ok || !reflect.DeepEqual(got, want) {
				t.Fatalf("LookupGlobal() = %#v, %v, want %#v, true", got, ok, want)
			}
			if function, exists := LookupFunction(basetypes.LanguageGo, test.packagePath, test.name); exists {
				t.Fatalf("constant must not be catalogued as a function: %#v", function)
			}
		})
	}
	for _, test := range []struct{ packagePath, name string }{
		{"math", "Second"},
		{"time", "MaxInt64"},
		{"time", "second"},
		{"math", "maxInt64"},
		{"", "Second"},
		{"", "MaxInt64"},
	} {
		t.Run("reject/"+test.packagePath+"/"+test.name, func(t *testing.T) {
			if got, ok := LookupGlobal(basetypes.LanguageGo, test.packagePath, test.name); ok {
				t.Fatalf("unqualified or mismatched global unexpectedly matched: %#v", got)
			}
		})
	}
}

func TestGoPositionalReturnCatalog(t *testing.T) {
	newError, ok := LookupFunction(basetypes.LanguageGo, "errors", "New")
	if !ok || newError.ArgCount == nil || !newError.ArgCount.Contains(1) || len(newError.ReturnTypes) != 1 || newError.ReturnTypes[0] != "error" {
		t.Fatalf("errors.New metadata = %#v, %v", newError, ok)
	}
	factory, ok := LookupFactoryReturn(basetypes.LanguageGo, "archive/tar", "NewReader")
	if !ok || len(factory.ReturnTypes) != 1 || factory.ReturnTypes[0] != "*archive/tar.Reader" {
		t.Fatalf("tar.NewReader returns = %#v, %v", factory.ReturnTypes, ok)
	}
	lookupIP, ok := LookupFunction(basetypes.LanguageGo, "net", "LookupIP")
	if !ok || len(lookupIP.ReturnTypes) != 2 || lookupIP.ReturnTypes[0] != "[]net.IP" || lookupIP.ReturnTypes[1] != "error" {
		t.Fatalf("net.LookupIP returns = %#v, %v", lookupIP.ReturnTypes, ok)
	}
	next, ok := LookupReceiverMethod(basetypes.LanguageGo, "archive/tar", "Reader", "Next")
	if !ok || len(next.ReturnTypes) != 2 || next.ReturnTypes[0] != "*archive/tar.Header" || next.ReturnTypes[1] != "error" {
		t.Fatalf("tar.Reader.Next returns = %#v, %v", next.ReturnTypes, ok)
	}
}

// TestGoStandardFieldCatalog includes the selector and upload fields used by the GoSec fixture.
func TestGoStandardFieldCatalog(t *testing.T) {
	for _, test := range []struct{ packagePath, receiver, name, want string }{
		{"archive/tar", "Header", "Typeflag", "byte"},
		{"mime/multipart", "FileHeader", "Filename", "string"},
	} {
		t.Run(test.packagePath+"/"+test.receiver+"/"+test.name, func(t *testing.T) {
			got, ok := LookupFieldType(basetypes.LanguageGo, test.packagePath, test.receiver, test.name)
			if !ok || got != test.want {
				t.Fatalf("LookupFieldType() = %q, %v; want %q", got, ok, test.want)
			}
		})
	}
	if _, ok := LookupType(basetypes.LanguageGo, "mime/multipart", "FileHeader"); !ok {
		t.Fatal("mime/multipart.FileHeader type is missing")
	}
}

func TestGoKnownReturnTypesAndReferencedTypes(t *testing.T) {
	for _, test := range []struct {
		packagePath, receiver, name string
		want                        []string
	}{
		{"context", "", "Background", []string{"context.Context"}},
		{"net/http", "", "Head", []string{"*net/http.Response", "error"}},
		{"net/http", "", "NewRequest", []string{"*net/http.Request", "error"}},
		{"net/http", "", "NewRequestWithContext", []string{"*net/http.Request", "error"}},
		{"net/http", "Client", "Head", []string{"*net/http.Response", "error"}},
		{"database/sql", "Rows", "Next", []string{"bool"}},
		{"database/sql", "Rows", "Scan", []string{"error"}},
		{"os/exec", "Cmd", "Output", []string{"[]byte", "error"}},
		{"os/exec", "Cmd", "CombinedOutput", []string{"[]byte", "error"}},
	} {
		testName := test.packagePath + "/" + test.name
		if test.receiver != "" {
			testName += "/" + test.receiver
		}
		t.Run(testName, func(t *testing.T) {
			var got []string
			var ok bool
			if test.receiver == "" {
				function, found := LookupFunction(basetypes.LanguageGo, test.packagePath, test.name)
				got, ok = function.ReturnTypes, found
			} else {
				method, found := LookupReceiverMethod(basetypes.LanguageGo, test.packagePath, test.receiver, test.name)
				got, ok = method.ReturnTypes, found
			}
			if !ok || !reflect.DeepEqual(got, test.want) {
				t.Fatalf("return types = %#v, %v; want %#v", got, ok, test.want)
			}
		})
	}

	for _, test := range []struct{ packagePath, name string }{
		{"archive/tar", "Reader"}, {"bufio", "Writer"}, {"bytes", "Buffer"},
		{"compress/gzip", "Reader"}, {"context", "Context"}, {"database/sql", "DB"},
		{"database/sql", "Rows"}, {"io", "PipeWriter"}, {"io", "Writer"},
		{"net/http", "Header"}, {"net/http", "ResponseWriter"}, {"net/http", "ServeMux"},
		{"net/url", "URL"}, {"net/url", "Values"}, {"os/exec", "Cmd"},
		{"strings", "Builder"}, {"sync", "Mutex"}, {"testing", "T"},
		{"text/template", "Template"},
	} {
		t.Run(test.packagePath+"."+test.name, func(t *testing.T) {
			if _, ok := LookupType(basetypes.LanguageGo, test.packagePath, test.name); !ok {
				t.Fatalf("missing Go stdlib type %s.%s", test.packagePath, test.name)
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

// TestLookupFieldTypeAndMethodReturnType verifies chain metadata used by typed receiver extraction.
func TestLookupFieldTypeAndMethodReturnType(t *testing.T) {
	if fieldType, ok := LookupFieldType(basetypes.LanguageGo, "net/http", "Request", "Body"); !ok || fieldType != "io.ReadCloser" {
		t.Fatalf("net/http.Request.Body = %q, %v", fieldType, ok)
	}
	if fieldType, ok := LookupFieldType(basetypes.LanguageGo, "net/http", "Request", "URL"); !ok || fieldType != "*net/url.URL" {
		t.Fatalf("Request.URL field = %q, %v", fieldType, ok)
	}
	method, ok := LookupReceiverMethod(basetypes.LanguageGo, "net/url", "URL", "Query")
	if !ok || langmeta.ReturnTypeAt(method.ReturnTypes, 0) != "net/url.Values" {
		t.Fatalf("URL.Query method = %#v, %v", method, ok)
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

// TestFindFunctionCandidatesByNameDoesNotConfirmIdentity verifies the candidate-only API.
func TestFindFunctionCandidatesByNameDoesNotConfirmIdentity(t *testing.T) {
	candidates := FindFunctionCandidatesByName(basetypes.LanguagePython, "system")
	if len(candidates) == 0 || candidates[0].Function.Name != "system" || candidates[0].Function.PackagePath == "" {
		t.Fatalf("system candidates = %#v", candidates)
	}
	for index := 1; index < len(candidates); index++ {
		if candidates[index-1].Function.PackagePath > candidates[index].Function.PackagePath {
			t.Fatalf("candidates are not deterministic: %#v", candidates)
		}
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
	notify, ok := LookupFunction(basetypes.LanguageGo, "os/signal", "Notify")
	if !ok || notify.ArgCount == nil || !notify.ArgCount.Contains(1) || notify.ArgCount.Contains(0) {
		t.Fatalf("Notify arity = %#v, want at least one argument", notify.ArgCount)
	}
	scan, ok := LookupReceiverMethod(basetypes.LanguageGo, "database/sql", "Rows", "Scan")
	if !ok || scan.ArgCount == nil || !scan.ArgCount.Contains(0) {
		t.Fatalf("Rows.Scan arity = %#v, want variadic zero-or-more arguments", scan.ArgCount)
	}
	write, ok := LookupReceiverMethod(basetypes.LanguageGo, "net/http", "ResponseWriter", "Write")
	if !ok || write.ArgCount == nil || !write.ArgCount.IsExact() || !write.ArgCount.Contains(1) {
		t.Fatalf("ResponseWriter.Write arity = %#v, want 1", write.ArgCount)
	}
}

// TestFindReceiverMethodCandidatesByName verifies deterministic candidate discovery.
func TestFindReceiverMethodCandidatesByName(t *testing.T) {
	methods := FindReceiverMethodCandidatesByName(basetypes.LanguageGo, "Write")
	if len(methods) == 0 {
		t.Fatal("expected standard-library Write methods")
	}
	if methods[0].Method.PackagePath > methods[len(methods)-1].Method.PackagePath {
		t.Fatalf("methods are not deterministic: %#v", methods)
	}
	setMethods := FindReceiverMethodCandidatesByName(basetypes.LanguageGo, "Set")
	for _, candidate := range setMethods {
		method := candidate.Method
		if method.PackagePath == "net/http" && method.ReceiverType == "Header" && method.ArgCount != nil && method.ArgCount.Contains(2) {
			return
		}
	}
	t.Fatalf("missing net/http.Header.Set: %#v", setMethods)
}

func TestStandardLibraryCommonWriterMethods(t *testing.T) {
	checks := []struct {
		pkg, receiver, name string
		args                int
	}{
		{"bytes", "Buffer", "Write", 1},
		{"os", "File", "Write", 1},
		{"strings", "Builder", "WriteString", 1},
		{"net/http", "Header", "WriteSubset", 2},
	}
	for _, check := range checks {
		method, ok := LookupReceiverMethod(basetypes.LanguageGo, check.pkg, check.receiver, check.name)
		if !ok || method.ArgCount == nil || !method.ArgCount.Contains(check.args) {
			t.Fatalf("missing %s.%s.%s(%d): %#v, %v", check.pkg, check.receiver, check.name, check.args, method, ok)
		}
	}
}

func TestStandardLibraryCatalogCoversFactoryAndSecurityMethods(t *testing.T) {
	factory, ok := LookupFactoryReturn(basetypes.LanguageGo, "database/sql", "OpenDB")
	if !ok || langmeta.ReturnTypeAt(factory.ReturnTypes, 0) != "*database/sql.DB" || factory.ArgCount == nil || !factory.ArgCount.IsExact() || !factory.ArgCount.Contains(1) {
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

func TestCatalogFingerprintIsStableAndNonEmpty(t *testing.T) {
	first := CatalogFingerprint()
	if first == "" || first == "unavailable" || first != CatalogFingerprint() {
		t.Fatalf("catalog fingerprint = %q", first)
	}
}

func TestCallableFallbackMatchesExactPackageAndKind(t *testing.T) {
	if !AllowsCallableFallback(basetypes.LanguageGo, "net/http", basetypes.KindFunction) {
		t.Fatal("net/http function fallback is missing")
	}
	if AllowsCallableFallback(basetypes.LanguageGo, "net/http2", basetypes.KindFunction) {
		t.Fatal("fallback must not prefix-match net/http2")
	}
	if AllowsCallableFallback(basetypes.LanguageGo, "path", basetypes.KindMethod) {
		t.Fatal("function fallback must not authorize methods")
	}
	if AllowsCallableFallback(basetypes.LanguagePython, "net/http", basetypes.KindFunction) {
		t.Fatal("fallback must not cross language boundaries")
	}
}

func TestCallableFallbackCatalogsCoverAllLanguagesAndConfirmedKindsOnly(t *testing.T) {
	dataNames, err := fs.Glob(dataFiles, "data_*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	fallbackNames, err := fs.Glob(dataFiles, "fallback_*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	fallbackLanguages := make(map[string]struct{}, len(fallbackNames))
	for _, name := range fallbackNames {
		language, parseErr := catalog.LanguageFromFallbackFilename(name)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		fallbackLanguages[language] = struct{}{}
	}
	for _, name := range dataNames {
		language, parseErr := catalog.LanguageFromDataFilename(name)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		if _, ok := fallbackLanguages[language]; !ok {
			t.Errorf("missing fallback_%s.yaml", language)
		}
	}

	catalogs, err := catalog.LoadLanguageCatalog(dataFiles, "data_*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	confirmed := make(map[string]struct{})
	for _, languageCatalog := range catalogs {
		for _, callable := range languageCatalog.Callables {
			kind := callable.Kind
			if kind == metaconfig.CallableFactory {
				kind = metaconfig.CallableFunction
			}
			confirmed[strings.Join([]string{languageCatalog.Language, callable.Package, string(kind)}, "\x00")] = struct{}{}
		}
	}
	fallbacks, err := catalog.LoadCallableFallbackSpecs(dataFiles, "fallback_*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, fallback := range fallbacks {
		key := strings.Join([]string{fallback.Language, fallback.Package, fallback.Kind}, "\x00")
		if _, ok := confirmed[key]; !ok {
			t.Errorf("fallback is not backed by an exact callable kind: %#v", fallback)
		}
	}
}

func TestStandardLibraryCatalogCoversCrossLanguageProcessAPIs(t *testing.T) {
	tests := []struct {
		language, packagePath, name string
	}{
		{basetypes.LanguagePython, "subprocess", "run"},
		{basetypes.LanguageJavaScript, "child_process", "execSync"},
		{basetypes.LanguageTypeScript, "node:child_process", "spawn"},
		{basetypes.LanguageKotlin, "java.lang", "getRuntime"},
		{basetypes.LanguageRust, "std::process", "new"},
		{basetypes.LanguagePHP, "builtins", "exec"},
	}
	for _, tt := range tests {
		t.Run(tt.language+"/"+tt.packagePath+"/"+tt.name, func(t *testing.T) {
			if _, ok := LookupFunction(tt.language, tt.packagePath, tt.name); !ok {
				t.Fatalf("missing exact function catalog entry")
			}
		})
	}
	if method, ok := LookupReceiverMethod(basetypes.LanguageJava, "java.lang", "Runtime", "getRuntime"); !ok || len(method.ReturnTypes) != 1 || method.ReturnTypes[0] != "Runtime" {
		t.Fatal("missing exact Runtime.getRuntime method contract")
	}
}

func TestStandardLibraryCatalogCoversCppProcessAPIs(t *testing.T) {
	for _, name := range []string{"system", "popen"} {
		t.Run(name, func(t *testing.T) {
			function, ok := LookupFunction(basetypes.LanguageCpp, "cstdlib", name)
			if !ok || function.ArgCount == nil {
				t.Fatalf("missing C++ standard-library function %q: %#v, %v", name, function, ok)
			}
		})
	}
}

func TestStandardLibraryCatalogCoversAdditionalAuditAPIs(t *testing.T) {
	functions := []struct {
		language, packagePath, name string
		minArgs                     int
	}{
		{basetypes.LanguageGo, "os", "StartProcess", 3},
		{basetypes.LanguageGo, "os", "Create", 1},
		{basetypes.LanguageGo, "os", "MkdirAll", 2},
		{basetypes.LanguageGo, "syscall", "Exec", 3},
		{basetypes.LanguagePython, "builtins", "eval", 1},
		{basetypes.LanguageJavaScript, "node:child_process", "execFileSync", 1},
		{basetypes.LanguageTypeScript, "child_process", "fork", 1},
		{basetypes.LanguagePHP, "builtins", "proc_open", 3},
	}
	for _, tt := range functions {
		t.Run(tt.language+"/"+tt.packagePath+"/"+tt.name, func(t *testing.T) {
			function, ok := LookupFunction(tt.language, tt.packagePath, tt.name)
			if !ok || function.ArgCount == nil || !function.ArgCount.Contains(tt.minArgs) {
				t.Fatalf("function = %#v, %v", function, ok)
			}
		})
	}

	methods := []struct {
		language, packagePath, receiver, name string
		argCount                              int
	}{
		{basetypes.LanguagePython, "subprocess", "Popen", "send_signal", 1},
		{basetypes.LanguageJava, "java.lang", "Process", "waitFor", 0},
		{basetypes.LanguageKotlin, "java.lang", "Process", "destroy", 0},
		{basetypes.LanguageRust, "std::process", "Command", "arg", 1},
	}
	for _, tt := range methods {
		t.Run(tt.language+"/"+tt.packagePath+"/"+tt.receiver+"."+tt.name, func(t *testing.T) {
			method, ok := LookupReceiverMethod(tt.language, tt.packagePath, tt.receiver, tt.name)
			if !ok || method.ArgCount == nil || !method.ArgCount.Contains(tt.argCount) {
				t.Fatalf("method = %#v, %v", method, ok)
			}
		})
	}
}

func TestCanonicalPackagePathNormalizesNodePrefix(t *testing.T) {
	if got := CanonicalPackagePath(basetypes.LanguageTypeScript, "node:child_process"); got != "child_process" {
		t.Fatalf("CanonicalPackagePath() = %q, want %q", got, "child_process")
	}
}

func TestCrossLanguageStableReturnTypes(t *testing.T) {
	tests := []struct {
		language, packagePath, receiver, name string
		method                                bool
		want                                  []string
	}{
		{language: basetypes.LanguageC, packagePath: "pthread.h", name: "pthread_create", want: []string{"int"}},
		{language: basetypes.LanguageC, packagePath: "pthread.h", name: "pthread_join", want: []string{"int"}},
		{language: basetypes.LanguageC, packagePath: "stdlib.h", name: "system", want: []string{"int"}},
		{language: basetypes.LanguageCpp, packagePath: "cstdlib", name: "system", want: []string{"int"}},
		{language: basetypes.LanguageCSharp, packagePath: "System.Data.SqlClient", receiver: "SqlCommand", name: "ExecuteNonQuery", method: true, want: []string{"Int32"}},
		{language: basetypes.LanguageCSharp, packagePath: "System.IO", receiver: "File", name: "ReadAllBytes", method: true, want: []string{"Byte[]"}},
		{language: basetypes.LanguageCSharp, packagePath: "System.IO", receiver: "File", name: "ReadAllText", method: true, want: []string{"String"}},
		{language: basetypes.LanguageCSharp, packagePath: "System.IO", receiver: "StreamReader", name: "ReadToEnd", method: true, want: []string{"String"}},
		{language: basetypes.LanguageCSharp, packagePath: "System.Reflection", receiver: "MethodInfo", name: "Invoke", method: true, want: []string{"Object"}},
		{language: basetypes.LanguageCSharp, packagePath: "System.Runtime.Serialization.Formatters.Binary", receiver: "BinaryFormatter", name: "Deserialize", method: true, want: []string{"Object"}},
		{language: basetypes.LanguageJava, packagePath: "java.io", name: "ObjectInputStream.readObject", want: []string{"java.lang.Object"}},
		{language: basetypes.LanguageJava, packagePath: "java.lang", name: "Class.forName", want: []string{"Class"}},
		{language: basetypes.LanguageJava, packagePath: "java.lang.reflect", name: "Method.invoke", want: []string{"java.lang.Object"}},
		{language: basetypes.LanguageJava, packagePath: "java.lang", receiver: "Class", name: "forName", method: true, want: []string{"Class"}},
		{language: basetypes.LanguageJava, packagePath: "java.lang", receiver: "Process", name: "waitFor", method: true, want: []string{"int"}},
		{language: basetypes.LanguageJava, packagePath: "java.lang", receiver: "ProcessBuilder", name: "start", method: true, want: []string{"Process"}},
		{language: basetypes.LanguageJava, packagePath: "java.lang", receiver: "Runtime", name: "exec", method: true, want: []string{"Process"}},
		{language: basetypes.LanguageJavaScript, packagePath: "child_process", name: "exec", want: []string{"ChildProcess"}},
		{language: basetypes.LanguageJavaScript, packagePath: "child_process", name: "execFile", want: []string{"ChildProcess"}},
		{language: basetypes.LanguageJavaScript, packagePath: "child_process", name: "fork", want: []string{"ChildProcess"}},
		{language: basetypes.LanguageJavaScript, packagePath: "child_process", name: "spawn", want: []string{"ChildProcess"}},
		{language: basetypes.LanguageTypeScript, packagePath: "child_process", name: "exec", want: []string{"ChildProcess"}},
		{language: basetypes.LanguageTypeScript, packagePath: "child_process", name: "execFile", want: []string{"ChildProcess"}},
		{language: basetypes.LanguageTypeScript, packagePath: "child_process", name: "fork", want: []string{"ChildProcess"}},
		{language: basetypes.LanguageTypeScript, packagePath: "child_process", name: "spawn", want: []string{"ChildProcess"}},
		{language: basetypes.LanguageKotlin, packagePath: "java.lang", receiver: "Process", name: "waitFor", method: true, want: []string{"Int"}},
		{language: basetypes.LanguageKotlin, packagePath: "java.lang", receiver: "ProcessBuilder", name: "start", method: true, want: []string{"Process"}},
		{language: basetypes.LanguageKotlin, packagePath: "java.lang", receiver: "Runtime", name: "exec", method: true, want: []string{"Process"}},
		{language: basetypes.LanguagePython, packagePath: "os", name: "system", want: []string{"int"}},
		{language: basetypes.LanguagePython, packagePath: "subprocess", name: "call", want: []string{"int"}},
		{language: basetypes.LanguagePython, packagePath: "subprocess", name: "check_call", want: []string{"int"}},
		{language: basetypes.LanguagePython, packagePath: "subprocess", name: "run", want: []string{"CompletedProcess"}},
		{language: basetypes.LanguagePython, packagePath: "subprocess", receiver: "Popen", name: "wait", method: true, want: []string{"int"}},
		{language: basetypes.LanguageRuby, packagePath: "File", name: "read", want: []string{"String"}},
		{language: basetypes.LanguageRuby, packagePath: "File", name: "write", want: []string{"Integer"}},
		{language: basetypes.LanguageRuby, packagePath: "IO", name: "read", want: []string{"String"}},
		{language: basetypes.LanguageRuby, packagePath: "IO", name: "write", want: []string{"Integer"}},
		{language: basetypes.LanguageRust, packagePath: "std::process", receiver: "Command", name: "output", method: true, want: []string{"std::io::Result<std::process::Output>"}},
		{language: basetypes.LanguageRust, packagePath: "std::process", receiver: "Command", name: "spawn", method: true, want: []string{"std::io::Result<std::process::Child>"}},
		{language: basetypes.LanguageRust, packagePath: "std::process", receiver: "Command", name: "status", method: true, want: []string{"std::io::Result<std::process::ExitStatus>"}},
		{language: basetypes.LanguageRust, packagePath: "std::process", receiver: "Child", name: "kill", method: true, want: []string{"std::io::Result<()>"}},
		{language: basetypes.LanguageRust, packagePath: "std::process", receiver: "Child", name: "wait", method: true, want: []string{"std::io::Result<std::process::ExitStatus>"}},
	}

	for _, test := range tests {
		t.Run(strings.Join([]string{test.language, test.packagePath, test.receiver, test.name}, "/"), func(t *testing.T) {
			var got []string
			var ok bool
			if test.method {
				method, found := LookupReceiverMethod(test.language, test.packagePath, test.receiver, test.name)
				got, ok = method.ReturnTypes, found
			} else {
				function, found := LookupFunction(test.language, test.packagePath, test.name)
				got, ok = function.ReturnTypes, found
			}
			if !ok || !reflect.DeepEqual(got, test.want) {
				t.Fatalf("return_types = %#v, %v; want %#v", got, ok, test.want)
			}
		})
	}
}

func TestCrossLanguageUncertainOrNoReturnSignaturesRemainUnknown(t *testing.T) {
	functions := []struct{ language, packagePath, name string }{
		{basetypes.LanguageC, "stdio.h", "popen"},
		{basetypes.LanguageC, "unistd.h", "execve"},
		{basetypes.LanguageCpp, "cstdlib", "popen"},
		{basetypes.LanguageJavaScript, "child_process", "execSync"},
		{basetypes.LanguageJavaScript, "child_process", "spawnSync"},
		{basetypes.LanguageTypeScript, "child_process", "execFileSync"},
		{basetypes.LanguagePython, "os", "execve"},
		{basetypes.LanguagePython, "subprocess", "check_output"},
		{basetypes.LanguagePHP, "builtins", "exec"},
		{basetypes.LanguagePHP, "builtins", "passthru"},
		{basetypes.LanguagePHP, "builtins", "popen"},
		{basetypes.LanguagePHP, "builtins", "proc_open"},
		{basetypes.LanguagePHP, "builtins", "shell_exec"},
		{basetypes.LanguagePHP, "builtins", "system"},
		{basetypes.LanguageRuby, "YAML", "load"},
	}
	for _, test := range functions {
		t.Run(strings.Join([]string{test.language, test.packagePath, test.name}, "/"), func(t *testing.T) {
			function, ok := LookupFunction(test.language, test.packagePath, test.name)
			if !ok || len(function.ReturnTypes) != 0 {
				t.Fatalf("uncertain return_types = %#v, %v; want unknown", function.ReturnTypes, ok)
			}
		})
	}
}

func TestCrossLanguageReturnTypesHaveCataloguedObjectTypes(t *testing.T) {
	types := []struct{ language, packagePath, name string }{
		{basetypes.LanguageCSharp, "System", "Object"},
		{basetypes.LanguageJava, "java.lang", "Object"},
		{basetypes.LanguageJava, "java.lang", "Class"},
		{basetypes.LanguageJava, "java.lang", "Process"},
		{basetypes.LanguageJava, "java.lang", "Runtime"},
		{basetypes.LanguageJavaScript, "child_process", "ChildProcess"},
		{basetypes.LanguageTypeScript, "child_process", "ChildProcess"},
		{basetypes.LanguageKotlin, "java.lang", "Process"},
		{basetypes.LanguageKotlin, "java.lang", "ProcessBuilder"},
		{basetypes.LanguageKotlin, "java.lang", "Runtime"},
		{basetypes.LanguagePython, "subprocess", "CompletedProcess"},
		{basetypes.LanguagePython, "subprocess", "Popen"},
		{basetypes.LanguageRust, "std::io", "Result"},
		{basetypes.LanguageRust, "std::process", "Child"},
		{basetypes.LanguageRust, "std::process", "ExitStatus"},
		{basetypes.LanguageRust, "std::process", "Output"},
	}
	for _, test := range types {
		t.Run(strings.Join([]string{test.language, test.packagePath, test.name}, "/"), func(t *testing.T) {
			if _, ok := LookupType(test.language, test.packagePath, test.name); !ok {
				t.Fatalf("missing returned type %s.%s", test.packagePath, test.name)
			}
		})
	}
}
