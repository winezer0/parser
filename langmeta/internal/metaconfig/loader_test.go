package metaconfig

import "testing"

func TestSymbolCatalogCallables(t *testing.T) {
	max := 2
	specs, err := (SymbolCatalog{Symbols: []SymbolSpec{
		{Package: "fmt", Name: "Println", Kind: "function"},
		{Package: "net/http", Name: "NewRequest", Kind: "factory", ReturnType: "Request", Arity: &Arity{Min: 2, Max: &max}},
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
