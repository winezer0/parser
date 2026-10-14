package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestLaravelControllerAliasDoesNotBindUnrelatedAction checks route ownership.
func TestLaravelControllerAliasDoesNotBindUnrelatedAction(t *testing.T) {
	const source = `<?php
use Illuminate\Support\Facades\Route;
use App\Http\Controllers\UserController as Users;
class OtherController { public function index() {} }
Route::get('/users', [Users::class, 'index']);
`
	result, err := NewPHPExtractor().Extract("routes.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var routeID, unrelatedID string
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkLaravel {
			routeID = node.ID
			handlers, _ := node.Meta[basetypes.MetaRouteHandlers].([]string)
			if len(handlers) != 1 || handlers[0] != `App\Http\Controllers\UserController.index` {
				t.Fatalf("aliased controller handlers=%#v", handlers)
			}
		}
		if node.Kind == basetypes.KindMethod && node.TypeName == "OtherController" && node.Name == "index" {
			unrelatedID = node.ID
		}
	}
	if routeID == "" || unrelatedID == "" {
		t.Fatalf("route=%q unrelated=%q", routeID, unrelatedID)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeProvides && edge.From == unrelatedID && edge.To == routeID {
			t.Fatalf("unrelated method provides aliased controller route: %#v", edge)
		}
	}
}
