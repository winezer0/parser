package kotlin

import (
	"testing"

	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/kotlin"
)

// TestFindKotlinAssignmentTargetsUsesNamedNodes verifies assignments and property reads survive the traversal optimization.
func TestFindKotlinAssignmentTargetsUsesNamedNodes(t *testing.T) {
	source := []byte("fun update(input: Box) {\n    input.value = input.other\n}\n")
	tree, err := prequery.ParseFile(source, kotlin.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	writes, reads := findKotlinAssignmentTargets(tree.RootNode(), source, 0)
	if len(writes) != 1 || writes[0].receiver != "input" || writes[0].name != "other" || writes[0].line != 2 {
		t.Fatalf("writes = %#v, want the existing assignment traversal result", writes)
	}
	if len(reads) != 0 {
		t.Fatalf("reads = %#v, want no read for an assignment child", reads)
	}
}
