package kotlin

import "testing"

// TestExplicitReturnOwnership preserves named and anonymous functions while excluding nonlocal lambda returns.
func TestExplicitReturnOwnership(t *testing.T) {
	for _, test := range []struct {
		name, source string
		want         bool
	}{
		{"named", "fun f(value: String): String { return value }", true},
		{"anonymous", "fun f() { val inner = fun(value: String): String { return value } }", true},
		{"lambda", "fun f(value: String): String { run { return value } }", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			facts, err := NewKotlinExtractor().SourceOperationSpans("owner.kt", []byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, fact := range facts {
				if fact.Text == "return value" {
					found = true
					if got := len(fact.Returns) != 0; got != test.want {
						t.Fatalf("return ownership=%t, want %t: %+v", got, test.want, fact)
					}
					if test.want && (len(fact.Returns) != 1 || fact.Returns[0].Text != "value") {
						t.Fatalf("return expression identity lost: %+v", fact.Returns)
					}
				}
			}
			if !found {
				t.Fatal("explicit return operation missing")
			}
		})
	}
}
