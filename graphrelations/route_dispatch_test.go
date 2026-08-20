package graphrelations

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestEnsureRouteProvides(t *testing.T) {
	tests := []struct {
		name        string
		routeKind   basetypes.NodeKind
		routeMeta   map[string]any
		handlerKind basetypes.NodeKind
		wantEdges   int
	}{
		{
			name:        "http contract provider",
			routeKind:   basetypes.KindContract,
			routeMeta:   map[string]any{basetypes.MetaType: basetypes.ContractHTTP, basetypes.MetaRole: basetypes.ContractRoleProvider},
			handlerKind: basetypes.KindMethod,
			wantEdges:   1,
		},
		{
			name:        "route event compatibility",
			routeKind:   basetypes.KindEvent,
			routeMeta:   map[string]any{basetypes.MetaEventKind: basetypes.EventKindRoute},
			handlerKind: basetypes.KindFunction,
			wantEdges:   1,
		},
		{
			name:        "non route contract",
			routeKind:   basetypes.KindContract,
			routeMeta:   map[string]any{basetypes.MetaType: basetypes.ContractDI, basetypes.MetaRole: basetypes.ContractRoleProvider},
			handlerKind: basetypes.KindFunction,
			wantEdges:   1,
		},
		{
			name:        "unresolved handler",
			routeKind:   basetypes.KindContract,
			routeMeta:   map[string]any{basetypes.MetaType: basetypes.ContractHTTP, basetypes.MetaRole: "provider"},
			handlerKind: basetypes.KindVariable,
			wantEdges:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{
				Nodes: []*basetypes.Node{
					{ID: "route", Kind: tt.routeKind, Meta: tt.routeMeta},
					{ID: "handler", Kind: tt.handlerKind},
				},
				Edges: []*basetypes.Edge{{From: "handler", To: "route", Kind: basetypes.EdgeProvides, Confidence: 0.9}},
			}
			EnsureRouteProvides(result)
			if len(result.Edges) != tt.wantEdges {
				t.Fatalf("edge count = %d, want %d", len(result.Edges), tt.wantEdges)
			}
		})
	}
}

func TestEnsureRouteProvidesIsIdempotent(t *testing.T) {
	result := &basetypes.ExtractionResult{
		Nodes: []*basetypes.Node{
			{ID: "route", Kind: basetypes.KindContract, Meta: map[string]any{basetypes.MetaType: basetypes.ContractHTTP, basetypes.MetaRole: basetypes.ContractRoleProvider}},
			{ID: "handler", Kind: basetypes.KindFunction},
		},
		Edges: []*basetypes.Edge{{From: "handler", To: "route", Kind: basetypes.EdgeProvides}},
	}
	EnsureRouteProvides(result)
	EnsureRouteProvides(result)
	if len(result.Edges) != 1 {
		t.Fatalf("edge count = %d, want 1", len(result.Edges))
	}
}

func TestDeduplicateProvidesUsesLogicalIdentityAndMergesEvidence(t *testing.T) {
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{
		{From: "handler", To: "route", Kind: basetypes.EdgeProvides, SourceFile: "a.go", Line: 10, Origin: basetypes.OriginTextMatched, Confidence: 0.2},
		{From: "handler", To: "route", Kind: basetypes.EdgeProvides, SourceFile: "b.go", Line: 20, Origin: basetypes.OriginASTResolved, Confidence: 0.9},
		{From: "other", To: "route", Kind: basetypes.EdgeProvides, SourceFile: "b.go", Line: 20, Confidence: 0.5},
	}}

	DeduplicateProvides(result)

	if len(result.Edges) != 2 {
		t.Fatalf("edge count = %d, want 2", len(result.Edges))
	}
	if result.Edges[0].Origin != basetypes.OriginASTResolved || result.Edges[0].Confidence != 0.9 {
		t.Fatalf("duplicate evidence was not merged: %#v", result.Edges[0])
	}
}

func TestEnsureRouteProvidesFromHandlerMetadata(t *testing.T) {
	routeID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: "/users/{p1}", FilePath: "routes.py", StartLine: 3, Language: basetypes.LanguagePython, IsResolved: true}.ToNodeID()
	handlerID := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "getUser", FilePath: "routes.py", StartLine: 5, Language: basetypes.LanguagePython, IsResolved: true}.ToNodeID()
	result := &basetypes.ExtractionResult{
		Nodes: []*basetypes.Node{
			{ID: routeID, Kind: basetypes.KindEvent, Name: "/users/{p1}", FilePath: "routes.py", StartLine: 3, Meta: map[string]any{
				basetypes.MetaEventKind:     basetypes.EventKindRoute,
				basetypes.MetaRouteHandlers: []string{"getUser"},
			}},
			{ID: handlerID, Kind: basetypes.KindFunction, Name: "getUser", FilePath: "routes.py", StartLine: 5},
		},
	}
	EnsureRouteProvides(result)
	if !hasRouteEdge(result.Edges, handlerID, routeID, basetypes.EdgeProvides) {
		t.Fatalf("handler metadata did not produce route edges: %#v", result.Edges)
	}
	EnsureRouteProvides(result)
	var provides, dispatches int
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeProvides {
			provides++
		}
		if edge.Kind == basetypes.EdgeRouteDispatches {
			dispatches++
		}
	}
	if provides != 1 || dispatches != 0 {
		t.Fatalf("route edge counts = provides:%d dispatches:%d", provides, dispatches)
	}
}

// TestEnsureRouteProvidesSkipsAmbiguousHandlers verifies that multiple local candidates remain unresolved.
func TestEnsureRouteProvidesSkipsAmbiguousHandlers(t *testing.T) {
	result := &basetypes.ExtractionResult{
		Nodes: []*basetypes.Node{
			{ID: "route", Kind: basetypes.KindEvent, FilePath: "routes.go", Meta: map[string]any{
				basetypes.MetaEventKind:     basetypes.EventKindRoute,
				basetypes.MetaRouteHandlers: []string{"auth"},
			}},
			{ID: "first", Kind: basetypes.KindFunction, Name: "auth", FilePath: "routes.go"},
			{ID: "second", Kind: basetypes.KindFunction, Name: "auth", FilePath: "routes.go"},
		},
	}

	EnsureRouteProvides(result)
	if len(result.Edges) != 0 {
		t.Fatalf("ambiguous handler edges = %d, want 0", len(result.Edges))
	}
}

// TestEnsureRouteProvidesSkipsCandidateRoutes verifies that fallback candidates are promoted only by resolution.
func TestEnsureRouteProvidesSkipsCandidateRoutes(t *testing.T) {
	result := &basetypes.ExtractionResult{
		Nodes: []*basetypes.Node{
			{ID: "route", Kind: basetypes.KindContract, FilePath: "routes.go", Meta: map[string]any{
				basetypes.MetaType:                  basetypes.ContractHTTP,
				basetypes.MetaRole:                  basetypes.ContractRoleProvider,
				basetypes.MetaRouterResolutionState: basetypes.RouterResolutionCandidate,
				basetypes.MetaContractMeta:          map[string]any{basetypes.MetaRouteHandlers: []string{"handler"}},
			}},
			{ID: "handler", Kind: basetypes.KindFunction, Name: "handler", FilePath: "routes.go"},
		},
	}

	EnsureRouteProvides(result)
	if len(result.Edges) != 0 {
		t.Fatalf("candidate route edges = %d, want 0", len(result.Edges))
	}
}
