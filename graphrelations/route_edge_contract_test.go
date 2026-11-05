package graphrelations

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestValidateRouteEdgeContracts(t *testing.T) {
	routeID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: "/users", IsResolved: true}.ToNodeID()
	routerFactID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: "router_fact:mount", IsResolved: true}.ToNodeID()
	tests := []struct {
		name      string
		target    string
		eventKind string
		from      string
		valid     bool
	}{
		{name: "file scope", target: routeID, eventKind: basetypes.EventKindRoute, from: basetypes.ToNode{NodeKind: basetypes.KindFile, Name: "routes.go", IsResolved: true}.ToNodeID(), valid: true},
		{name: "closure scope", target: routeID, eventKind: basetypes.EventKindRoute, from: basetypes.ToNode{NodeKind: basetypes.KindClosure, Name: "literal", IsResolved: true}.ToNodeID(), valid: true},
		{name: "function scope", target: routeID, eventKind: basetypes.EventKindRoute, from: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "register", IsResolved: true}.ToNodeID(), valid: true},
		{name: "unresolved method without local node", target: routeID, eventKind: basetypes.EventKindRoute, from: basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "external", IsResolved: false}.ToNodeID(), valid: true},
		{name: "router fact file scope", target: routerFactID, eventKind: basetypes.EventKindRouterFact, from: basetypes.ToNode{NodeKind: basetypes.KindFile, Name: "routes.go", IsResolved: true}.ToNodeID(), valid: true},
		{name: "type scope rejected", target: routeID, eventKind: basetypes.EventKindRoute, from: basetypes.ToNode{NodeKind: basetypes.KindType, Name: "Router", IsResolved: true}.ToNodeID(), valid: false},
		{name: "package scope rejected", target: routeID, eventKind: basetypes.EventKindRoute, from: basetypes.ToNode{NodeKind: basetypes.KindPackage, Name: "app", IsResolved: true}.ToNodeID(), valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{
				Nodes: []*basetypes.Node{{ID: test.target, Kind: basetypes.KindEvent, Meta: map[string]any{
					basetypes.MetaEventKind: test.eventKind,
				}}},
				Edges: []*basetypes.Edge{{From: test.from, To: test.target, Kind: basetypes.EdgeEmits}},
			}
			err := ValidateRouteEdgeContracts(result)
			if test.valid && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("expected route validation error")
			}
		})
	}
}

func TestValidateRouteEdgeContractsIgnoresNonRouteEvents(t *testing.T) {
	target := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: "log", IsResolved: true}.ToNodeID()
	from := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "Logger", IsResolved: true}.ToNodeID()
	result := &basetypes.ExtractionResult{
		Nodes: []*basetypes.Node{{ID: target, Kind: basetypes.KindEvent, Meta: map[string]any{basetypes.MetaEventKind: basetypes.EventKindLog}}},
		Edges: []*basetypes.Edge{{From: from, To: target, Kind: basetypes.EdgeEmits}},
	}
	if err := ValidateRouteEdgeContracts(result); err != nil {
		t.Fatalf("non-route EdgeEmits was rejected: %v", err)
	}
}
