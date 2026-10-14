package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestPhpDocFunctionTypeEdges tests PHPDoc @param and @return type edges.
func TestPhpDocFunctionTypeEdges(t *testing.T) {
	src := []byte(`<?php
/**
 * Calculate the total price.
 *
 * @param float $price The unit price
 * @param int $quantity The quantity
 * @return float The total price
 */
function calculateTotal($price, $quantity) {
    return $price * $quantity;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "calculateTotal" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'calculateTotal' not found")
	}

	// Find TypedAs edges emitted from the documented parameters.
	var typedAsEdges []*basetypes.Edge
	for _, e := range result.Edges {
		from := basetypes.ToNodeFromID(e.From)
		if e.Kind == basetypes.EdgeTypedAs && from.NodeKind == basetypes.KindParam && (from.Name == "price" || from.Name == "quantity") {
			typedAsEdges = append(typedAsEdges, e)
		}
	}
	if len(typedAsEdges) < 2 {
		t.Fatalf("expected documented parameter TypedAs edges, got %d", len(typedAsEdges))
	}
	// Verify @param float.
	var foundFloat, foundInt bool
	for _, e := range typedAsEdges {
		if e.Meta[basetypes.MetaTypeEvidence] != string(basetypes.TypeEvidenceAnnotated) {
			t.Fatalf("PHPDoc edge evidence = %#v", e.Meta)
		}
		toNode := basetypes.ToNodeFromID(e.To)
		if toNode.Name == "float" {
			foundFloat = true
		}
		if toNode.Name == "int" {
			foundInt = true
		}
	}
	if !foundFloat {
		t.Fatal("expected TypedAs edge to 'float' (from @param float $price)")
	}
	if !foundInt {
		t.Fatal("expected TypedAs edge to 'int' (from @param int $quantity)")
	}

	// Find the returns edge emitted from the function (pointing to the @return type).
	var foundReturnEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturns && e.From == funcNode.ID {
			toNode := basetypes.ToNodeFromID(e.To)
			if toNode.Name == "float" {
				foundReturnEdge = true
				break
			}
		}
	}
	if !foundReturnEdge {
		t.Fatal("expected returns edge from function to 'float' (from @return float)")
	}
}

// TestPhpDocMethodTypeEdges tests method PHPDoc type edges.
func TestPhpDocMethodTypeEdges(t *testing.T) {
	src := []byte(`<?php
class Calculator {
    /**
     * Add two numbers.
     *
     * @param int $a First number
     * @param int $b Second number
     * @return int The sum
     */
    public function add($a, $b) {
        return $a + $b;
    }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "add" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'add' not found")
	}

	var typedAsCount int
	for _, e := range result.Edges {
		from := basetypes.ToNodeFromID(e.From)
		if e.Kind == basetypes.EdgeTypedAs && from.NodeKind == basetypes.KindParam && (from.Name == "a" || from.Name == "b") {
			typedAsCount++
		}
	}
	if typedAsCount != 2 {
		t.Fatalf("expected 2 documented parameter TypedAs edges, got %d", typedAsCount)
	}
}

// TestLaravelRouteGet tests Laravel Route::get route detection.
func TestLaravelRouteGet(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\UserController;

Route::get('/users', 'UserController@index');
`)
	result, err := NewPHPExtractor().Extract("web.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkLaravel {
			handlers, _ := n.Meta[basetypes.MetaRouteHandlers].([]string)
			hasHandler := false
			for _, handler := range handlers {
				if handler == `App\Http\Controllers\UserController.index` {
					hasHandler = true
					break
				}
			}
			if hasHandler && n.Meta[basetypes.MetaHTTPMethod] == "GET" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected Laravel route event for UserController::index")
	}
	nodesByID := make(map[string]*basetypes.Node, len(result.Nodes))
	for _, node := range result.Nodes {
		if node != nil {
			nodesByID[node.ID] = node
		}
	}
	checked := false
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeEmits {
			continue
		}
		target := nodesByID[edge.To]
		if target == nil || target.Meta[basetypes.MetaFramework] != basetypes.FrameworkLaravel {
			continue
		}
		source := nodesByID[edge.From]
		if source == nil || !basetypes.IsScopeNodeKind(source.Kind) {
			t.Fatalf("Laravel route source is not an emitted scope node: %#v", edge)
		}
		checked = true
	}
	if !checked {
		t.Fatal("expected Laravel route EdgeEmits edge")
	}
}

func TestLaravelRouteRegistrationDoesNotEmitCall(t *testing.T) {
	result, err := NewPHPExtractor().Extract("web.php", []byte(`<?php
Route::get('/users', 'UserController@index');`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls {
			t.Fatalf("Laravel route registration emitted EdgeCalls: %#v", edge)
		}
	}
}

// TestLaravelRoutePost tests Laravel Route::post route detection.
func TestLaravelRoutePost(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\PostController;

Route::post('/posts', 'PostController@store');
`)
	result, err := NewPHPExtractor().Extract("web.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkLaravel {
			handlers, _ := n.Meta[basetypes.MetaRouteHandlers].([]string)
			hasHandler := false
			for _, handler := range handlers {
				if handler == `App\Http\Controllers\PostController.store` {
					hasHandler = true
					break
				}
			}
			if hasHandler {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected Laravel route event for PostController::store")
	}
}

// TestLaravelRouteResource tests Laravel Route::resource route detection.
func TestLaravelRouteResource(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\PhotoController;

Route::resource('/photos', 'PhotoController');
`)
	result, err := NewPHPExtractor().Extract("web.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	resourceActions := []string{
		`App\Http\Controllers\PhotoController.index`, `App\Http\Controllers\PhotoController.create`,
		`App\Http\Controllers\PhotoController.store`, `App\Http\Controllers\PhotoController.show`,
		`App\Http\Controllers\PhotoController.edit`, `App\Http\Controllers\PhotoController.update`,
		`App\Http\Controllers\PhotoController.destroy`,
	}
	var handlerCandidates []string
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindEvent || n.Meta[basetypes.MetaFramework] != basetypes.FrameworkLaravel {
			continue
		}
		if handlers, ok := n.Meta[basetypes.MetaRouteHandlers].([]string); ok {
			handlerCandidates = append(handlerCandidates, handlers...)
		}
	}
	require.ElementsMatch(t, resourceActions, handlerCandidates)
}

// TestLaravelRouteNoMatch tests that non-route calls are not reported as false positives.
func TestLaravelRouteNoMatch(t *testing.T) {
	src := []byte(`<?php

$result = Calculator::add(1, 2);
`)
	result, err := NewPHPExtractor().Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == basetypes.FrameworkLaravel {
			t.Fatalf("unexpected Laravel route event for non-Route call: %#v", n.Meta)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsStr(s, substr)
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
