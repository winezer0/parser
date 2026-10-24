package basetypes

import (
	"slices"
	"testing"
)

// TestThrowsTypeEndpoints accepts declared type variables without allowing value endpoints.
func TestThrowsTypeEndpoints(t *testing.T) {
	contract, ok := EdgeSemanticContractFor(EdgeThrows)
	if !ok || !slices.Equal(contract.To, []NodeKind{KindType, KindInterface, KindGenericParam}) {
		t.Fatalf("unexpected throws target contract: %+v", contract)
	}
}

// TestClosureCallFlowEndpoints keeps argument and result contracts aligned with calls.
func TestClosureCallFlowEndpoints(t *testing.T) {
	for _, kind := range []EdgeKind{EdgeCalls, EdgeArgOf, EdgeReturnsTo} {
		contract, ok := EdgeSemanticContractFor(kind)
		if !ok || !slices.Contains(contract.To, KindClosure) {
			t.Fatalf("missing closure endpoint for %s", kind)
		}
	}
	contract, _ := EdgeSemanticContractFor(EdgeReturnsTo)
	if !slices.Contains(contract.From, KindClosure) {
		t.Fatal("missing closure result source")
	}
}

// TestNamedLocalFunctionOwnership permits a function declaration inside its callable owner.
func TestNamedLocalFunctionOwnership(t *testing.T) {
	contract, ok := EdgeSemanticContractFor(EdgeMemberOf)
	if !ok || !slices.Contains(contract.From, KindFunction) {
		t.Fatal("named local functions require structural ownership")
	}
	for _, owner := range []NodeKind{KindMethod, KindFunction, KindClosure} {
		if !slices.Contains(contract.To, owner) {
			t.Fatalf("missing callable owner %s", owner)
		}
	}
	captures, ok := EdgeSemanticContractFor(EdgeCaptures)
	if !ok || !slices.Contains(captures.From, KindFunction) || !slices.Contains(captures.To, KindParam) {
		t.Fatal("named local functions can capture outer parameters")
	}
}
