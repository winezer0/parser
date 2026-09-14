package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCallReturnUsage(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"assigned", "const value = callee();", basetypes.ReturnUsageAssigned},
		{"discarded", "callee();", basetypes.ReturnUsageDiscarded},
		{"argument", "consume(callee());", basetypes.ReturnUsageArgument},
		{"condition", "if (callee()) {}", basetypes.ReturnUsageCondition},
		{"returned", "return callee();", basetypes.ReturnUsageReturned},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte("function callee(): unknown { return 1; }\nfunction consume(value: unknown): void {}\nfunction test(): unknown { " + tt.body + " }\n")
			result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			assertTSCallReturnUsage(t, result, "callee", tt.want)
		})
	}
}

func assertTSCallReturnUsage(t *testing.T, result *basetypes.ExtractionResult, target, want string) {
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
