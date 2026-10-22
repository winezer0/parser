package parserowned

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestBuiltinBindingBoundary verifies local and receiver facts survive materialization.
func TestBuiltinBindingBoundary(t *testing.T) {
	for _, tt := range []struct {
		name     string
		kind     basetypes.NodeKind
		typeName string
		meta     map[string]any
		local    bool
	}{
		{name: "local function", kind: basetypes.KindFunction, local: true},
		{name: "typed member", kind: basetypes.KindMethod, typeName: "Alpha"},
		{name: "unknown member", kind: basetypes.KindMethod, meta: map[string]any{basetypes.MetaReceiver: "worker"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			if tt.local {
				result.AddNode(&basetypes.Node{ID: "source", Name: "run", Kind: basetypes.KindFunction, FilePath: "Main.kt", StartLine: 1})
			}
			target := basetypes.ToNode{NodeKind: tt.kind, Name: "run", TypeName: tt.typeName, Language: basetypes.LanguageKotlin}.ToNodeID()
			edge := &basetypes.Edge{From: "caller", To: target, Kind: basetypes.EdgeCalls, Meta: tt.meta}
			result.AddEdge(edge)
			MaterializeParserOwnedEndpoints(&tsemitter.NodeEmitter{Language: basetypes.LanguageKotlin, Result: result})
			if edge.To != target {
				t.Fatalf("target = %s, want unchanged %s", edge.To, target)
			}
		})
	}
}

// TestBuiltinBindingEvidence verifies exact catalog binding and repeated normalization.
func TestBuiltinBindingEvidence(t *testing.T) {
	for _, origin := range []string{basetypes.OriginASTInferredFallback, basetypes.OriginLSPResolved} {
		t.Run(origin, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			edge := &basetypes.Edge{From: "caller", To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "htmlspecialchars", Language: basetypes.LanguagePHP}.ToNodeID(), Kind: basetypes.EdgeCalls, Origin: origin,
				Meta: map[string]any{basetypes.MetaSynthetic: true, basetypes.MetaResolverReason: basetypes.ResolverReasonUnresolvedTarget}}
			result.AddEdge(edge)
			em := &tsemitter.NodeEmitter{Language: basetypes.LanguagePHP, Result: result}
			MaterializeParserOwnedEndpoints(em)
			want := basetypes.OriginASTResolved
			if origin == basetypes.OriginLSPResolved {
				want = origin
			}
			if edge.Origin != want || !basetypes.IsResolvedTarget(edge.To) || edge.ResolutionEvidence&basetypes.EvidenceSystemCatalog == 0 || len(edge.Meta) != 0 {
				t.Fatalf("inconsistent builtin evidence: %#v", edge)
			}
			before := *edge
			MaterializeParserOwnedEndpoints(em)
			if !reflect.DeepEqual(before, *edge) {
				t.Fatalf("repeated normalization changed edge: %#v", edge)
			}
		})
	}
}
