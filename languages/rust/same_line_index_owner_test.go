package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustSameLineIndexAccessKeepsCallableOwner checks read and write ownership.
func TestRustSameLineIndexAccessKeepsCallableOwner(t *testing.T) {
	const source = `fn first(values: &mut [i32]) { let _ = values[0]; values[0] = 1; } fn second(values: &mut [i32]) { let _ = values[1]; values[1] = 2; }`
	result, err := NewRustExtractor().Extract("index_owner.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	if owners["first"] == "" || owners["second"] == "" {
		t.Fatalf("owners=%v", owners)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Line != 1 || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) {
			continue
		}
		to := basetypes.ToNodeFromID(edge.To)
		if to.TypeName != "values[]" || (to.Name != "0" && to.Name != "1") {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceNone {
			t.Errorf("index receiver must remain uncertain: %+v", edge.Meta)
		}
		name := "first"
		if to.Name == "1" {
			name = "second"
		}
		if edge.From != owners[name] {
			t.Errorf("%s index %s from %q, want %q", edge.Kind, to.Name, edge.From, owners[name])
		}
		seen[name+":"+string(edge.Kind)] = true
	}
	for _, name := range []string{"first", "second"} {
		for _, kind := range []basetypes.EdgeKind{basetypes.EdgeReads, basetypes.EdgeWrites} {
			if !seen[name+":"+string(kind)] {
				t.Errorf("missing %s %s", name, kind)
			}
		}
	}
}

// TestRustGlobalIndexDoesNotClaimSameLineFunction checks top-level ownership.
func TestRustGlobalIndexDoesNotClaimSameLineFunction(t *testing.T) {
	const source = `const ITEM: i32 = [1, 2][0]; fn run() {}`
	result, err := NewRustExtractor().Extract("global_index.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Line == 1 {
			to := basetypes.ToNodeFromID(edge.To)
			if to.Name == "0" && to.TypeName == "[1, 2][]" {
				t.Errorf("global index assigned to a function: %+v", edge)
			}
		}
	}
}
