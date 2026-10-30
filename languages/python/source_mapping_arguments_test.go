package python

import "testing"

// TestMappingKeySyntaxRejectsRuntimeDecoding verifies only exact static keys become named argument slots.
func TestMappingKeySyntaxRejectsRuntimeDecoding(t *testing.T) {
	for _, test := range []struct {
		name, key, wantName string
	}{
		{"single", "'second'", "second"},
		{"triple", `"""second"""`, "second"},
		{"unicode", "'参数'", "参数"},
		{"raw", "r'second'", ""},
		{"escaped", `'sec\x6fnd'`, ""},
		{"dynamic", "key", ""},
		{"interpolated", `f"{key}"`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			want := test.wantName != ""
			source := "def f(value):\n    target(**{" + test.key + ": value})\n"
			facts, err := NewPythonExtractor().SourceOperationSpans("mapping.py", []byte(source))
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, fact := range facts {
				for _, call := range fact.Calls {
					found = true
					if len(call.Arguments) != 1 {
						t.Fatalf("unexpected arguments: %+v", call.Arguments)
					}
					arg := call.Arguments[0]
					if (!arg.Expanded) != want || arg.Name != test.wantName || want && (arg.Expression.Text != "value" || source[arg.Expression.StartByte:arg.Expression.EndByte] != "value") {
						t.Fatalf("static mapping capability mismatch: %+v", arg)
					}
				}
			}
			if !found {
				t.Fatal("mapping call missing")
			}
		})
	}
	if key, ok := sourceMappingKey(nil, nil); ok || key != "" {
		t.Fatal("nil syntax must not produce a keyword")
	}
}
