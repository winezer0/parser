package typescript

import "testing"

// TestTypedResultIdentity keeps erased wrappers separate from executable combinations.
func TestTypedResultIdentity(t *testing.T) {
	for _, test := range []struct {
		expression string
		direct     bool
	}{
		{"target() as string", true},
		{"target() satisfies string", true},
		{"target()!", true},
		{"<string>target()", true},
		{"(target() as string) + suffix", false},
	} {
		t.Run(test.expression, func(t *testing.T) {
			source := []byte("const received = " + test.expression + ";")
			facts, err := NewTypeScriptExtractor().SourceOperationSpans("typed.ts", source)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, fact := range facts {
				for _, result := range fact.Results {
					found = true
					if result.Call.Text != "target()" || result.Target.Text != "received" || string(source[result.Call.StartByte:result.Call.EndByte]) != result.Call.Text {
						t.Fatalf("lost executable identity: %+v", result)
					}
				}
			}
			if found != test.direct {
				t.Fatalf("direct result=%v, want %v", found, test.direct)
			}
		})
	}
	if sourceTypedValue(nil) != nil {
		t.Fatal("nil syntax changed identity")
	}
}
