package basetypes

import (
	"reflect"
	"testing"
)

func TestKnownOriginsContract(t *testing.T) {
	want := []string{
		OriginLSPResolved, OriginLSPDispatch, OriginASTResolved, OriginASTInferred,
		OriginTextMatched, OriginASTInferredFallback, OriginSpeculative, OriginUnknown,
	}
	if got := KnownOrigins(); !reflect.DeepEqual(got, want) {
		t.Fatalf("KnownOrigins() = %#v, want %#v", got, want)
	}
	for _, origin := range want {
		if !IsKnownOrigin(origin) {
			t.Errorf("IsKnownOrigin(%q) = false", origin)
		}
	}
	if IsKnownOrigin("") || IsKnownOrigin("unsupported") {
		t.Fatal("unknown origins must not satisfy the public contract")
	}
}

func TestOriginScore_Ordering(t *testing.T) {
	// The ordering expresses the design contract: LSP-verified evidence
	// outranks AST-extracted evidence, which outranks name-only matches.
	order := []string{
		OriginLSPResolved,
		OriginLSPDispatch,
		OriginASTResolved,
		OriginASTInferred,
		OriginTextMatched,
		OriginASTInferredFallback,
		OriginSpeculative,
	}
	for i := 0; i < len(order)-1; i++ {
		if OriginScore(order[i]) <= OriginScore(order[i+1]) {
			t.Errorf("expected score(%s)=%v > score(%s)=%v",
				order[i], OriginScore(order[i]),
				order[i+1], OriginScore(order[i+1]))
		}
	}
}

func TestOriginScore_UnknownReturnsZero(t *testing.T) {
	if got := OriginScore(""); got != 0 {
		t.Errorf("empty origin: got score %v, want 0", got)
	}
	if got := OriginScore("bogus_value"); got != 0 {
		t.Errorf("unknown origin: got score %v, want 0", got)
	}
}

func TestOriginForEdgeEvidence_ImplementsUsesEvidence(t *testing.T) {
	// Without explicit semantic-provider provenance, edge kind alone does not imply LSP dispatch.
	got := OriginForEdgeEvidence(EdgeImplements, 1.0)
	if got != OriginASTResolved {
		t.Errorf("got %q, want %q", got, OriginASTResolved)
	}
}

func TestNormalizeEdgeDoesNotInferOriginFromSemanticSource(t *testing.T) {
	edge := &Edge{
		From: "caller",
		To:   "target",
		Kind: EdgeCalls,
		Meta: map[string]any{MetaSemanticSource: "java-lsp"},
	}
	edge.NormalizeEdge()
	if edge.Origin != OriginTextMatched {
		t.Fatalf("semantic_source inferred origin %q, want %q", edge.Origin, OriginTextMatched)
	}
}

func TestNormalizeEdgeConvertsLegacySpeculativeMetaToOrigin(t *testing.T) {
	edge := &Edge{
		From: "caller", To: "target", Kind: EdgeCalls, Origin: OriginASTResolved,
		Meta: map[string]any{MetaSpeculative: true},
	}
	edge.NormalizeEdge()
	if edge.Origin != OriginSpeculative {
		t.Fatalf("origin = %q, want %q", edge.Origin, OriginSpeculative)
	}
	if _, exists := edge.Meta[MetaSpeculative]; exists {
		t.Fatal("legacy speculative metadata survived normalization")
	}
}

func TestOriginForEdgeEvidence_StructuralAST(t *testing.T) {
	for _, kind := range []EdgeKind{
		EdgeDefines, EdgeImports, EdgeExtends, EdgeMemberOf,
		EdgeImplements, EdgeProvides, EdgeConsumes,
	} {
		got := OriginForEdgeEvidence(kind, 0)
		if got != OriginASTResolved {
			t.Errorf("kind=%s: got %q, want %q", kind, got, OriginASTResolved)
		}
	}
}

func TestOriginForEdgeEvidence_ConfidenceBuckets(t *testing.T) {
	tests := []struct {
		conf float64
		want string
	}{
		{1.0, OriginASTResolved},
		{0.95, OriginASTResolved},
		{0.7, OriginASTInferred},
		{0.5, OriginASTInferred},
		{0.3, OriginTextMatched},
		{0, OriginTextMatched},
	}
	for _, tt := range tests {
		got := OriginForEdgeEvidence(EdgeCalls, tt.conf)
		if got != tt.want {
			t.Errorf("confidence=%v: got %q, want %q", tt.conf, got, tt.want)
		}
	}
}

