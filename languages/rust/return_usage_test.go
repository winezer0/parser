package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCallReturnUsage(t *testing.T) {
	tests := []struct {
		name, body, returnType, want string
	}{
		{"assigned", "let value = callee();", "", basetypes.ReturnUsageAssigned},
		{"discarded", "callee();", "", basetypes.ReturnUsageDiscarded},
		{"argument", "consume(callee());", "", basetypes.ReturnUsageArgument},
		{"condition", "if callee() > 0 {}", "", basetypes.ReturnUsageCondition},
		{"returned", "callee()", " -> i32", basetypes.ReturnUsageReturned},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte("fn callee() -> i32 { 1 }\nfn consume(value: i32) {}\nfn test()" + tt.returnType + " { " + tt.body + " }\n")
			result, err := NewRustExtractor().Extract("test.rs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			assertRustCallReturnUsage(t, result, "callee", tt.want)
		})
	}
}

func assertRustCallReturnUsage(t *testing.T, result *basetypes.ExtractionResult, target, want string) {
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
