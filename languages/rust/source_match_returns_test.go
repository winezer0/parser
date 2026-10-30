package rust

import "testing"

// TestMatchTailReturns associates actual arm values with the callable while excluding guards and statements.
func TestMatchTailReturns(t *testing.T) {
	for _, test := range []struct {
		name, source string
		want         bool
	}{
		{"direct arm", "fn f(value:i32)->i32{match value {0=>0, _=>value}}", true},
		{"block arm", "fn f(value:i32)->i32{match value {0=>0, _=>{value}}}", true},
		{"explicit match", "fn f(value:i32)->i32{return match 0 {0=>0, _=>value};}", true},
		{"guard", "fn f(value:i32)->i32{match 0 {_ if value>0=>1, _=>0}}", false},
		{"scrutinee", "fn f(value:i32)->i32{match value {_=>0}}", false},
		{"terminated", "fn f(value:i32){match 0 {_=>value};}", false},
		{"later statement", "fn f(value:i32)->i32{match 0 {_=>value};0}", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			facts, err := NewRustExtractor().SourceOperationSpans("match.rs", []byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, operation := range facts {
				for _, value := range operation.Returns {
					found = found || value.Text == "value"
				}
			}
			if found != test.want {
				t.Fatalf("arm return=%v want %v", found, test.want)
			}
		})
	}
}
