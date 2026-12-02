package tsemitter_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
)

// TestGoNestedCallsKeepExactSourceSpans exercises real call-expression captures through NodeEmitter.
func TestGoNestedCallsKeepExactSourceSpans(t *testing.T) {
	const source = "package demo\nimport \"os/exec\"\nfunc run(cmd string) {\n\t_, _ = exec.Command(\"sh\", \"-c\", cmd).CombinedOutput()\n}\n"
	const inner = "exec.Command(\"sh\", \"-c\", cmd)"
	const outer = inner + ".CombinedOutput()"
	result, err := golang.NewGoExtractor().Extract("nested.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(source, outer)
	want := map[uint32]map[string]any{}
	for _, text := range []string{inner, outer} {
		want[uint32(start+len(text))] = map[string]any{
			"Type": "call_expression", "StartByte": uint32(start), "EndByte": uint32(start + len(text)),
			"StartLine": 4, "StartCol": 9, "EndLine": 4, "EndCol": 9 + len(text),
		}
	}
	seen := make(map[uint32]bool)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.SourceFile != "nested.go" || edge.Line != 4 || edge.SourceCol != 9 {
			continue
		}
		span, ok := edge.Meta[basetypes.MetaCallSourceSpan].(map[string]any)
		if !ok {
			t.Fatalf("real nested call lost its source span: %#v", edge.Meta)
		}
		end, ok := span["EndByte"].(uint32)
		if !ok || !reflect.DeepEqual(span, want[end]) || seen[end] {
			t.Fatalf("unexpected nested call span: got=%#v want=%#v seen=%t", span, want[end], seen[end])
		}
		seen[end] = true
		if fact, valid := basetypes.CallSourceSpanFromMeta(edge.Meta); !valid || fact.StartByte != uint32(start) || fact.EndByte != end || fact.Text != "" {
			t.Fatalf("real call span did not round-trip through the shared getter: %#v", fact)
		}
		probe := &basetypes.Edge{Kind: basetypes.EdgeCalls, SourceFile: edge.SourceFile, Line: edge.Line, SourceCol: edge.SourceCol}
		basetypes.EnsureCallSiteIdentity(probe)
		if edge.Meta[basetypes.MetaCallSiteID] != probe.Meta[basetypes.MetaCallSiteID] {
			t.Fatal("source-span emission changed the existing CallSiteID")
		}
	}
	if len(seen) != len(want) {
		t.Fatalf("nested source spans = %#v, want both exact ends %#v", seen, want)
	}
}
