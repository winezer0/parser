package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSReceiverReassignmentDemotesDeclaredType checks conditional type changes.
func TestTSReceiverReassignmentDemotesDeclaredType(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use(flag: boolean) {
  let item: Alpha = new Alpha();
  if (flag) { item = new Beta() as any; }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("reassigned-receiver.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && edge.Meta[basetypes.MetaReceiver] == "item" {
			if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceNone || edge.Meta[basetypes.MetaReceiverMayVary] != true {
				t.Fatalf("conditional reassignment claimed one receiver: %v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing reassigned receiver call")
}
