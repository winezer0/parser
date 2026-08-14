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
	if len(writes) != 1 || writes[0].receiver != "input" || writes[0].name != "value" || writes[0].line != 2 {
		t.Fatalf("writes = %#v, want the assignment left-hand side", writes)
	}
	if len(reads) != 1 || reads[0].receiver != "input" || reads[0].name != "other" || reads[0].line != 2 {
		t.Fatalf("reads = %#v, want the assignment right-hand side", reads)
	}
}
