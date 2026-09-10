package edgemutation

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPrepareRejectsDuplicateOldKeysAcrossOperations(t *testing.T) {
	edge := &basetypes.Edge{From: "a", To: "b", Kind: basetypes.EdgeCalls}
	key := basetypes.EdgeKeyOf(edge)
	_, err := Prepare(basetypes.EdgeMutation{
		Replacements: []basetypes.EdgeReplacement{{OldKey: key, New: edge}},
		RemoveKeys:   []basetypes.EdgeKey{key},
	})
	if err == nil {
		t.Fatal("Prepare accepted a duplicate old key")
	}
}

func TestPrepareClonesReplacementAndUpsertValues(t *testing.T) {
	replacement := &basetypes.Edge{From: "a", To: "b", Kind: basetypes.EdgeCalls, Meta: map[string]any{"value": "replacement"}}
	upsert := &basetypes.Edge{From: "c", To: "d", Kind: basetypes.EdgeCalls, Meta: map[string]any{"value": "upsert"}}
	prepared, err := Prepare(basetypes.EdgeMutation{
		Replacements: []basetypes.EdgeReplacement{{OldKey: basetypes.EdgeKeyOf(replacement), New: replacement}},
		UpsertEdges:  []*basetypes.Edge{upsert},
	})
	if err != nil {
		t.Fatal(err)
	}
	replacement.Meta["value"] = "changed"
	upsert.Meta["value"] = "changed"
	if prepared.Replacements[0].New.Meta["value"] != "replacement" || prepared.UpsertEdges[0].Meta["value"] != "upsert" {
		t.Fatalf("prepared mutation aliases input: %#v", prepared)
	}
}

func TestValidateAllowsConvergingWrites(t *testing.T) {
	first := &basetypes.Edge{From: "a", To: "target", Kind: basetypes.EdgeCalls}
	second := &basetypes.Edge{From: "b", To: "target", Kind: basetypes.EdgeCalls}
	destination := &basetypes.Edge{From: "c", To: "d", Kind: basetypes.EdgeReferences}
	tests := []struct {
		name     string
		mutation basetypes.EdgeMutation
	}{
		{
			name: "converging replacements",
			mutation: basetypes.EdgeMutation{Replacements: []basetypes.EdgeReplacement{
				{OldKey: basetypes.EdgeKeyOf(first), New: destination},
				{OldKey: basetypes.EdgeKeyOf(second), New: destination},
			}},
		},
		{
			name: "replacement and upsert",
			mutation: basetypes.EdgeMutation{
				Replacements: []basetypes.EdgeReplacement{{OldKey: basetypes.EdgeKeyOf(first), New: destination}},
				UpsertEdges:  []*basetypes.Edge{destination},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := Validate(test.mutation); err != nil {
				t.Fatalf("Validate rejected deterministic converging writes: %v", err)
			}
		})
	}
}

func TestValidateAllowsDuplicateIdempotentUpserts(t *testing.T) {
	edge := &basetypes.Edge{From: "a", To: "b", Kind: basetypes.EdgeCalls}
	if err := Validate(basetypes.EdgeMutation{UpsertEdges: []*basetypes.Edge{edge, edge}}); err != nil {
		t.Fatalf("Validate rejected duplicate upserts: %v", err)
	}
}
