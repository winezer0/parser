package python

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

// TestPythonDynamicCallsRetainUnresolvedEvidence checks two dynamic call shapes.
func TestPythonDynamicCallsRetainUnresolvedEvidence(t *testing.T) {
	const source = "def invoke(table, key, obj):\n    table['run']()\n    getattr(obj, key)()\n    table[\"stop\"]()\n"
	result, err := NewPythonExtractor().Extract("dynamic.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]basetypes.DynamicCallFact{
		2: {Mechanism: basetypes.DynamicMechanismDynamicProperty, Key: "run", KeyKind: basetypes.DynamicKeyLiteral, Receiver: "table"},
		3: {Mechanism: basetypes.DynamicMechanismReflection, Key: "key", KeyKind: basetypes.DynamicKeyConstant, Receiver: "obj"},
		4: {Mechanism: basetypes.DynamicMechanismDynamicProperty, Key: "stop", KeyKind: basetypes.DynamicKeyLiteral, Receiver: "table"},
	}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] == nil {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		expected, ok := want[edge.Line]
		if !ok {
			t.Errorf("unexpected dynamic call: %+v", edge)
			continue
		}
		if fact.Mechanism != expected.Mechanism || fact.Key != expected.Key || fact.KeyKind != expected.KeyKind || fact.Receiver != expected.Receiver {
			t.Errorf("line %d fact=%+v, want %+v", edge.Line, fact, expected)
		}
		if !basetypes.IsUnresolvedTarget(edge.To) || edge.Origin != basetypes.OriginSpeculative {
			t.Errorf("line %d target=%+v", edge.Line, edge)
		}
		seen[edge.Line]++
	}
	if seen[2] != 1 || seen[3] != 1 || seen[4] != 1 {
		t.Errorf("dynamic calls=%v, want one on each line", seen)
	}
}

// TestPythonDynamicExpressionBound checks bounded persisted call evidence.
func TestPythonDynamicExpressionBound(t *testing.T) {
	source := "def invoke(table):\n    table['" + strings.Repeat("x", 600) + "']()\n"
	result, err := NewPythonExtractor().Extract("large_dynamic.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] == nil {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if len(fact.Expression) != 512 {
			t.Errorf("dynamic expression length=%d, want 512", len(fact.Expression))
		}
		return
	}
	t.Fatal("missing dynamic call evidence")
}

// TestPythonDynamicKeyRejectsExpression checks nonidentifier key evidence.
func TestPythonDynamicKeyRejectsExpression(t *testing.T) {
	key, kind := normalizeDynamicKey("left + right")
	if key != "left + right" || kind != basetypes.DynamicKeyUnknown {
		t.Errorf("key=%q kind=%q", key, kind)
	}
}

// TestPythonDynamicKeyForms checks literal escaping and identifier evidence.
func TestPythonDynamicKeyForms(t *testing.T) {
	cases := []struct {
		raw, key string
		kind     basetypes.DynamicKeyKind
	}{
		{"'it\\'s'", "it's", basetypes.DynamicKeyLiteral},
		{"\"run\"", "run", basetypes.DynamicKeyLiteral},
		{"_CALL2", "_CALL2", basetypes.DynamicKeyConstant},
		{"9bad", "9bad", basetypes.DynamicKeyUnknown},
		{"", "", basetypes.DynamicKeyUnknown},
	}
	for _, tc := range cases {
		key, kind := normalizeDynamicKey(tc.raw)
		if key != tc.key || kind != tc.kind {
			t.Errorf("key %q => %q/%q, want %q/%q", tc.raw, key, kind, tc.key, tc.kind)
		}
	}
}
