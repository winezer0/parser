package graphcopy

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCloneEdgeDeepCopiesMutableValues(t *testing.T) {
	max := 2
	edge := &basetypes.Edge{
		From: "a", To: "b", Kind: basetypes.EdgeCalls,
		ArgCount: &basetypes.ArityRange{Min: 1, Max: &max},
		Vias:     []string{"ast"},
		Meta:     map[string]any{"nested": map[string]any{"items": []any{"first"}}},
	}
	cloned := CloneEdge(edge)
	cloned.ArgCount.Min = 9
	*cloned.ArgCount.Max = 10
	cloned.Vias[0] = "lsp"
	cloned.Meta["nested"].(map[string]any)["items"].([]any)[0] = "changed"
	if edge.ArgCount.Min != 1 || *edge.ArgCount.Max != 2 || edge.Vias[0] != "ast" || edge.Meta["nested"].(map[string]any)["items"].([]any)[0] != "first" {
		t.Fatalf("clone aliases source: source=%#v clone=%#v", edge, cloned)
	}
}

// TestCloneMetaIsolatesTypedReferenceContainers verifies rollback staging cannot alias source evidence.
func TestCloneMetaIsolatesTypedReferenceContainers(t *testing.T) {
	meta := map[string]any{"maps": []map[string]any{{"ref": "before"}}, basetypes.MetaCandidateEvidence: []basetypes.CandidateEvidence{{CandidateID: "before", Supports: []basetypes.CandidateSupport{{Reason: "before"}}}}}
	copy := CloneMeta(meta)
	copy["maps"].([]map[string]any)[0]["ref"] = "after"
	copy[basetypes.MetaCandidateEvidence].([]basetypes.CandidateEvidence)[0].Supports[0].Reason = "after"
	if meta["maps"].([]map[string]any)[0]["ref"] != "before" || meta[basetypes.MetaCandidateEvidence].([]basetypes.CandidateEvidence)[0].Supports[0].Reason != "before" {
		t.Fatal("typed reference containers alias the source")
	}
}
