package golang

import (
	"fmt"
	"reflect"
	"testing"
)

// TestNamedReturnDeclarationBoundaries checks declaration identity across method, closure and shadow scopes.
func TestNamedReturnDeclarationBoundaries(t *testing.T) {
	for _, test := range []struct {
		name, source string
		want         []string
	}{
		{"method", "type Box struct{}\nfunc (Box) f() (first, _ string, last int) { return /* tail */ }", []string{"first:0", "last:2"}},
		{"closure", "func f() (outer string) { _ = func() (inner int) { return }; return }", []string{"inner:0", "outer:0"}},
		{"shadow", "func f() (value string) { { value := 1; _ = value; return }; return }", []string{"value:0"}},
		{"explicit", "func f() (value string) { return value }", nil},
		{"unnamed", "func f() (string, int) { return }", nil},
		{"no result", "func f() { return }", nil},
		{"import", "import \"fmt\"\nfunc f() (value string) { value = fmt.Sprint(1); return }", []string{"value:0"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "package p\n" + test.source
			facts, err := NewGoExtractor().SourceOperationSpans("results.go", []byte(source))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, fact := range facts {
				for _, result := range fact.NamedReturns {
					declaration := result.Declaration
					got = append(got, fmt.Sprintf("%s:%d", declaration.Text, result.ReturnPosition))
					if source[declaration.StartByte:declaration.EndByte] != declaration.Text || declaration.EndByte >= fact.StartByte {
						t.Fatalf("result lost declaration identity: %+v", result)
					}
				}
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("named declarations=%v, want %v", got, test.want)
			}
		})
	}
	if goBareReturn(nil) {
		t.Fatal("nil syntax cannot supply a bare return")
	}
}
