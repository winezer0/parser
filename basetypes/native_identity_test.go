package basetypes

import (
	"errors"
	"math"
	"testing"
)

// TestParseNativeID verifies boundary values and rejects alternate spellings.
func TestParseNativeID(t *testing.T) {
	for _, example := range []struct {
		id    string
		value uint64
	}{
		{"0", 0}, {"Z", 35}, {"10", 36}, {"3W5E11264SGSF", math.MaxUint64},
	} {
		t.Run(example.id, func(t *testing.T) {
			got, err := ParseNativeID(example.id)
			if err != nil || got != example.value || encodeNativeID(got) != example.id {
				t.Fatalf("ParseNativeID(%q) = %d, %v", example.id, got, err)
			}
		})
	}
	for _, invalid := range []string{"", "z", "00", "+1", "-1", "A-B", " A", "3W5E11264SGSG", "12345678901234", "０"} {
		t.Run(invalid, func(t *testing.T) {
			if _, err := ParseNativeID(invalid); !errors.Is(err, ErrInvalidNativeID) {
				t.Fatalf("ParseNativeID(%q) error = %v", invalid, err)
			}
		})
	}
}

// TestSyntheticNativeFactsSurviveEdgeDeduplication keeps a declaration when its ID-only reference arrived first.
func TestSyntheticNativeFactsSurviveEdgeDeduplication(t *testing.T) {
	target := ToNode{NodeKind: KindEvent, Name: "ready", IsResolved: true}
	target.ID = target.NativeNodeID()
	result := &ExtractionResult{}
	bare := &Edge{From: "owner", To: target.ID, Kind: EdgeEmits}
	result.AddEdge(bare)
	prepared := &Edge{From: bare.From, Kind: bare.Kind}
	prepared.SetTarget(target)
	result.AddEdge(prepared)
	if len(result.Edges) != 1 || bare.SyntheticTarget == nil || bare.SyntheticTarget == prepared.SyntheticTarget {
		t.Fatalf("deduplication lost independent declaration facts: %+v", result.Edges)
	}
	if err := result.MaterializePersistedEndpoints(); err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) != 1 || bare.To != target.ID || bare.SyntheticTarget != nil {
		t.Fatalf("declaration handoff did not consume the prepared facts: %+v", bare)
	}
}

// TestNativeIdentityID freezes the domain and field encoding across platforms.
func TestNativeIdentityID(t *testing.T) {
	const want = "2K82MGDR701F1"
	got := NativeIdentityID("test", []string{"名", "a:b"}, []string{"", "x"})
	if got != want {
		t.Fatalf("identity = %q, want %q", got, want)
	}
	for _, distinct := range []string{
		NativeIdentityID("other", []string{"名", "a:b"}, []string{"", "x"}),
		NativeIdentityID("test", []string{"名", "a:b", "", "x"}),
		NativeIdentityID("test", []string{"名", "a:b"}, []string{"x", ""}),
		NativeIdentityID("test", []string{"名a", ":b"}, []string{"", "x"}),
	} {
		if distinct == got {
			t.Fatalf("different identity produced %q", got)
		}
	}
}

// TestNativeNodeID checks that resolved and unresolved identity semantics survive the new encoding.
func TestNativeNodeID(t *testing.T) {
	node := Node{Name: "f", Kind: KindFunction, FilePath: "main.go", ScopeID: "first", StartLine: 2}
	target := node.IdentityTarget()
	original := target.NativeNodeID()
	if _, err := ParseNativeID(original); err != nil {
		t.Fatal(err)
	}
	same := target
	same.ID = "cached legacy identity"
	if same.NativeNodeID() != original || !same.SameNodeIdentity(target) {
		t.Fatal("cached ID affected structured identity")
	}
	distinct := []ToNode{target, target, target}
	distinct[0].ScopeID = "second"
	distinct[1].IsResolved = false
	distinct[2].StartCol = 7
	for _, other := range distinct {
		if other.NativeNodeID() == original || other.SameNodeIdentity(target) {
			t.Fatalf("identity lost a field distinction: %+v", other)
		}
	}
	unresolved := distinct[1]
	explicitUnknown := unresolved
	explicitUnknown.StartCol = -1
	if !unresolved.SameNodeIdentity(explicitUnknown) || unresolved.NativeNodeID() != explicitUnknown.NativeNodeID() {
		t.Fatal("unresolved column normalization changed")
	}
}

