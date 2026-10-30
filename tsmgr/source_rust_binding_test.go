package tsmgr

import "testing"

// TestRustImplicitReturnSyntax admits callable tail values without confusing semicolons or nested blocks.
func TestRustImplicitReturnSyntax(t *testing.T) {
	for _, test := range []struct {
		name, body string
		want       int
	}{
		{"tail", "value", 1},
		{"semicolon", "value;", 0},
		{"nested block", "{ value }", 1},
		{"nested block statement", "{ value };", 0},
		{"tail comment", "value /* keep */", 1},
		{"if branch", "if ready { value } else { 0 }", 1},
		{"if statement", "if ready { value } else { 0 };", 0},
		{"if condition", "if value { 1 } else { 0 }", 0},
		{"if without else", "if ready { value }", 0},
		{"later value", "{ value }; 0", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			facts := sourceBindingFacts(t, ".rs", "fn run(value: i32) -> i32 { "+test.body+" }")
			count := 0
			for _, fact := range facts {
				if fact.Text == "value" && len(fact.Returns) == 1 {
					count++
				}
			}
			if count != test.want {
				t.Fatalf("tail return count=%d want=%d", count, test.want)
			}
		})
	}
}
