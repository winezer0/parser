package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSObjectArrowIsCallable checks object literal arrow definitions.
func TestTSObjectArrowIsCallable(t *testing.T) {
	src := []byte("const service = { run: (value: number) => value + 1 };\nfunction outer(){ return service.run(1); }")
	result, err := NewTypeScriptExtractor().Extract("object.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	var parameter bool
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			found = true
			if node.ArgCount == nil || !node.ArgCount.Contains(1) {
				t.Fatalf("object callable arity=%#v", node.ArgCount)
			}
		}
		if node.Kind == basetypes.KindParam && node.Name == "value" {
			parameter = true
		}
	}
	if !found || !parameter {
		t.Fatalf("object arrow endpoints: callable=%v parameter=%v", found, parameter)
	}
}