// TestCanonicalizationRejectsShortIDCollisionBeforeRewriting checks the full extraction boundary.
func TestCanonicalizationRejectsShortIDCollisionBeforeRewriting(t *testing.T) {
	a := &Node{Kind: KindFunction, Name: "read", FilePath: "sample.go", StartLine: 4}
	b := &Node{Kind: KindFunction, Name: "close", FilePath: "sample.go", StartLine: 9}
	beforeA, beforeB := a.InitNodeID(), b.InitNodeID()
	edge := &Edge{From: beforeA, To: beforeB, Kind: EdgeCalls}
	result := &ExtractionResult{Nodes: []*Node{a, b}, Edges: []*Edge{edge}}
	if err := canonicalizeNodeIDs(result, func(ToNode) string { return "N42" }); !errors.Is(err, ErrNodeIdentityCollision) {
		t.Fatalf("collision accepted: %v", err)
	}
	if a.ID != beforeA || b.ID != beforeB || edge.From != beforeA || edge.To != beforeB || len(result.Nodes) != 2 {
		t.Fatal("collision modified the accepted node or edge identities")
	}
	if err := ValidateCanonicalNodeIDs(result); !errors.Is(err, ErrNodeIdentityCollision) {
		t.Fatalf("validation lost the collision failure: %v", err)
	}
	copyOfA := *a
	result = &ExtractionResult{Nodes: []*Node{a, &copyOfA}}
	if err := canonicalizeNodeIDs(result, ToNode.NativeNodeID); err != nil || len(result.Nodes) != 1 || result.Nodes[0] != a {
		t.Fatalf("same identity failed to deduplicate: %v", err)
	}
}

// TestAddNodeRejectsConflictingLocalIdentity checks the early local-binding deduplication.
func TestAddNodeRejectsConflictingLocalIdentity(t *testing.T) {
	first := &Node{Kind: KindLocal, Name: "value", FilePath: "sample.go", StartLine: 4}
	first.ID = first.IdentityTarget().NativeNodeID()
	same := *first
	same.Meta = map[string]any{"derived_evidence": "can differ"}
	conflict := *first
	conflict.StartLine++
	result := &ExtractionResult{}
	if result.AddNode(first) != first.ID || result.AddNode(&same) != first.ID || len(result.Nodes) != 1 {
		t.Fatal("matching local identities did not deduplicate")
	}
	if result.AddNode(&conflict) != "" || len(result.Nodes) != 1 || result.Nodes[0] != first {
		t.Fatal("conflicting local identity was reused")
	}
	if err := CanonicalizeNodeIDs(result); !errors.Is(err, ErrNodeIdentityCollision) {
		t.Fatalf("canonicalization lost the recorded collision: %v", err)
	}
}

// TestAddNodeRejectsConflictingNativeCallable keeps a collision out of the endpoint index.
func TestAddNodeRejectsConflictingNativeCallable(t *testing.T) {
	first := &Node{Kind: KindMethod, Name: "read", TypeName: "One", FilePath: "sample.go", StartLine: 4}
	first.ID = first.IdentityTarget().NativeNodeID()
	second := *first
	second.TypeName = "Two"
	result := &ExtractionResult{Nodes: []*Node{first}}
	if id := result.AddNode(&second); id != "" {
		t.Fatalf("conflicting callable retained identity %q", id)
	}
	if len(result.Nodes) != 1 || result.NodeByID(first.ID) != first {
		t.Fatal("collision replaced the original endpoint")
	}
	if err := CanonicalizeNodeIDs(result); !errors.Is(err, ErrNodeIdentityCollision) {
		t.Fatalf("canonicalization lost the callable collision: %v", err)
	}
}

