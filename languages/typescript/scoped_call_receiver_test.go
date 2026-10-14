package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSTypedCallReceiverRespectsFunctionScope keeps same-name locals independent.
func TestTSTypedCallReceiverRespectsFunctionScope(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function first() {
  const item: Alpha = new Alpha();
  item.run();
}
function second() {
  const item: Beta = new Beta();
  item.run();
}`)
	assertTSTypedCallLines(t, "scoped-call.ts", src, "item", map[int]string{5: "Alpha", 9: "Beta"})
}

// TestTSTypedCallReceiverRespectsParameterAndUntypedShadow checks visible evidence.
func TestTSTypedCallReceiverRespectsParameterAndUntypedShadow(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
const item: Alpha = new Alpha();
function typed(item: Alpha) { item.run(); }
function unknown(item: any) { item.run(); }
function visible() { item.run(); }`)
	assertTSTypedCallLines(t, "parameter-shadow.ts", src, "item", map[int]string{3: "Alpha", 4: "any", 5: "Alpha"})
}

// TestTSThisFieldCallUsesEnclosingClass checks duplicate class names across scopes.
func TestTSThisFieldCallUsesEnclosingClass(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function one() {
  class Box {
    private item: Alpha;
    go() { this.item.run(); }
  }
}
function two() {
  class Box {
    private item: Beta;
    go() { this.item.run(); }
  }
}`)
	assertTSTypedCallLines(t, "duplicate-class-field-call.ts", src, "this.item", map[int]string{6: "Alpha", 12: "Beta"})
}

func assertTSTypedCallLines(t *testing.T, path string, src []byte, receiver string, want map[int]string) {
	t.Helper()
	result, err := NewTypeScriptExtractor().Extract(path, src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaReceiver] != receiver {
			continue
		}
		if expected, ok := want[edge.Line]; ok {
			if edge.Meta[basetypes.MetaReceiverType] != expected {
				t.Errorf("line %d receiver type = %v, want %s", edge.Line, edge.Meta[basetypes.MetaReceiverType], expected)
			}
			seen[edge.Line] = true
		}
	}
	for line := range want {
		if !seen[line] {
			t.Errorf("missing member call on line %d", line)
		}
	}
}

// TestTSUnionReceiverDoesNotClaimOneClass keeps non-unique types unresolved.
func TestTSUnionReceiverDoesNotClaimOneClass(t *testing.T) {
	src := []byte("class Alpha { run(): void {} }\nclass Beta { run(): void {} }\nfunction use(item: Alpha | Beta) { item.run(); }")
	result, err := NewTypeScriptExtractor().Extract("union-call.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 3 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceNone || edge.Meta[basetypes.MetaReceiverType] != "Alpha | Beta" {
				t.Fatalf("union receiver evidence = %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing union receiver call")
}
