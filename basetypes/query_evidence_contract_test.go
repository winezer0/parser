package basetypes

import (
	"reflect"
	"testing"
)

// TestQueryEvidenceContract pins transport values and rejects persisted-only states.
func TestQueryEvidenceContract(t *testing.T) {
	want := []QueryResolutionState{"resolved", "potential", "unresolved"}
	if got := QueryResolutionStates(); !reflect.DeepEqual(got, want) {
		t.Fatalf("states=%v, want=%v", got, want)
	}
	for _, state := range append(want, "", "ambiguous", "external") {
		t.Run(string(state), func(t *testing.T) {
			if got := IsQueryResolutionState(state); got != (state == "resolved" || state == "potential" || state == "unresolved") {
				t.Fatalf("state=%q valid=%v", state, got)
			}
		})
	}
	states := QueryResolutionStates()
	states[0] = "invalid"
	if QueryResolutionStates()[0] != QueryStateResolved || GapAccessValueFlowUnproven != "access_value_flow_unproven" {
		t.Fatal("shared evidence contract mutated")
	}
}
