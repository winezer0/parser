package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestLaravelSameLineRouteCallsKeepOwners(t *testing.T) {
	const source = `<?php
use Illuminate\Support\Facades\Route;
class Routes { public function first() { Route::get('/first', 'UserController@index'); } public function second() { Route::get('/second', 'UserController@index'); } }
`
	result, err := NewPHPExtractor().Extract("routes.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := make(map[string]string)
	routes := make(map[string]string)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta != nil && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			routes[node.Meta[basetypes.MetaPath].(string)] = node.ID
		}
	}
	got := make(map[string]string)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		for path, routeID := range routes {
			if edge.To == routeID {
				got[path] = edge.From
			}
		}
	}
	if got["/first"] != owners["first"] || got["/second"] != owners["second"] {
		t.Fatalf("route owners=%v, want first=%s second=%s", got, owners["first"], owners["second"])
	}
}

func TestThinkPHPSameLineRouteCallsKeepOwners(t *testing.T) {
	const source = `<?php
class Routes { public function first() { \think\Route::get('/first', 'UserController@index'); } public function second() { \think\Route::get('/second', 'UserController@index'); } }
`
	result, err := NewPHPExtractor().Extract("routes.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := make(map[string]string)
	routes := make(map[string]string)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta != nil && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			routes[node.Meta[basetypes.MetaPath].(string)] = node.ID
		}
	}
	got := make(map[string]string)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		for path, routeID := range routes {
			if edge.To == routeID {
				got[path] = edge.From
			}
		}
	}
	if got["/first"] != owners["first"] || got["/second"] != owners["second"] {
		t.Fatalf("route owners=%v, want first=%s second=%s", got, owners["first"], owners["second"])
	}
}
