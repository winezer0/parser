package basetypes

import "testing"

// TestHasLexicalStorageBinding separates uncertain values from absent or dynamic declarations.
func TestHasLexicalStorageBinding(t *testing.T) {
	for _, test := range []struct {
		name, state, kind string
		dynamic           bool
		declaration       LexicalPosition
		want              bool
	}{
		{"bound variable", LexicalBound, LexicalVariable, false, LexicalPosition{Line: 2, Column: 3}, true},
		{"unknown variable", LexicalUnknown, LexicalVariable, false, LexicalPosition{Line: 2, Column: 3}, true},
		{"parameter", LexicalUninitialized, LexicalParameter, false, LexicalPosition{Line: 2, Column: 3}, true},
		{"absent", LexicalAbsent, LexicalVariable, false, LexicalPosition{Line: 2, Column: 3}, false},
		{"dynamic", LexicalUnknown, LexicalVariable, true, LexicalPosition{Line: 2, Column: 3}, false},
		{"unknown declaration", LexicalUnknown, LexicalVariable, false, LexicalPosition{}, false},
		{"import", LexicalBound, LexicalImport, false, LexicalPosition{Line: 2, Column: 3}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			lookup := LexicalLookup{State: test.state, Dynamic: test.dynamic, Binding: LexicalBindingFact{Kind: test.kind, Declaration: test.declaration}}
			if got := HasLexicalStorageBinding(lookup); got != test.want {
				t.Fatalf("storage binding=%t want=%t", got, test.want)
			}
		})
	}
}
