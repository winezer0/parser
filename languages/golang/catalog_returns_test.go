package golang

import "testing"

// TestCatalogReturnSlots retains full primary and error types without inventing missing slots.
func TestCatalogReturnSlots(t *testing.T) {
	for _, test := range []struct {
		name, pkg, function string
		slot                int
		want                string
	}{
		{"pointer", "os", "Open", 0, "*os.File"},
		{"error", "os", "Open", 1, "error"},
		{"missing slot", "os", "Open", 2, ""},
		{"qualified single", "archive/tar", "NewReader", 0, "*archive/tar.Reader"},
		{"single has no error slot", "archive/tar", "NewReader", 1, ""},
		{"unknown", "application", "Open", 0, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := catalogPackageCallReturnType(test.pkg, test.function, test.slot); got != test.want {
				t.Fatalf("catalogPackageCallReturnType() = %q, want %q", got, test.want)
			}
		})
	}
}

// TestCatalogReturnChains preserves exact package identity through factories and fluent dependency methods.
func TestCatalogReturnChains(t *testing.T) {
	imports := map[string]string{"archive": "archive/tar", "text": "strings", "rest": "github.com/go-resty/resty/v2"}
	for _, test := range []struct{ name, expression, pkg, result string }{
		{"factory alias", "archive.NewReader(input)", "archive/tar", "Reader"},
		{"single result", "text.NewReader(input)", "strings", "Reader"},
		{"dependency fluent chain", "rest.New().R().SetHeader(key, value)", "github.com/go-resty/resty/v2", "Request"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, ok := resolveGoStdlibChainType(test.expression, nil, imports)
			if !ok || got.packagePath != test.pkg || got.name != test.result {
				t.Fatalf("resolveGoStdlibChainType() = %+v, %t, want %s.%s", got, ok, test.pkg, test.result)
			}
		})
	}
}
