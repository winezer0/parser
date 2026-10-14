package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoSameLineTypeAndValueReferencesKeepCallableOwners checks exact source ownership.
func TestGoSameLineTypeAndValueReferencesKeepCallableOwners(t *testing.T) {
	const source = `package sample
type Alpha struct{}
type Beta struct{}
const SHARED_TOKEN = 1
func target() {}
func sink(value int) {}
func first(a int) { _ = Alpha{}; sink(a); _ = target; _ = SHARED_TOKEN } func second(b int) { _ = Beta{}; sink(b); _ = target; _ = SHARED_TOKEN }
`
	result, err := NewGoExtractor().Extract("same-line-reference.go", []byte(source), nil)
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
		t.Fatalf("missing callable nodes: %v", owners)
	}
	wantInstantiations := map[string]string{"Alpha": owners["first"], "Beta": owners["second"]}
	wantValueReads := map[string]string{"a": owners["first"], "b": owners["second"]}
	wantFnValueRefs := map[string]string{"first": owners["first"], "second": owners["second"]}
	wantConstValueRefs := map[string]string{"first": owners["first"], "second": owners["second"]}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeInstantiates {
			name := basetypes.ToNodeFromID(edge.To).Name
			if owner, ok := wantInstantiations[name]; ok {
				if edge.From != owner {
					t.Errorf("instantiates %s owner=%q, want %q", name, edge.From, owner)
				}
				delete(wantInstantiations, name)
			}
		}
		if edge.Kind == basetypes.EdgeReads {
			name := basetypes.ToNodeFromID(edge.To).Name
			if owner, ok := wantValueReads[name]; ok {
				if edge.From != owner {
					t.Errorf("value read %s owner=%q, want %q", name, edge.From, owner)
				}
				delete(wantValueReads, name)
			}
		}
		if edge.Kind == basetypes.EdgeReferences && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaCallbackCandidate && basetypes.ToNodeFromID(edge.To).Name == "target" {
			for name, owner := range wantFnValueRefs {
				if edge.From == owner {
					delete(wantFnValueRefs, name)
				}
			}
		}
		if edge.Kind == basetypes.EdgeReads && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaValueRefCandidate && basetypes.ToNodeFromID(edge.To).Name == "SHARED_TOKEN" {
			for name, owner := range wantConstValueRefs {
				if edge.From == owner {
					delete(wantConstValueRefs, name)
				}
			}
		}
	}
	if len(wantInstantiations) != 0 || len(wantValueReads) != 0 || len(wantFnValueRefs) != 0 || len(wantConstValueRefs) != 0 {
		t.Errorf("missing references: instantiates=%v value reads=%v function values=%v constant values=%v", wantInstantiations, wantValueReads, wantFnValueRefs, wantConstValueRefs)
	}
}
