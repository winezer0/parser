package graphcopy

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCloneFrozenDiagnostics shares immutable payloads but isolates subsequent writes.
func TestCloneFrozenDiagnostics(t *testing.T) {
	diagnostic := basetypes.StageDiagnostic{Code: basetypes.GapValueDefinitionMissing, Count: 1}
	node := &basetypes.Node{Meta: map[string]any{basetypes.MetaValueFlowDiagnostics: []basetypes.StageDiagnostic{diagnostic}}}
	if err := basetypes.FreezeValueFlowDiagnostics([]*basetypes.Node{node}); err != nil {
		t.Fatal(err)
	}
	cloned := CloneMeta(node.Meta)
	if cloned[basetypes.MetaValueFlowDiagnostics] != node.Meta[basetypes.MetaValueFlowDiagnostics] {
		t.Fatal("immutable payload was copied")
	}
	copyNode := &basetypes.Node{Meta: cloned}
	if err := basetypes.AddValueFlowDiagnostic(copyNode, basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget, Count: 1}); err != nil {
		t.Fatal(err)
	}
	got, err := basetypes.ValueFlowDiagnostics(node)
	if err != nil || !reflect.DeepEqual(got, []basetypes.StageDiagnostic{diagnostic}) {
		t.Fatalf("source changed: %v, %v", got, err)
	}
}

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

// TestCloneMetaDetachesTypedGraphMetadata covers native metadata before JSON persistence.
func TestCloneMetaDetachesTypedGraphMetadata(t *testing.T) {
	for _, test := range []struct {
		name   string
		value  func() any
		mutate func(any, string)
	}{
		{
			name: "stage diagnostics",
			value: func() any {
				return []basetypes.StageDiagnostic{{Code: basetypes.DiagnosticReadFailed, Message: "original"}}
			},
			mutate: func(value any, marker string) { value.([]basetypes.StageDiagnostic)[0].Message = marker },
		},
		{
			name: "type slots",
			value: func() any {
				return []basetypes.TypeSlotFact{{Raw: "original", Evidence: basetypes.TypeEvidence{Name: "original"}}}
			},
			mutate: func(value any, marker string) {
				value.([]basetypes.TypeSlotFact)[0].Raw = marker
				value.([]basetypes.TypeSlotFact)[0].Evidence.Name = marker
			},
		},
		{
			name: "route participants",
			value: func() any {
				return []basetypes.RouteParticipant{{Expression: "original", Role: basetypes.RouteParticipantRoleMiddleware}}
			},
			mutate: func(value any, marker string) { value.([]basetypes.RouteParticipant)[0].Expression = marker },
		},
		{
			name: "route participant branches",
			value: func() any {
				return [][]basetypes.RouteParticipant{
					{{Expression: "childAuth", Role: basetypes.RouteParticipantRoleMiddleware}},
					{{Expression: "interfaceAuth", Role: basetypes.RouteParticipantRoleMiddleware}},
				}
			},
			mutate: func(value any, marker string) {
				value.([][]basetypes.RouteParticipant)[0][0].Expression = marker + "-child"
				value.([][]basetypes.RouteParticipant)[1][0].Expression = marker + "-interface"
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := map[string]any{"value": test.value()}
			cloned := CloneMeta(source)
			if !reflect.DeepEqual(source, cloned) {
				t.Fatalf("clone changed metadata types or values: source=%#v clone=%#v", source, cloned)
			}
			test.mutate(cloned["value"], "clone")
			if !reflect.DeepEqual(source["value"], test.value()) {
				t.Fatalf("clone mutation changed source: %#v", source)
			}
			test.mutate(source["value"], "source")
			wantClone := test.value()
			test.mutate(wantClone, "clone")
			if !reflect.DeepEqual(cloned["value"], wantClone) {
				t.Fatalf("source mutation changed clone: got=%#v want=%#v", cloned["value"], wantClone)
			}
		})
	}
}

type namedParticipants []basetypes.RouteParticipant
type namedParticipantMap map[string]namedParticipants
type namedMetadataPointer *metadataLeaf
type exactMetadataNumber uint64

type nestedMetadata struct {
	Branches namedParticipantMap
	Pointer  namedMetadataPointer
	Array    [1]namedParticipantMap
	Dynamic  any
	Integer  exactMetadataNumber
	Number   json.Number
}

type metadataLeaf struct {
	Diagnostics []basetypes.StageDiagnostic
	Labels      map[string][]string
}

// namedMetadataFixture creates exported JSON-compatible fields without a business-type clone list.
func namedMetadataFixture() nestedMetadata {
	return nestedMetadata{
		Branches: namedParticipantMap{"route": {{Expression: "original"}}},
		Pointer: &metadataLeaf{
			Diagnostics: []basetypes.StageDiagnostic{{Message: "original"}},
			Labels:      map[string][]string{"key": {"original"}},
		},
		Array:   [1]namedParticipantMap{{"route": {{Expression: "original"}}}},
		Dynamic: namedParticipantMap{"route": {{Expression: "original"}}},
		Integer: exactMetadataNumber(1<<63 + 17), Number: json.Number("9223372036854775825"),
	}
}

