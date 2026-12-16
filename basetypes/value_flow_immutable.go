package basetypes

import (
	"encoding/json"
	"hash/maphash"
	"slices"
)

// valueFlowDiagnosticSet owns immutable diagnostics shared by detached graph snapshots.
// Its unexported storage is never returned to callers.
type valueFlowDiagnosticSet struct {
	items []StageDiagnostic
}

// IsFrozenValueFlowDiagnostics identifies immutable metadata safe to share in
// detached snapshots. The concrete type remains private to prevent reassignment
// through a shared pointer by metadata consumers.
func IsFrozenValueFlowDiagnostics(value any) bool {
	_, ok := value.(*valueFlowDiagnosticSet)
	return ok
}

// MarshalJSON preserves the existing diagnostic array wire representation.
func (set *valueFlowDiagnosticSet) MarshalJSON() ([]byte, error) {
	if set == nil {
		return []byte("null"), nil
	}
	return json.Marshal(set.items)
}

// FreezeValueFlowDiagnostics interns equal diagnostic sequences within one extraction.
// Subsequent readers receive copies; mutations must replace the metadata value.
func FreezeValueFlowDiagnostics(nodes []*Node) error {
	seed := maphash.MakeSeed()
	sets := make(map[uint64][]*valueFlowDiagnosticSet)
	for _, node := range nodes {
		if node == nil || node.Meta[MetaValueFlowDiagnostics] == nil {
			continue
		}
		items, err := ValueFlowDiagnostics(node)
		if err != nil {
			return err
		}
		var hash uint64
		for _, item := range items {
			hash = hash*31 + maphash.Comparable(seed, item)
		}
		var selected *valueFlowDiagnosticSet
		for _, candidate := range sets[hash] {
			if (candidate.items == nil) == (items == nil) && slices.Equal(candidate.items, items) {
				selected = candidate
				break
			}
		}
		if selected == nil {
			selected = &valueFlowDiagnosticSet{items: items}
			sets[hash] = append(sets[hash], selected)
		}
		node.Meta[MetaValueFlowDiagnostics] = selected
	}
	return nil
}
