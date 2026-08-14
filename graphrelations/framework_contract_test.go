package graphrelations

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestNormalizeFrameworkMetadataRouteAndPubSub(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{Kind: basetypes.KindEvent, Meta: map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindRoute,
			basetypes.MetaPath:       "/users/:id/",
			basetypes.MetaHTTPMethod: "get",
			basetypes.MetaHandler:    "getUser",
		}},
		{Kind: basetypes.KindEvent, Meta: map[string]any{
			basetypes.MetaEventKind: basetypes.EventKindPubSub,
			basetypes.MetaName:      "orders.created",
		}},
	}}

	NormalizeFrameworkMetadata(result)

	route := result.Nodes[0].Meta
	if route[basetypes.MetaRoutePath] != "/users/{p1}" || route[basetypes.MetaPath] != "/users/{p1}" {
		t.Fatalf("route paths = %#v", route)
	}
	if route[basetypes.MetaRouteMethod] != "GET" || route[basetypes.MetaHTTPMethod] != "GET" {
		t.Fatalf("route methods = %#v", route)
	}
	if route[basetypes.MetaContractID] != "http::GET::/users/{p1}" {
		t.Fatalf("route contract = %#v", route[basetypes.MetaContractID])
	}
	handlers, _ := route[basetypes.MetaRouteHandlers].([]string)
	if len(handlers) != 1 || handlers[0] != "getUser" {
		t.Fatalf("route handlers = %#v", route[basetypes.MetaRouteHandlers])
	}
	if result.Nodes[1].Meta[basetypes.MetaTopic] != "orders.created" {
		t.Fatalf("pubsub topic = %#v", result.Nodes[1].Meta)
	}
}

func TestNormalizeFrameworkMetadataTRPCPreservesRPCPath(t *testing.T) {
	meta := map[string]any{
		basetypes.MetaEventKind:  basetypes.EventKindRoute,
		basetypes.MetaPath:       "app.user",
		basetypes.MetaHTTPMethod: "RPC",
		basetypes.MetaContractID: "trpc::RPC::app.user",
		basetypes.MetaFramework:  basetypes.FrameworkTRPC,
	}
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{{Kind: basetypes.KindEvent, Meta: meta}}}
	NormalizeFrameworkMetadata(result)
	if meta[basetypes.MetaPath] != "app.user" || meta[basetypes.MetaContractID] != "trpc::RPC::app.user" {
		t.Fatalf("tRPC metadata changed = %#v", meta)
	}
	if meta[basetypes.MetaRouteMethod] != "RPC" {
		t.Fatalf("tRPC route method = %#v", meta[basetypes.MetaRouteMethod])
	}
}

func TestNormalizeFrameworkMetadataDatabaseAliases(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{Kind: basetypes.KindTable, Meta: map[string]any{basetypes.MetaTableName: "users"}},
		{Kind: basetypes.KindColumn, Name: "user_id", Meta: map[string]any{}},
	}}
	NormalizeFrameworkMetadata(result)
	if result.Nodes[0].Meta[basetypes.MetaTable] != "users" || result.Nodes[0].Meta[basetypes.MetaTableName] != "users" {
		t.Fatalf("table metadata = %#v", result.Nodes[0].Meta)
	}
	if result.Nodes[1].Meta[basetypes.MetaColumn] != "user_id" {
		t.Fatalf("column metadata = %#v", result.Nodes[1].Meta)
	}
}
