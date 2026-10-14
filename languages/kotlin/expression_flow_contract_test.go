package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinFullOnlyExpressionSources keeps both operands through expression forms.
func TestKotlinFullOnlyExpressionSources(t *testing.T) {
	const source = `fun consume(value: Int) {}
fun combine(a: Int, b: Int, flag: Boolean) {
 val sum = a + b
 val product = a * b
 val equal = a == b
 val chosen = if (flag) a else b
 val fallback = a ?: b
 val selected = when (a) { 1 -> b; else -> a }
 consume(value = a)
}`
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewKotlinExtractorWithOptions(opts).Extract("Expressions.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, node := range result.Nodes {
		if node != nil && (node.Kind == basetypes.KindParam || node.Kind == basetypes.KindLocal) {
			ids[node.Name] = node.ID
		}
	}
	for _, name := range []string{"a", "b", "flag", "sum", "product", "equal", "chosen", "fallback", "selected"} {
		if ids[name] == "" {
			t.Fatalf("missing %s node", name)
		}
	}
	want := map[string]bool{}
	for _, target := range []string{"sum", "product", "equal", "chosen", "fallback", "selected"} {
		for _, source := range []string{"a", "b"} {
			want[source+"->"+target] = false
		}
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		for source, sourceID := range ids {
			if edge.From != sourceID {
				continue
			}
			for target, targetID := range ids {
				if edge.To == targetID {
					if _, ok := want[source+"->"+target]; ok {
						want[source+"->"+target] = true
					}
				}
			}
		}
	}
	for relation, found := range want {
		if !found {
			t.Errorf("missing full-only value flow %s", relation)
		}
	}
}

// TestKotlinParenthesizedCallEvidence retains call arguments and result identity.
func TestKotlinParenthesizedCallEvidence(t *testing.T) {
	const source = `fun take(value: Int): Int = value
fun run(a: Int) {
 val copy = (a)
 val result = (take((a)))
 val chosen = if (a > 0) take(a) else take(0)
}`
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewKotlinExtractorWithOptions(opts).Extract("Parenthesized.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var paramID, copyID, resultID string
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindParam && node.Name == "a" {
			paramID = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == "copy" {
			copyID = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == "result" {
			resultID = node.ID
		}
	}
	if paramID == "" || copyID == "" || resultID == "" {
		t.Fatalf("missing call graph nodes: %q %q %q", paramID, copyID, resultID)
	}
	var copyFlow, callArg bool
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == paramID && edge.To == copyID && edge.Line == 3 {
			copyFlow = true
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == paramID && (edge.Line == 4 || edge.Line == 5) {
			callArg = true
		}
	}
	if !copyFlow || !callArg {
		t.Fatalf("parenthesized copy=%t call argument=%t", copyFlow, callArg)
	}
}
