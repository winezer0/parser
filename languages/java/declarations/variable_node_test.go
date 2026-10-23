package declarations_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestJavaLocalVariableEmitted verifies local variable declaration generates KindVariable node
func TestJavaLocalVariableEmitted(t *testing.T) {
	src := []byte(`class App {
    void run() {
        var cmd = "ls";
        String mode = "fast";
    }
}
`)
	extractor := java.NewJavaExtractor()
	result, err := extractor.Extract("Test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundVar bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable && n.Name == "cmd" {
			foundVar = true
			// Verify ID format is correct
			parsed := basetypes.ToNodeFromID(n.ID)
			if parsed.NodeKind != basetypes.KindVariable {
				t.Errorf("expected KindVariable, got %s", parsed.NodeKind)
			}
			break
		}
	}
	if !foundVar {
		t.Error("expected KindVariable node for 'cmd' local variable")
	}
}
