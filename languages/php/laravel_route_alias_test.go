package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestLaravelImportedRouteArrayHandler checks aliased facades and array handlers.
func TestLaravelImportedRouteArrayHandler(t *testing.T) {
	const source = `<?php
use Illuminate\Support\Facades\Route as WebRoute;
use App\Http\Controllers\UserController;
WebRoute::get('/users', [UserController::class, 'index']);
`
	result, err := NewPHPExtractor().Extract("web.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var routes int
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkLaravel {
			continue
		}
		if node.Meta[basetypes.MetaPath] != "/users" || node.Meta[basetypes.MetaHTTPMethod] != "GET" {
			t.Fatalf("route metadata = %#v", node.Meta)
		}
		handlers, _ := node.Meta[basetypes.MetaRouteHandlers].([]string)
		if len(handlers) != 1 || handlers[0] != `App\Http\Controllers\UserController.index` {
			t.Fatalf("route handlers = %#v", handlers)
		}
		routes++
	}
	if routes != 1 {
		t.Fatalf("Laravel routes=%d", routes)
	}
}

// TestUnrelatedRouteImportDoesNotEmitLaravelRoute checks facade identity.
func TestUnrelatedRouteImportDoesNotEmitLaravelRoute(t *testing.T) {
	const source = `<?php
use Other\Facades\Route;
Route::get('/users', 'UserController@index');
`
	result, err := NewPHPExtractor().Extract("other.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkLaravel {
			t.Fatalf("unrelated Route import emitted Laravel event: %#v", node)
		}
	}
	var calls int
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls {
			target := basetypes.ToNodeFromID(edge.To)
			if target.Method == "get" || target.Name == "get" {
				calls++
			}
		}
	}
	if calls != 1 {
		t.Fatalf("unrelated Route::get calls=%d", calls)
	}
}

// TestLaravelDynamicArrayMethodStaysUnconfirmed checks interpolated actions.
func TestLaravelDynamicArrayMethodStaysUnconfirmed(t *testing.T) {
	const source = `<?php
Route::get('/dynamic', [UserController::class, "in{$suffix}"]);
`
	result, err := NewPHPExtractor().Extract("dynamic.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkLaravel {
			t.Fatalf("dynamic action emitted confirmed route: %#v", node.Meta)
		}
	}
}
