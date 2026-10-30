package golang

import (
	"strings"
	"testing"
)

// TestForwardedReturnSlots distinguishes a whole multi-result call from scalar return expressions.
func TestForwardedReturnSlots(t *testing.T) {
	for _, test := range []struct {
		name, source string
		count        int
	}{
		{"unnamed", "func f() (string, error) { return pair() }", 2},
		{"grouped", "func f() (a, b string, err error) { return pair() }", 3},
		{"method", "type T struct{}; func (T) f() (string, error) { return pair() }", 2},
		{"parentheses", "func f() (string, error) { return (pair()) }", 2},
		{"multiline", "func f() (string, error) { return pair(\n) }", 2},
		{"comments", "func f() (string, /* type */ error) { return /* value */ pair() }", 2},
		{"single", "func f() string { return value() }", 0},
		{"single grouped", "func f() (a string) { return value() }", 0},
		{"explicit slots", "func f() (string, error) { return value(), nil }", 0},
		{"bare", "func f() (a, b string) { return }", 0},
		{"no result", "func f() { return }", 0},
		{"nested single", "func f() (string, error) { _ = func() string { return value() }; return pair() }", 2},
		{"nested multi", "func f() string { _ = func() (string, error) { return pair() }; return value() }", 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := []byte("package p\n" + test.source)
			facts, err := NewGoExtractor().SourceOperationSpans("forward.go", source)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, fact := range facts {
				for _, value := range fact.ForwardedReturns {
					found++
					if value.ResultCount != test.count || strings.Join(strings.Fields(value.Call.Text), "") != "pair()" || string(source[value.Call.StartByte:value.Call.EndByte]) != value.Call.Text {
						t.Fatalf("incorrect forwarding identity: %+v", value)
					}
					if len(fact.Returns) != 0 || len(fact.TransparentReturns) != 0 {
						t.Fatal("whole multi-result call also claims a scalar return slot")
					}
				}
			}
			if test.count == 0 && found != 0 || test.count != 0 && found != 1 {
				t.Fatalf("forwarded facts=%d, expected arity=%d", found, test.count)
			}
		})
	}
	if goDeclaredReturnArity(nil) != 0 {
		t.Fatal("nil syntax has a result arity")
	}
}

// TestForwardedCallOccurrences retains distinct calls and dynamic syntax without resolving targets.
func TestForwardedCallOccurrences(t *testing.T) {
	source := []byte("package p\nfunc f(target func() (string,error), flag bool) (a string, err error) { if flag { return target() }; return target() }")
	facts, err := NewGoExtractor().SourceOperationSpans("forward.go", source)
	if err != nil {
		t.Fatal(err)
	}
	positions := map[uint32]bool{}
	for _, fact := range facts {
		for _, value := range fact.ForwardedReturns {
			if value.Call.Text != "target()" || value.ResultCount != 2 || positions[value.Call.StartByte] {
				t.Fatalf("invalid forwarding occurrence: %+v", value)
			}
			positions[value.Call.StartByte] = true
		}
	}
	if len(positions) != 2 {
		t.Fatalf("distinct dynamic call occurrences=%d, want 2", len(positions))
	}
}
