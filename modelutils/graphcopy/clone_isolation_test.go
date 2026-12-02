package graphcopy

import (
	"reflect"
	"sync"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCloneMetaSeparatesSiblingContainers preserves independent field ownership for native and named values.
func TestCloneMetaSeparatesSiblingContainers(t *testing.T) {
	for _, test := range []struct {
		name   string
		value  any
		mutate func(any)
	}{
		{name: "map", value: map[string]any{"items": []string{"original"}}, mutate: func(v any) { v.(map[string]any)["items"].([]string)[0] = "changed" }},
		{name: "interface_slice", value: []any{"original"}, mutate: func(v any) { v.([]any)[0] = "changed" }},
		{name: "string_slice", value: []string{"original"}, mutate: func(v any) { v.([]string)[0] = "changed" }},
		{name: "string_map", value: map[string]string{"key": "original"}, mutate: func(v any) { v.(map[string]string)["key"] = "changed" }},
		{name: "named_map", value: namedParticipantMap{"route": {{Expression: "original"}}}, mutate: func(v any) { v.(namedParticipantMap)["route"][0].Expression = "changed" }},
		{name: "named_slice", value: namedParticipants{{Expression: "original"}}, mutate: func(v any) { v.(namedParticipants)[0].Expression = "changed" }},
		{name: "named_pointer", value: namedMetadataFixture().Pointer, mutate: func(v any) { v.(namedMetadataPointer).Labels["key"][0] = "changed" }},
		{name: "candidates", value: []basetypes.CandidateEvidence{{CandidateID: "candidate", Supports: []basetypes.CandidateSupport{{Reason: "original"}}}}, mutate: func(v any) { v.([]basetypes.CandidateEvidence)[0].Supports[0].Reason = "changed" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := map[string]any{"left": test.value, "right": test.value}
			first, second := CloneMeta(source), CloneMeta(source)
			if !reflect.DeepEqual(first, source) {
				t.Fatal("clone changed types, values or container shape")
			}
			test.mutate(first["left"])
			if !reflect.DeepEqual(first["right"], test.value) || !reflect.DeepEqual(second, source) {
				t.Fatal("mutation escaped into a sibling field or separate clone")
			}
			if reflect.DeepEqual(first["left"], test.value) {
				t.Fatal("mutation fixture did not change the copied value")
			}
		})
	}
}

// TestCloneMetaClosesMutualCycles retains back references while independently copying sibling cycles.
func TestCloneMetaClosesMutualCycles(t *testing.T) {
	first, second := map[string]any{}, map[string]any{}
	first["next"], second["next"] = second, first
	source := map[string]any{"left": first, "right": first}
	cloned := CloneMeta(source)
	left := cloned["left"].(map[string]any)
	left["next"].(map[string]any)["next"].(map[string]any)["marker"] = "changed"
	if left["marker"] != "changed" {
		t.Fatal("mutual cycle did not close onto its copied ancestor")
	}
	if _, ok := cloned["right"].(map[string]any)["marker"]; ok {
		t.Fatal("separate sibling cycle reused a completed copy")
	}
	if _, ok := first["marker"]; ok {
		t.Fatal("cycle mutation escaped into source metadata")
	}
}

// TestCloneMetaConcurrentCalls keeps all recursion state local to one copy operation.
func TestCloneMetaConcurrentCalls(t *testing.T) {
	source := map[string]any{"nested": map[string]any{"items": []string{"original"}}}
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			for range 50 {
				copy := CloneMeta(source)
				copy["nested"].(map[string]any)["items"].([]string)[0] = "changed"
			}
		})
	}
	workers.Wait()
	if source["nested"].(map[string]any)["items"].([]string)[0] != "original" {
		t.Fatal("concurrent clone changed source metadata")
	}
}
