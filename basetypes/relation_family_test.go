package basetypes

import "testing"

func TestRelationFamilyMappingCoversEveryEdgeKind(t *testing.T) {
	seen := make(map[EdgeKind]struct{}, len(knownEdgeKinds))
	for _, kind := range knownEdgeKinds {
		if _, duplicate := seen[kind]; duplicate {
			t.Fatalf("duplicate known edge kind %q", kind)
		}
		seen[kind] = struct{}{}
		if family := EdgeKindFamily(kind); family == "" {
			t.Errorf("edge kind %q has no relation family", kind)
		}
	}
	if len(relationFamilyByEdgeKind) != len(knownEdgeKinds) {
		t.Fatalf("relation mapping has %d entries, known edge list has %d", len(relationFamilyByEdgeKind), len(knownEdgeKinds))
	}
}

func TestEdgeKindsForFamiliesIsDeterministicAndUnique(t *testing.T) {
	got := EdgeKindsForFamilies([]RelationFamily{
		RelationDataFlow,
		RelationStructural,
		RelationDataFlow,
	})
	want := []EdgeKind{
		EdgeImports, EdgeReExports, EdgeContains, EdgeDefines, EdgeReferences,
		EdgeMemberOf, EdgeAnnotated, EdgeParamOf,
		EdgeCaptures, EdgeSends, EdgeRecvs, EdgeValueFlow, EdgeArgOf, EdgeReturnsTo,
		EdgeRendersChild,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d edge kinds, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("edge kind at index %d = %q, want %q", i, got[i], want[i])
		}
	}
	if got := EdgeKindsForFamilies([]RelationFamily{"future"}); len(got) != 0 {
		t.Fatalf("unknown family expanded to %v", got)
	}
	if IsKnownRelationFamily("future") {
		t.Fatal("unknown family reported as known")
	}
	if !IsKnownRelationFamily(RelationContract) {
		t.Fatal("known family reported as unknown")
	}
}

func TestNonCallRelationContractMatrix(t *testing.T) {
	tests := []struct {
		kind     EdgeKind
		from, to NodeKind
		family   RelationFamily
	}{
		{EdgeInstantiates, KindFunction, KindType, RelationExecution},
		{EdgeReads, KindFunction, KindField, RelationAccess},
		{EdgeWrites, KindMethod, KindLocal, RelationAccess},
		{EdgeExtends, KindType, KindType, RelationType},
		{EdgeImplements, KindType, KindInterface, RelationType},
		{EdgeMemberOf, KindField, KindType, RelationStructural},
		{EdgeProvides, KindFile, KindType, RelationContract},
		{EdgeRouteDispatches, KindEvent, KindFunction, RelationExecution},
		{EdgeValueFlow, KindLocal, KindParam, RelationDataFlow},
		{EdgeArgOf, KindLocal, KindParam, RelationDataFlow},
		{EdgeReturnsTo, KindFunction, KindLocal, RelationDataFlow},
		{EdgeReadsConfig, KindFunction, KindConfigKey, RelationAccess},
		{EdgeQueries, KindFunction, KindTable, RelationDatabase},
		{EdgeDependsOn, KindFile, KindModule, RelationInfrastructure},
	}
	for _, test := range tests {
		t.Run(string(test.kind), func(t *testing.T) {
			edge := &Edge{
				From: ToNode{NodeKind: test.from, Name: "from", IsResolved: true}.ToNodeID(),
				To:   ToNode{NodeKind: test.to, Name: "to", IsResolved: false}.ToNodeID(),
				Kind: test.kind,
			}
			if got := EdgeKindFamily(test.kind); got != test.family {
				t.Fatalf("family = %q, want %q", got, test.family)
			}
			if err := ValidateEdgeSemanticContract(edge); err != nil {
				t.Fatalf("invalid contract: %v", err)
			}
		})
	}
}

func TestRelationLayerSeparatesFactsFromContractBindings(t *testing.T) {
	tests := []struct {
		kind  EdgeKind
		layer RelationLayer
	}{
		{EdgeProvides, RelationLayerContract},
		{EdgeConsumes, RelationLayerContract},
		{EdgeMatches, RelationLayerContract},
		{EdgeEmits, RelationLayerFact},
		{EdgeListensOn, RelationLayerFact},
		{EdgeCalls, RelationLayerFact},
	}
	for _, test := range tests {
		if got := EdgeKindLayer(test.kind); got != test.layer {
			t.Errorf("EdgeKindLayer(%q) = %q, want %q", test.kind, got, test.layer)
		}
	}
	if got := EdgeKindsForLayers([]RelationLayer{RelationLayerContract}); len(got) != 3 {
		t.Fatalf("contract layer expanded to %d kinds, want 3: %v", len(got), got)
	}
	if !IsKnownRelationLayer(RelationLayerFact) || IsKnownRelationLayer("future") {
		t.Fatal("relation layer validation is incorrect")
	}
}

func TestNodeKindClassificationHelpers(t *testing.T) {
	tests := []struct {
		kind                     NodeKind
		callable, typeLike       bool
		valueLike, member, scope bool
		resource, contract       bool
	}{
		{KindFunction, true, false, false, false, true, false, false},
		{KindMethod, true, false, false, true, true, false, false},
		{KindClosure, true, false, false, true, true, false, false},
		{KindType, false, true, false, false, true, false, false},
		{KindInterface, false, true, false, false, true, false, false},
		{KindGenericParam, false, true, false, true, false, false, false},
		{KindField, false, false, true, true, false, false, false},
		{KindLocal, false, false, true, true, false, false, false},
		{KindTable, false, false, false, false, false, true, false},
		{KindContract, false, false, false, false, false, false, true},
	}
	for _, test := range tests {
		if got := IsCallableNodeKind(test.kind); got != test.callable {
			t.Errorf("IsCallableNodeKind(%q) = %v, want %v", test.kind, got, test.callable)
		}
		if got := IsTypeLikeNodeKind(test.kind); got != test.typeLike {
			t.Errorf("IsTypeLikeNodeKind(%q) = %v, want %v", test.kind, got, test.typeLike)
		}
		if got := IsValueLikeNodeKind(test.kind); got != test.valueLike {
			t.Errorf("IsValueLikeNodeKind(%q) = %v, want %v", test.kind, got, test.valueLike)
		}
		if got := IsMemberNodeKind(test.kind); got != test.member {
			t.Errorf("IsMemberNodeKind(%q) = %v, want %v", test.kind, got, test.member)
		}
		if got := IsScopeNodeKind(test.kind); got != test.scope {
			t.Errorf("IsScopeNodeKind(%q) = %v, want %v", test.kind, got, test.scope)
		}
		if got := IsResourceNodeKind(test.kind); got != test.resource {
			t.Errorf("IsResourceNodeKind(%q) = %v, want %v", test.kind, got, test.resource)
		}
		if got := IsContractNodeKind(test.kind); got != test.contract {
			t.Errorf("IsContractNodeKind(%q) = %v, want %v", test.kind, got, test.contract)
		}
	}
}
