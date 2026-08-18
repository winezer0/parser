package graphrelations

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestDeriveRouteDispatches(t *testing.T) {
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
			DeriveRouteDispatches(result)
			if len(result.Edges) != tt.wantEdges {
				t.Fatalf("edge count = %d, want %d", len(result.Edges), tt.wantEdges)
			}
		})
	}
}

func TestDeriveRouteDispatchesIsIdempotent(t *testing.T) {
	result := &basetypes.ExtractionResult{
		Nodes: []*basetypes.Node{
			{ID: "route", Kind: basetypes.KindContract, Meta: map[string]any{basetypes.MetaType: basetypes.ContractHTTP, basetypes.MetaRole: basetypes.ContractRoleProvider}},
			{ID: "handler", Kind: basetypes.KindFunction},
		},
		Edges: []*basetypes.Edge{{From: "handler", To: "route", Kind: basetypes.EdgeProvides}},
	}
	DeriveRouteDispatches(result)
	DeriveRouteDispatches(result)
	if len(result.Edges) != 1 {
		t.Fatalf("edge count = %d, want 1", len(result.Edges))
	}
}

func TestDeriveRouteDispatchesFromHandlerMetadata(t *testing.T) {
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
	DeriveRouteDispatches(result)
	if !hasRouteEdge(result.Edges, handlerID, routeID, basetypes.EdgeProvides) {
		t.Fatalf("handler metadata did not produce route edges: %#v", result.Edges)
	}
	DeriveRouteDispatches(result)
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
