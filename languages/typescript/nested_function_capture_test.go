package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSArrowDoesNotCaptureNestedFunctionOnlyUse keeps lexical captures local.
func TestTSArrowDoesNotCaptureNestedFunctionOnlyUse(t *testing.T) {
	src := []byte(`function outer(secret: string) {
  const callback = () => {
    const nested = function () { return secret; };
    return nested;
  };
  return callback;
}`)
	result, err := NewTypeScriptExtractor().Extract("nested-function-capture.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	outerID, innerID := "", ""
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindClosure {
			continue
		}
		if node.StartLine == 2 {
			outerID = node.ID
		}
		if node.StartLine == 3 {
			innerID = node.ID
		}
	}
	if outerID == "" || innerID == "" {
		t.Fatalf("closure identities outer=%q inner=%q", outerID, innerID)
	}
	innerCaptured := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.Meta[basetypes.MetaName] == "secret" {
			if edge.From == outerID {
				t.Fatalf("outer arrow claimed nested function capture: %#v", edge)
			}
			innerCaptured = innerCaptured || edge.From == innerID
		}
	}
	if !innerCaptured {
		t.Fatal("nested function did not capture secret")
	}
}

// TestTSFunctionExpressionOwnsCaptureAndCall tracks anonymous callable identity.
func TestTSFunctionExpressionOwnsCaptureAndCall(t *testing.T) {
	src := []byte("function outer(secret: string) {\n  const nested = function () { sink(secret); return secret; };\n  return nested;\n}")
	result, err := NewTypeScriptExtractor().Extract("function-expression.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 2 {
			closureID = node.ID
		}
	}
	if closureID == "" {
		t.Fatal("missing anonymous function closure")
	}
	var call, capture bool
	for _, edge := range result.Edges {
		if edge.From == closureID && edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			call = true
		}
		if edge.From == closureID && edge.Kind == basetypes.EdgeCaptures && edge.Meta[basetypes.MetaName] == "secret" {
			capture = true
		}
	}
	if !call || !capture {
		t.Fatalf("anonymous function call=%v capture=%v", call, capture)
	}
}
