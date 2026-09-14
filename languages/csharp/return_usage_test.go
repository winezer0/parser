package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCallReturnUsage(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"assigned", "var value = Callee();", basetypes.ReturnUsageAssigned},
		{"discarded", "Callee();", basetypes.ReturnUsageDiscarded},
		{"argument", "Consume(Callee());", basetypes.ReturnUsageArgument},
		{"condition", "if (Callee() > 0) {}", basetypes.ReturnUsageCondition},
		{"returned", "return Callee();", basetypes.ReturnUsageReturned},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte("class Demo { static int Callee() => 1; static void Consume(int value) {} static int Test() { " + tt.body + " return 0; } }\n")
			result, err := NewCSharpExtractor().Extract("test.cs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			assertCSharpCallReturnUsage(t, result, "Callee", tt.want)
		})
	}
}

func assertCSharpCallReturnUsage(t *testing.T, result *basetypes.ExtractionResult, target, want string) {
	t.Helper()
	for _, edge := range result.Edges {
		to := basetypes.ToNodeFromID(edge.To)
		if edge.Kind == basetypes.EdgeCalls && (to.Name == target || to.Method == target) {
			if got := edge.MetaReturnUsage(); got != want {
				t.Fatalf("return usage = %q, want %q", got, want)
			}
			return
		}
	}
	t.Fatalf("call edge to %q not found", target)
}
