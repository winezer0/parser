package tsmgr

import (
	"fmt"
	"reflect"
	"testing"
)

// TestGoNamedReturnSlots preserves declaration identities without fabricating return-site expressions.
func TestGoNamedReturnSlots(t *testing.T) {
	for _, test := range []struct {
		name, source string
		want         []string
	}{
		{name: "single", source: "package p\nfunc f() (value string) { value = \"input\"; return }", want: []string{"value:0"}},
		{name: "comment", source: "package p\nfunc f() (value string) { return /* unchanged */ }", want: []string{"value:0"}},
		{name: "grouped", source: "package p\nfunc f() (first, value string) { return }", want: []string{"first:0", "value:1"}},
		{name: "blank slot", source: "package p\nfunc f() (_ string, value string) { return }", want: []string{"value:1"}},
		{name: "explicit", source: "package p\nfunc f() (value string) { return value }"},
		{name: "unnamed", source: "package p\nfunc f() string { return }"},
		{name: "shadowed", source: "package p\nfunc f() (value string) { if true { value := \"local\"; _ = value; return }; return }", want: []string{"value:0"}},
		{name: "nested unnamed", source: "package p\nfunc f() (value string) { inner := func() { return }; inner(); return }", want: []string{"value:0"}},
		{name: "nested named", source: "package p\nfunc f() (outer string) { inner := func() (inner string) { return }; _ = inner; return }", want: []string{"inner:0", "outer:0"}},
		{name: "imported", source: "package p\nimport \"fmt\"\nfunc f() (value string) { value = fmt.Sprint(1); return }", want: []string{"value:0"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, operation := range sourceBindingFacts(t, ".go", test.source) {
				for _, value := range operation.NamedReturns {
					declaration := value.Declaration
					got = append(got, fmt.Sprintf("%s:%d", declaration.Text, value.ReturnPosition))
					if operation.Text != "return" || len(operation.Returns) != 0 || declaration.EndByte > operation.StartByte || declaration.StartByte < operation.Owner.StartByte || test.source[declaration.StartByte:declaration.EndByte] != declaration.Text {
						t.Fatalf("invalid named return identity: %+v", operation)
					}
					for _, expression := range operation.Expressions {
						if expression.Text == declaration.Text {
							t.Fatal("named result impersonated a return-site expression")
						}
					}
				}
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("named slots=%v want=%v", got, test.want)
			}
		})
	}
}
