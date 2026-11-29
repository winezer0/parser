package graphrelations

import (
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// frozenPersistedNormalizedCopy preserves the complete pre-H22 normalized shallow-copy operation.
func frozenPersistedNormalizedCopy(edge *basetypes.Edge) *basetypes.Edge {
	if edge == nil {
		return nil
	}
	copy := *edge
	if edge.Meta != nil {
		copy.Meta = make(map[string]any, len(edge.Meta))
		for key, value := range edge.Meta {
			copy.Meta[key] = value
		}
	}
	copy.NormalizeEdge()
	copy.Vias = basetypes.NormalizeVias(copy.Vias)
	basetypes.NormalizeEdgeLocation(&copy)
	return &copy
}

// frozenPersistedDedup preserves the complete original persisted-edge deduplication.
func frozenPersistedDedup(edges []*basetypes.Edge) []*basetypes.Edge {
	if len(edges) < 2 {
		return edges
	}
	positions := make(map[basetypes.EdgeKey]int, len(edges))
	out := make([]*basetypes.Edge, 0, len(edges))
	cloned := make([]bool, 0, len(edges))
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		normalized := frozenPersistedNormalizedCopy(edge)
		key := basetypes.EdgeKeyOf(normalized)
		if pos, ok := positions[key]; ok {
			if !cloned[pos] {
				out[pos] = frozenPersistedNormalizedCopy(out[pos])
				cloned[pos] = true
			}
			basetypes.MergeDuplicateEdge(out[pos], normalized)
			continue
		}
		positions[key] = len(out)
		out = append(out, edge)
		cloned = append(cloned, false)
	}
	return out
}

// persistedCopyRawEdge supplies all edge fields and deliberately unnormalized evidence.
func persistedCopyRawEdge(line int) *basetypes.Edge {
	arity := basetypes.ExactArity(2)
	return &basetypes.Edge{
		From: (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "Caller", FilePath: "caller.go", ScopeID: "scope", IsResolved: true}).ToNodeID(),
		To:   (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "Run", TypeName: "Worker", FilePath: "target.go", ScopeID: "scope", IsResolved: true}).ToNodeID(),
		Kind: basetypes.EdgeCalls, SourceFile: " dir\\caller.go ", Line: line, SourceCol: 4,
		ArgCount: &arity, Vias: []string{" z ", "a", "a", ""}, Alias: "observed-alias", CrossRepo: true,
		TargetModuleClass: basetypes.ModuleLocalProject, ResolutionState: basetypes.ResolutionResolved,
		TargetRelation: basetypes.RelationSameProject, ResolutionEvidence: basetypes.EvidenceLexicalScope,
		CallBoundaryKind: basetypes.CallBoundaryRPC,
		Meta:             map[string]any{basetypes.MetaResolverReason: nil, "nested": map[string]any{"value": []any{"original"}}},
	}
}

