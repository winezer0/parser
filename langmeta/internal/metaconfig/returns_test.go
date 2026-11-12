package metaconfig

import (
	"reflect"
	"strings"
	"testing"
)

// TestReturnSignatureValidation preserves positional results and rejects empty slots and untyped factories.
func TestReturnSignatureValidation(t *testing.T) {
	for _, test := range []struct {
		name, kind string
		types      []string
		wantError  string
	}{
		{"multiple results", "factory", []string{" *os.File ", " error "}, ""},
		{"function results", "function", []string{"int", "error"}, ""},
		{"method results", "method", []string{"Response"}, ""},
		{"unknown function results", "function", nil, ""},
		{"untyped factory", "factory", nil, "test factory requires package, name, and return_types"},
		{"empty primary", "factory", []string{" "}, "test symbol demo.load has an empty return type at slot 0"},
		{"empty secondary", "function", []string{"Response", ""}, "test symbol demo.load has an empty return type at slot 1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			symbol := SymbolSpec{Package: "demo", Name: "load", Kind: test.kind, Receiver: "Client", ReturnTypes: test.types}
			original := append([]string(nil), test.types...)
			got, err := (SymbolCatalog{Symbols: []SymbolSpec{symbol}}).Callables("test")
			if test.wantError != "" {
				if err == nil || err.Error() != test.wantError {
					t.Fatalf("Callables() error = %v, want %q", err, test.wantError)
				}
				return
			}
			if err != nil || len(got) != 1 {
				t.Fatalf("Callables() = %+v, error = %v", got, err)
			}
			want := append([]string(nil), test.types...)
			for index := range want {
				want[index] = strings.TrimSpace(want[index])
			}
			if !reflect.DeepEqual(got[0].ReturnTypes, want) || !reflect.DeepEqual(symbol.ReturnTypes, original) {
				t.Fatalf("ReturnTypes = %#v, want %#v; input = %#v", got[0].ReturnTypes, want, symbol.ReturnTypes)
			}
		})
	}
}

// TestAwaitedSignatureRequiresSingleCarrier rejects ambiguous await metadata on a multi-result signature.
func TestAwaitedSignatureRequiresSingleCarrier(t *testing.T) {
	for _, test := range []struct {
		name  string
		types []string
		valid bool
	}{
		{"single carrier", []string{"Task<Response>"}, true},
		{"missing carrier", nil, false},
		{"multiple carriers", []string{"Task<Response>", "error"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			symbol := SymbolSpec{Package: "demo", Name: "load", Kind: "factory", ReturnTypes: test.types, AwaitedReturnType: "Response"}
			_, err := (SymbolCatalog{Symbols: []SymbolSpec{symbol}}).Callables("test")
			if test.valid {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || err.Error() != "test awaited result requires a factory or method with an explicit carrier type" {
				t.Fatalf("Callables() error = %v", err)
			}
		})
	}
}

// TestLegacyReturnTypeRejected prevents the removed scalar from silently surviving strict YAML loading.
func TestLegacyReturnTypeRejected(t *testing.T) {
	const source = "symbols:\n  - {package: demo, name: load, kind: factory, return_type: Response}\n"
	var catalog SymbolCatalog
	err := DecodeStrict([]byte(source), "test.yaml", &catalog)
	if err == nil || !strings.Contains(err.Error(), "field return_type not found in type metaconfig.SymbolSpec") {
		t.Fatalf("DecodeStrict() error = %v", err)
	}
}
