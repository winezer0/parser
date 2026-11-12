package metaconfig

import "testing"

// TestFactoryReturnPackage requires an explicit result type and normalizes cross-package identity.
func TestFactoryReturnPackage(t *testing.T) {
	for _, kind := range []string{"factory", "function", "method"} {
		t.Run(kind, func(t *testing.T) {
			symbol := SymbolSpec{Package: "demo", Name: "load", Kind: kind, ReturnTypes: []string{"Response"}, ReturnPackage: " other "}
			if kind == "method" {
				symbol.Receiver = "Client"
			}
			result, err := (SymbolCatalog{Symbols: []SymbolSpec{symbol}}).Callables("test")
			if kind != "factory" && kind != "method" {
				if err == nil {
					t.Fatal("non-factory return package accepted")
				}
				return
			}
			if err != nil || len(result) != 1 || result[0].ReturnPackage != "other" {
				t.Fatalf("factory=%+v, error=%v", result, err)
			}
		})
	}
	_, err := (SymbolCatalog{Symbols: []SymbolSpec{{Package: "demo", Name: "load", Kind: "factory", ReturnPackage: "other"}}}).Callables("test")
	if err == nil {
		t.Fatal("untyped cross-package factory accepted")
	}
}

// TestAwaitedFactoryMetadata rejects missing carriers and unsupported callable declarations.
func TestAwaitedFactoryMetadata(t *testing.T) {
	for _, test := range []struct {
		name, kind, carrier string
		valid               bool
	}{
		{"factory", "factory", "Promise", true},
		{"no carrier", "factory", "", false},
		{"function", "function", "Promise", false},
		{"method", "method", "Promise", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			symbol := SymbolSpec{Package: "demo", Name: "load", Kind: test.kind, ReturnTypes: []string{test.carrier}, AwaitedReturnType: " Response "}
			if test.kind == "method" {
				symbol.Receiver = "Client"
			}
			result, err := (SymbolCatalog{Symbols: []SymbolSpec{symbol}}).Callables("test")
			if !test.valid {
				if err == nil {
					t.Fatal("invalid awaited contract accepted")
				}
				return
			}
			if err != nil || len(result) != 1 || result[0].AwaitedReturnType != "Response" {
				t.Fatalf("awaited factory=%+v, error=%v", result, err)
			}
		})
	}
}

// TestArgumentElementFactoryMetadata restricts element transfer to declared factory contracts.
func TestArgumentElementFactoryMetadata(t *testing.T) {
	for _, kind := range []string{"factory", "function", "method"} {
		t.Run(kind, func(t *testing.T) {
			got, err := (SymbolCatalog{Symbols: []SymbolSpec{{Package: "demo", Name: "make", Kind: kind, ReturnTypes: []string{"Array"}, ElementsFromArguments: true}}}).Callables("test")
			if kind != "factory" {
				if err == nil || err.Error() != "test argument elements require a factory" {
					t.Fatalf("element contract error=%v", err)
				}
				return
			}
			if err != nil || len(got) != 1 || !got[0].ElementsFromArguments {
				t.Fatalf("element factory=%+v error=%v", got, err)
			}
		})
	}
}

// TestReceiverInvocationMetadata validates the protocol marker at its catalog boundary.
func TestReceiverInvocationMetadata(t *testing.T) {
	for _, kind := range []string{"method", "function", "factory"} {
		t.Run(kind, func(t *testing.T) {
			got, err := (SymbolCatalog{Symbols: []SymbolSpec{{Package: "demo", Receiver: "Callback", Name: "invoke", Kind: kind, InvokesReceiver: true}}}).Callables("test")
			if kind != "method" {
				if err == nil || err.Error() != "test receiver invocation requires a method" {
					t.Fatalf("validation error = %v", err)
				}
				return
			}
			if err != nil || len(got) != 1 || !got[0].InvokesReceiver {
				t.Fatalf("normalized protocol = %#v, error=%v", got, err)
			}
		})
	}
}

func TestSymbolCatalogCallables(t *testing.T) {
	max := 2
	specs, err := (SymbolCatalog{Symbols: []SymbolSpec{
		{Package: "fmt", Name: "Println", Kind: "function"},
		{Package: "net/http", Name: "NewRequest", Kind: "factory", ReturnTypes: []string{"Request"}, Arity: &Arity{Min: 2, Max: &max}},
		{Package: "net/http", Receiver: "Client", Name: "Do", Kind: "method", ParamTypes: []string{"Request"}},
	}}).Callables("test")
	if err != nil {
		t.Fatalf("Specs() error = %v", err)
	}
	if len(specs) != 3 || specs[0].Kind != CallableFunction || specs[1].Kind != CallableFactory || specs[2].Kind != CallableMethod {
		t.Fatalf("Specs() = %#v, want one function, factory, and method", specs)
	}
	if specs[1].Arity == nil || specs[1].Arity.Min != 2 || specs[1].Arity.Max == nil || *specs[1].Arity.Max != 2 {
		t.Fatalf("factory arity = %#v, want [2,2]", specs[1].Arity)
	}
	if len(specs[2].ParamTypes) != 1 || specs[2].ParamTypes[0] != "Request" {
		t.Fatalf("method param types = %#v, want [Request]", specs[2].ParamTypes)
	}
}