// persistedCopyFixture builds isolated batches while preserving deliberate pointer sharing.
func persistedCopyFixture(mode string) []*basetypes.Edge {
	first, second, third := persistedCopyRawEdge(1), persistedCopyRawEdge(1), persistedCopyRawEdge(2)
	switch mode {
	case "nil":
		return nil
	case "empty":
		return []*basetypes.Edge{}
	case "single":
		first.Line = -1
		return []*basetypes.Edge{first}
	case "single nil":
		return []*basetypes.Edge{nil}
	case "nil entries":
		return []*basetypes.Edge{nil, first, nil, third}
	case "unique":
		second.Line = 3
		return []*basetypes.Edge{first, second, third}
	case "same pointer":
		return []*basetypes.Edge{first, third, first, first}
	case "shared metadata":
		second.Meta, third.Meta = first.Meta, first.Meta
		first.Origin, second.Origin = basetypes.OriginSpeculative, basetypes.OriginASTResolved
		return []*basetypes.Edge{first, third, second}
	case "evidence":
		first.Origin, second.Origin = basetypes.OriginSpeculative, basetypes.OriginASTResolved
		second.Vias = []string{"second", "a"}
		second.Meta[basetypes.MetaCandidateEvidence] = []basetypes.CandidateEvidence{{CandidateID: first.To,
			Supports: []basetypes.CandidateSupport{{Origin: basetypes.OriginASTResolved, MatchType: basetypes.CandidateMatchName}}}}
		return []*basetypes.Edge{first, third, second, first}
	case "normalized location":
		first.Line, second.Line = -1, 0
		second.SourceFile = "dir/caller.go"
		third.SourceFile = "UNRS::synthetic"
		return []*basetypes.Edge{first, second, third}
	case "targets":
		var out []*basetypes.Edge
		for _, target := range []string{first.To,
			(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "Unknown", ScopeID: "scope"}).ToNodeID(),
			(basetypes.ToNode{Name: "EmptyKind", IsResolved: true}).ToNodeID(), "NODE::malformed", ""} {
			edge := persistedCopyRawEdge(1)
			edge.To, edge.Origin = target, basetypes.OriginASTInferredFallback
			out = append(out, edge, edge)
		}
		return out
	case "slots":
		var out []*basetypes.Edge
		for _, value := range []any{1, "1", json.Number("1"), 2} {
			edge := persistedCopyRawEdge(1)
			edge.Kind = basetypes.EdgeArgOf
			edge.Meta[basetypes.MetaArgIndex], edge.Meta[basetypes.MetaArgumentName] = value, "name"
			out = append(out, edge)
		}
		for _, kind := range []basetypes.EdgeKind{basetypes.EdgeReturns, basetypes.EdgeTypeCandidate} {
			for _, slot := range []any{1, int64(1), float64(2), json.Number("2")} {
				edge := persistedCopyRawEdge(1)
				edge.Kind = kind
				edge.Meta[basetypes.MetaReturnPosition] = slot
				edge.Meta[basetypes.MetaTypeCandidateRole] = string(basetypes.TypeCandidateReturn)
				out = append(out, edge)
			}
		}
		return out
	case "opaque":
		first.Meta["opaque"] = struct{ Code int }{7}
		second.Meta["opaque"] = []int{2, 3}
		third.Kind = basetypes.EdgeArgOf
		third.Meta[basetypes.MetaArgIndex] = map[string]int{"slot": 1}
		third.Meta[basetypes.MetaArgumentName] = []string{"opaque", "name"}
		return []*basetypes.Edge{first, second, third, third}
	default:
		panic("unknown persisted-copy fixture mode")
	}
}

// persistedInputPositions describes output aliasing without comparing unrelated allocation addresses.
func persistedInputPositions(input []*basetypes.Edge, edge *basetypes.Edge) []int {
	var positions []int
	for i, candidate := range input {
		if candidate == edge {
			positions = append(positions, i)
		}
	}
	return positions
}

// assertPersistedCopyParity checks complete ordered output, input side effects and alias ownership.
func assertPersistedCopyParity(t *testing.T, fixture func() []*basetypes.Edge) {
	t.Helper()
	wantInput, gotInput := fixture(), fixture()
	want, got := frozenPersistedDedup(wantInput), DeduplicatePersistedEdges(gotInput)
	if !reflect.DeepEqual(want, got) || !reflect.DeepEqual(wantInput, gotInput) {
		t.Fatalf("full dedup output or input differs: old count=%d new count=%d", len(want), len(got))
	}
	for i := range want {
		if !reflect.DeepEqual(persistedInputPositions(wantInput, want[i]), persistedInputPositions(gotInput, got[i])) {
			t.Fatalf("output %d changed original-pointer ownership", i)
		}
		if want[i] == nil {
			continue
		}
		if want[i].Meta != nil {
			want[i].Meta["after-output"] = i
			got[i].Meta["after-output"] = i
		}
		if len(want[i].Vias) != 0 {
			want[i].Vias[0], got[i].Vias[0] = "after-output", "after-output"
		}
		if want[i].ArgCount != nil {
			want[i].ArgCount.Min, got[i].ArgCount.Min = 99, 99
		}
	}
	if !reflect.DeepEqual(wantInput, gotInput) {
		t.Fatal("output mutations changed metadata, vias or arity ownership")
	}
}

// TestPersistedEdgeCopyEquivalence covers every old short path and normalized identity family.
func TestPersistedEdgeCopyEquivalence(t *testing.T) {
	for _, mode := range []string{"nil", "empty", "single", "single nil", "nil entries", "unique",
		"same pointer", "shared metadata", "evidence", "normalized location", "targets", "slots", "opaque"} {
		t.Run(mode, func(t *testing.T) {
			assertPersistedCopyParity(t, func() []*basetypes.Edge { return persistedCopyFixture(mode) })
		})
	}
}

