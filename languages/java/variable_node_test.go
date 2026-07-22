package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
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
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("Test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundVar bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable && n.Name == "cmd" {
			foundVar = true
			// Verify ID format is correct
			parsed := basetypes.ParseUnifiedNodeID(n.ID)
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