func TestSymbolCatalogCallablesRejectsIncompleteEntries(t *testing.T) {
	tests := []SymbolCatalog{
		{Symbols: []SymbolSpec{{Package: "fmt", Kind: "function"}}},
		{Symbols: []SymbolSpec{{Package: "fmt", Name: "New", Kind: "factory"}}},
		{Symbols: []SymbolSpec{{Package: "fmt", Name: "Println", Kind: "method"}}},
	}
	for _, catalog := range tests {
		if _, err := catalog.Callables("test"); err == nil {
			t.Fatalf("Specs(%#v) error = nil, want validation error", catalog)
		}
	}
}

func TestSymbolCatalogCallablesRejectsDuplicates(t *testing.T) {
	_, err := (SymbolCatalog{Symbols: []SymbolSpec{
		{Package: "fmt", Name: "Println", Kind: "function"},
		{Package: "fmt", Name: "Println", Kind: "function"},
	}}).Callables("test")
	if err == nil {
		t.Fatal("duplicate callable metadata must be rejected")
	}
}

func TestCompilePackageRulesRejectsDuplicates(t *testing.T) {
	_, err := CompilePackageRules([]PackageRule{
		{Pattern: "github.com/example/pkg", Match: "prefix"},
		{Pattern: "github.com/example/pkg", Match: "prefix"},
	}, "test")
	if err == nil {
		t.Fatal("duplicate package rules must be rejected")
	}
}

func TestCompilePackageRulesTrimsMatch(t *testing.T) {
	rules, err := CompilePackageRules([]PackageRule{{Pattern: "fmt", Match: " prefix "}}, "test")
	if err != nil {
		t.Fatalf("CompilePackageRules() error = %v", err)
	}
	if len(rules) != 1 || rules[0].Mode != "prefix" {
		t.Fatalf("CompilePackageRules() = %#v, want one prefix rule", rules)
	}
}

func TestParseNormalization(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr bool
	}{
		{name: "default", want: "identity"},
		{name: "known", value: "top_level", want: "top_level"},
		{name: "unknown", value: "invalid", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseNormalization(test.value, "test")
			if test.wantErr {
				if err == nil {
					t.Fatal("invalid normalization must be rejected")
				}
				return
			}
			if err != nil || string(got) != test.want {
				t.Fatalf("ParseNormalization(%q) = %q, %v; want %q", test.value, got, err, test.want)
			}
		})
	}
}

func TestGlobalSymbolsValidation(t *testing.T) {
	tests := []struct {
		name    string
		globals []GlobalSpec
		wantErr bool
	}{
		{name: "valid", globals: []GlobalSpec{{Package: " kotlin.io ", Name: " println ", Kind: " function ", Visibility: " prelude "}}},
		{name: "missing name", globals: []GlobalSpec{{Kind: "function"}}, wantErr: true},
		{name: "invalid kind", globals: []GlobalSpec{{Name: "println", Kind: "callable"}}, wantErr: true},
		{name: "runtime missing environment", globals: []GlobalSpec{{Package: "web/mail", Name: "send", Kind: "function", Visibility: "runtime"}}, wantErr: true},
		{name: "runtime invalid environment", globals: []GlobalSpec{{Package: "web", Name: "fetch", Kind: "function", Visibility: "runtime", Environment: "worker"}}, wantErr: true},
		{name: "non-runtime environment", globals: []GlobalSpec{{Package: "web", Name: "fetch", Kind: "function", Visibility: "global", Environment: "browser"}}, wantErr: true},
		{name: "qualifier without identity", globals: []GlobalSpec{{Qualifier: "time", Name: "UTC", Kind: "variable"}}, wantErr: true},
		{name: "duplicate", globals: []GlobalSpec{{Name: "println", Kind: "function"}, {Name: "println", Kind: "function"}}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			globals, err := (SymbolCatalog{Globals: test.globals}).GlobalSymbols("test")
			if test.wantErr && err == nil {
				t.Fatal("GlobalSymbols() accepted invalid metadata")
			}
			if !test.wantErr && (err != nil || len(globals) != 1 || globals[0].Name != "println") {
				t.Fatalf("GlobalSymbols() = %#v, %v", globals, err)
			}
		})
	}
}