// TestEdgeIdentityHash_StableForFixedOrigin proves IdentityHash is a
// pure function of (From, To, Kind, FilePath, Line, Origin): two
// separately-constructed edges with identical fields hash equal.
func TestEdgeIdentityHash_StableForFixedOrigin(t *testing.T) {
	a := &Edge{From: canonicalTestNodeID(KindFunction, "A", "p/a.go"), To: canonicalTestNodeID(KindFunction, "B", "p/b.go"), Kind: EdgeCalls, SourceFile: "p/a.go", Line: 12, Origin: OriginASTResolved}
	b := &Edge{From: canonicalTestNodeID(KindFunction, "A", "p/a.go"), To: canonicalTestNodeID(KindFunction, "B", "p/b.go"), Kind: EdgeCalls, SourceFile: "p/a.go", Line: 12, Origin: OriginASTResolved}

	if a.IdentityHash() != b.IdentityHash() {
		t.Fatal("edges with identical fields must share an identity hash")
	}
}

// TestEdgeIdentityHash_DiffersOnlyByOrigin proves the deliverable: the
// identity hash changes iff Origin changes when every other field is
// held fixed. Each distinct tier yields a distinct identity, and the
// logical key alone (Origin-free) is NOT enough to pin the identity.
func TestEdgeIdentityHash_DiffersOnlyByOrigin(t *testing.T) {
	base := func(origin string) *Edge {
		return &Edge{From: canonicalTestNodeID(KindFunction, "A", "p/a.go"), To: canonicalTestNodeID(KindFunction, "B", "p/b.go"), Kind: EdgeCalls, SourceFile: "p/a.go", Line: 12, Origin: origin}
	}
	origins := []string{
		OriginLSPResolved, OriginLSPDispatch, OriginASTResolved,
		OriginASTInferred, OriginTextMatched, "",
	}
	seen := make(map[EdgeHash]string, len(origins))
	for _, o := range origins {
		h := base(o).IdentityHash()
		if prev, dup := seen[h]; dup {
			t.Fatalf("origins %q and %q collided to the same identity hash", prev, o)
		}
		seen[h] = o
	}

	// The Origin-free logical key must NOT determine the identity:
	// two edges with the same keyOf but different Origin differ.
	lsp := base(OriginLSPResolved)
	txt := base(OriginTextMatched)
	if EdgeKeyOf(lsp) != EdgeKeyOf(txt) {
		t.Fatal("test setup: edges should share the logical key")
	}
	if lsp.IdentityHash() == txt.IdentityHash() {
		t.Fatal("identity hash must include Origin — same logical key, different Origin must differ")
	}
}

// TestEdgeIdentityHash_DiffersOnLogicalFields confirms IdentityHash
// still discriminates on the logical-key fields, so it is a strict
// superset of edgeKey's discrimination, not a replacement that only
// looks at Origin.
func TestEdgeIdentityHash_DiffersOnLogicalFields(t *testing.T) {
	ref := &Edge{From: canonicalTestNodeID(KindFunction, "A", "p/a.go"), To: canonicalTestNodeID(KindFunction, "B", "p/b.go"), Kind: EdgeCalls, SourceFile: "p/a.go", Line: 12, Origin: OriginASTResolved}
	variants := []*Edge{
		{From: canonicalTestNodeID(KindFunction, "X", "p/a.go"), To: canonicalTestNodeID(KindFunction, "B", "p/b.go"), Kind: EdgeCalls, SourceFile: "p/a.go", Line: 12, Origin: OriginASTResolved},
		{From: canonicalTestNodeID(KindFunction, "A", "p/a.go"), To: canonicalTestNodeID(KindFunction, "X", "p/b.go"), Kind: EdgeCalls, SourceFile: "p/a.go", Line: 12, Origin: OriginASTResolved},
		{From: canonicalTestNodeID(KindFunction, "A", "p/a.go"), To: canonicalTestNodeID(KindFunction, "B", "p/b.go"), Kind: EdgeReferences, SourceFile: "p/a.go", Line: 12, Origin: OriginASTResolved},
		{From: canonicalTestNodeID(KindFunction, "A", "p/a.go"), To: canonicalTestNodeID(KindFunction, "B", "p/b.go"), Kind: EdgeCalls, SourceFile: "p/c.go", Line: 12, Origin: OriginASTResolved},
		{From: canonicalTestNodeID(KindFunction, "A", "p/a.go"), To: canonicalTestNodeID(KindFunction, "B", "p/b.go"), Kind: EdgeCalls, SourceFile: "p/a.go", Line: 99, Origin: OriginASTResolved},
	}
	for i, v := range variants {
		if ref.IdentityHash() == v.IdentityHash() {
			t.Errorf("variant %d: identity hash must differ when a logical-key field differs", i)
		}
	}
}