// mutateNamedMetadata changes every reference-bearing kind represented by the fixture.
func mutateNamedMetadata(value nestedMetadata, marker string) {
	value.Branches["route"][0].Expression = marker
	value.Pointer.Diagnostics[0].Message = marker
	value.Pointer.Labels["key"][0] = marker
	value.Array[0]["route"][0].Expression = marker
	value.Dynamic.(namedParticipantMap)["route"][0].Expression = marker
}

// TestCloneMetaDetachesNamedComposites preserves concrete types and exact numeric values.
func TestCloneMetaDetachesNamedComposites(t *testing.T) {
	source := map[string]any{"value": namedMetadataFixture()}
	cloned := CloneMeta(source)
	if !reflect.DeepEqual(source, cloned) {
		t.Fatalf("clone changed named metadata types or exact numbers: source=%#v clone=%#v", source, cloned)
	}
	mutateNamedMetadata(cloned["value"].(nestedMetadata), "clone")
	if !reflect.DeepEqual(source["value"], namedMetadataFixture()) {
		t.Fatalf("named clone mutation changed source: %#v", source)
	}
	mutateNamedMetadata(source["value"].(nestedMetadata), "source")
	wantClone := namedMetadataFixture()
	mutateNamedMetadata(wantClone, "clone")
	if !reflect.DeepEqual(cloned["value"], wantClone) {
		t.Fatalf("named source mutation changed clone: got=%#v want=%#v", cloned["value"], wantClone)
	}
}

// TestCloneMetaPreservesTypedNilAndEmptyContainers keeps absence distinct from an empty value.
func TestCloneMetaPreservesTypedNilAndEmptyContainers(t *testing.T) {
	var pointer *metadataLeaf
	source := map[string]any{
		"nil": nil, "pointer": pointer, "nil_map": namedParticipantMap(nil), "map": namedParticipantMap{},
		"nil_slice": namedParticipants(nil), "slice": namedParticipants{},
	}
	if cloned := CloneMeta(source); !reflect.DeepEqual(source, cloned) {
		t.Fatalf("clone changed typed nil or empty containers: source=%#v clone=%#v", source, cloned)
	}
}

type recursiveMetadata struct {
	Name string
	Next *recursiveMetadata
}

// TestCloneMetaMemoizesRecursiveReferences checks active cycles and independent sibling ownership.
func TestCloneMetaMemoizesRecursiveReferences(t *testing.T) {
	shared := &recursiveMetadata{Name: "original"}
	shared.Next = shared
	slice := make([]any, 1)
	slice[0] = slice
	source := map[string]any{"first": shared, "second": shared, "slice": slice}
	source["self"] = source
	cloned := CloneMeta(source)
	first := cloned["first"].(*recursiveMetadata)
	second := cloned["second"].(*recursiveMetadata)
	if first == shared || second == shared || first == second || first.Next != first || second.Next != second {
		t.Fatal("clone shared sibling pointers, lost a cycle or retained the source pointer")
	}
	first.Name = "clone"
	if shared.Name != "original" || second.Name != "original" {
		t.Fatal("recursive pointer clone aliases source or sibling")
	}
	cloned["self"].(map[string]any)["added"] = true
	if cloned["added"] != true {
		t.Fatal("root map self-reference points to a different clone")
	}
	if _, exists := source["added"]; exists {
		t.Fatal("recursive map clone aliases source")
	}
	clonedSlice := cloned["slice"].([]any)
	clonedSlice[0].([]any)[0] = "clone"
	if clonedSlice[0] != "clone" {
		t.Fatal("slice self-reference points to a different clone")
	}
	if _, recursive := slice[0].([]any); !recursive {
		t.Fatal("recursive slice clone aliases source")
	}
}

// TestCloneMetaKeepsDistinctSliceViews preserves lengths for overlapping source slice headers.
func TestCloneMetaKeepsDistinctSliceViews(t *testing.T) {
	backing := []string{"first", "second", "third"}
	source := map[string]any{"short": backing[:1], "long": backing[:2], "capped": backing[:1:1]}
	cloned := CloneMeta(source)
	if !reflect.DeepEqual(cloned, source) {
		t.Fatalf("clone conflated distinct slice views: got=%#v want=%#v", cloned, source)
	}
	cloned["short"].([]string)[0] = "clone"
	if !reflect.DeepEqual(backing, []string{"first", "second", "third"}) {
		t.Fatalf("slice view clone changed source: %#v", backing)
	}
}

type privateMetadata struct {
	Public  []string
	private []string
}

// TestCloneMetaPreservesOutOfContractValues documents opaque values without claiming their isolation.
func TestCloneMetaPreservesOutOfContractValues(t *testing.T) {
	channel := make(chan struct{})
	function := func() {}
	value := privateMetadata{Public: []string{"original"}, private: []string{"opaque"}}
	source := map[string]any{"value": value, "channel": channel, "function": function}
	cloned := CloneMeta(source)
	copy := cloned["value"].(privateMetadata)
	copy.Public[0] = "clone"
	if value.Public[0] != "original" {
		t.Fatal("exported field clone aliases source")
	}
	if &copy.private[0] != &value.private[0] || cloned["channel"] != channel ||
		reflect.ValueOf(cloned["function"]).Pointer() != reflect.ValueOf(function).Pointer() {
		t.Fatal("clone changed opaque out-of-contract values")
	}
}
