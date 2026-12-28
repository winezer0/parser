package stdlib

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaStringMethodDeclarations checks exact identities, return types and overload ranges.
func TestJavaStringMethodDeclarations(t *testing.T) {
	for _, tc := range []struct {
		name, result string
		min, max     int
	}{
		{"length", "int", 0, 0},
		{"charAt", "char", 1, 1},
		{"substring", "String", 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			method, ok := LookupReceiverMethod(basetypes.LanguageJava, "java.lang", "String", tc.name)
			if !ok {
				t.Fatalf("method missing: %s", tc.name)
			}
			if method.Kind != basetypes.KindMethod || !reflect.DeepEqual(method.ReturnTypes, []string{tc.result}) {
				t.Fatalf("unexpected signature: %#v", method)
			}
			if method.ArgCount == nil {
				t.Fatal("missing arity")
			}
			for count := 0; count <= tc.max+1; count++ {
				if got, want := method.ArgCount.Contains(count), count >= tc.min && count <= tc.max; got != want {
					t.Fatalf("arity %d accepted=%v, want %v", count, got, want)
				}
			}
			if _, ok := LookupReceiverMethod(basetypes.LanguageJava, "vendor", "String", tc.name); ok {
				t.Fatal("vendor homonym matched")
			}
			if _, ok := LookupReceiverMethod(basetypes.LanguageJava, "java.lang", "Other", tc.name); ok {
				t.Fatal("unknown receiver matched")
			}
		})
	}
}