// persistedSlotStringer changes the source map after the old normalized copy has snapshotted it.
type persistedSlotStringer struct {
	owner map[string]any
	calls int
}

// String mutates a later identity slot to expose premature formatting before fallback.
func (slot *persistedSlotStringer) String() string {
	slot.calls++
	slot.owner[basetypes.MetaArgumentName] = "after"
	return "1"
}

// persistedStringerFixture needs the original shallow-copy order to merge its two observations.
func persistedStringerFixture() []*basetypes.Edge {
	first, second := persistedCopyRawEdge(1), persistedCopyRawEdge(1)
	first.Kind, second.Kind = basetypes.EdgeArgOf, basetypes.EdgeArgOf
	first.Meta = map[string]any{basetypes.MetaArgumentName: "before"}
	first.Meta[basetypes.MetaArgIndex] = &persistedSlotStringer{owner: first.Meta}
	second.Meta = map[string]any{basetypes.MetaArgIndex: 1, basetypes.MetaArgumentName: "before"}
	return []*basetypes.Edge{first, second}
}

// TestPersistedEdgeCopyStringerSnapshot preserves formatting side effects and fallback timing.
func TestPersistedEdgeCopyStringerSnapshot(t *testing.T) {
	assertPersistedCopyParity(t, persistedStringerFixture)
	input := persistedStringerFixture()
	got := DeduplicatePersistedEdges(input)
	if len(got) != 1 || input[0].Meta[basetypes.MetaArgumentName] != "after" || got[0].Meta[basetypes.MetaArgumentName] != "after" {
		t.Fatalf("Stringer snapshot timing changed: output count=%d", len(got))
	}
	if calls := input[0].Meta[basetypes.MetaArgIndex].(*persistedSlotStringer).calls; calls != 1 {
		t.Fatalf("Stringer called %d times, want one original key computation", calls)
	}
}

// persistedPureStringer exercises fallback without changing the immutable benchmark fixture.
type persistedPureStringer string

// String returns pure evidence while retaining the custom-formatter fallback requirement.
func (value persistedPureStringer) String() string { return string(value) }

// persistedCopyBenchmarkInput builds raw unique, mixed, dense and scalar/fallback argument batches.
func persistedCopyBenchmarkInput(mode string, count int) []basetypes.Edge {
	input := make([]basetypes.Edge, count)
	for i := range input {
		line := i + 1
		if mode == "mixed" {
			line = i%32 + 1
		}
		if mode == "high-duplicate" {
			line = i%4 + 1
		}
		input[i] = *persistedCopyRawEdge(line)
		if mode == "meta-heavy" {
			for field := range 24 {
				key := fmt.Sprintf("fact-%d", field)
				input[i].Meta[key] = fmt.Sprintf("value-%d", field)
				if field%4 == 0 {
					input[i].Meta[key] = map[string]any{"values": []any{field, "preserved"}}
				}
			}
		}
		if mode == "arg-scalar" || mode == "arg-fallback" {
			input[i].Kind = basetypes.EdgeArgOf
			input[i].Meta[basetypes.MetaArgIndex] = i%4 + 1
			if mode == "arg-fallback" {
				input[i].Meta[basetypes.MetaArgIndex] = persistedPureStringer(fmt.Sprint(i%4 + 1))
			}
		}
	}
	return input
}

// BenchmarkPersistedEdgeCopy measures complete dedup with identical raw headers reset each iteration.
func BenchmarkPersistedEdgeCopy(b *testing.B) {
	for _, mode := range []string{"unique", "mixed", "high-duplicate", "arg-scalar", "arg-fallback", "meta-heavy"} {
		raw := persistedCopyBenchmarkInput(mode, 128)
		for _, implementation := range []struct {
			name string
			run  func([]*basetypes.Edge) []*basetypes.Edge
		}{{"old", frozenPersistedDedup}, {"copy-on-duplicate", DeduplicatePersistedEdges}} {
			b.Run(mode+"/"+implementation.name, func(b *testing.B) {
				working := make([]basetypes.Edge, len(raw))
				pointers := make([]*basetypes.Edge, len(raw))
				for i := range working {
					pointers[i] = &working[i]
				}
				var out []*basetypes.Edge
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					copy(working, raw)
					out = implementation.run(pointers)
				}
				runtime.KeepAlive(out)
			})
		}
	}
}
