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
	type concurrentRecord struct {
		Items []string
		Next  *concurrentRecord
	}
	typed := &concurrentRecord{Items: []string{"original"}}
	typed.Next = typed
	source := map[string]any{"nested": map[string]any{"items": []string{"original"}}, "typed": typed}
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			for range 50 {
				copy := CloneMeta(source)
				copy["nested"].(map[string]any)["items"].([]string)[0] = "changed"
				cloned := copy["typed"].(*concurrentRecord)
				cloned.Items[0] = "changed"
				if cloned.Next != cloned {
					t.Error("concurrent typed copy lost its self-reference")
				}
			}
		})
	}
	workers.Wait()
	if source["nested"].(map[string]any)["items"].([]string)[0] != "original" || typed.Items[0] != "original" {
		t.Fatal("concurrent clone changed source metadata")
	}
}

type scalarMetadataRecord struct {
	Name  string
	Count int
	Fixed [2]string
}

// TestCloneMetaBulkValueSlices detaches scalar-only elements without losing named shapes or arrays.
func TestCloneMetaBulkValueSlices(t *testing.T) {
	source := []scalarMetadataRecord{{Name: "original", Count: 7, Fixed: [2]string{"one", "two"}}}
	cloned := CloneMeta(map[string]any{"left": source, "right": source})
	left := cloned["left"].([]scalarMetadataRecord)
	left[0].Count = 9
	left[0].Fixed[0] = "changed"
	want := []scalarMetadataRecord{{Name: "original", Count: 7, Fixed: [2]string{"one", "two"}}}
	if !reflect.DeepEqual(source, want) || !reflect.DeepEqual(cloned["right"], want) {
		t.Fatal("bulk copy retained source or sibling slice storage")
	}
}

// TestCloneMetaTypePlansIgnoreDynamicValues never mistakes a previously scalar interface for an immutable field.
func TestCloneMetaTypePlansIgnoreDynamicValues(t *testing.T) {
	type dynamicRecord struct{ Value any }
	CloneMeta(map[string]any{"record": dynamicRecord{Value: "first"}})
	source := map[string]string{"name": "original"}
	cloned := CloneMeta(map[string]any{"record": dynamicRecord{Value: source}})
	cloned["record"].(dynamicRecord).Value.(map[string]string)["name"] = "changed"
	if source["name"] != "original" {
		t.Fatal("type plan cached a concrete interface value instead of its mutable type")
	}
}