// TestNativeVirtualEndpointCollisionRejectsBothArrivalOrders verifies the materialized identity boundary.
func TestNativeVirtualEndpointCollisionRejectsBothArrivalOrders(t *testing.T) {
	target := ToNode{NodeKind: KindFunction, Name: "pending"}
	target.ID = target.NativeNodeID()
	node := &Node{ID: target.ID, Kind: KindFunction, Name: "real"}
	for _, test := range []string{"virtual first", "node first"} {
		t.Run(test, func(t *testing.T) {
			result := &ExtractionResult{}
			if test == "virtual first" {
				result.RememberVirtualEndpoint(target)
				if id := result.AddNode(node); id != "" {
					t.Fatalf("colliding node was added: %q", id)
				}
			} else {
				result.AddNode(node)
				result.RememberVirtualEndpoint(target)
				if result.virtualEndpoints[target.ID] != nil {
					t.Fatal("colliding virtual endpoint was stored")
				}
			}
			if err := ValidateCanonicalNodeIDs(result); !errors.Is(err, ErrNodeIdentityCollision) {
				t.Fatalf("collision was not reported: %v", err)
			}
		})
	}
}

// TestCanonicalizeNativeNodesPreservesPreparedIdentities checks late enrichment and endpoint binding.
func TestCanonicalizeNativeNodesPreservesPreparedIdentities(t *testing.T) {
	from := &Node{Kind: KindMethod, Name: "run", TypeName: "Client", FilePath: "client.go", StartLine: 4, StartCol: 2}
	to := &Node{Kind: KindLocal, Name: "out", FilePath: "client.go", StartLine: 5, StartCol: 4}
	from.ID, to.ID = from.IdentityTarget().NativeNodeID(), to.IdentityTarget().NativeNodeID()
	provisional := from.IdentityTarget()
	provisional.IsResolved = false
	provisional.ID = provisional.NativeNodeID()
	binding := &Edge{From: provisional.ID, UnresolvedSource: provisional.Clone(), To: to.ID, Kind: EdgeReturnsTo}
	link := &Edge{From: from.ID, To: to.ID, Kind: EdgeValueFlow}
	result := &ExtractionResult{Nodes: []*Node{from, to}, Edges: []*Edge{link, binding}}

	oldTarget := to.ID
	to.StartCol++
	if err := ValidateCanonicalNodeIDs(result); err == nil {
		t.Fatal("stale native node identity was accepted")
	}
	if err := CanonicalizeNodeIDs(result); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCanonicalNodeIDs(result); err != nil {
		t.Fatal(err)
	}
	if !from.HasNativeIdentity() || !to.HasNativeIdentity() || to.ID == oldTarget ||
		link.To != to.ID || binding.To != to.ID || binding.From != from.ID || binding.UnresolvedSource != nil {
		t.Fatalf("native declarations and endpoints diverged: %+v %+v", link, binding)
	}
}

// TestCanonicalizeKeepsAmbiguousNativeEndpointVirtual protects coincident declarations.
func TestCanonicalizeKeepsAmbiguousNativeEndpointVirtual(t *testing.T) {
	first := &Node{Kind: KindMethod, Name: "run", TypeName: "Client", FilePath: "client.go", StartLine: 4, StartCol: 2}
	second := *first
	second.StartCol = 8
	first.ID, second.ID = first.IdentityTarget().NativeNodeID(), second.IdentityTarget().NativeNodeID()
	provisional := first.IdentityTarget()
	provisional.IsResolved = false
	provisional.StartCol = 0
	provisional.ID = provisional.NativeNodeID()
	edge := &Edge{From: first.ID, To: provisional.ID, UnresolvedTarget: provisional.Clone(), Kind: EdgeCalls}
	result := &ExtractionResult{Nodes: []*Node{first, &second}, Edges: []*Edge{edge}}
	CanonicalizeKnownNodeEndpoints(result)
	if edge.To != provisional.ID || !edge.HasUnresolvedTarget() {
		t.Fatal("coincident declarations were reduced to a single candidate")
	}
}
