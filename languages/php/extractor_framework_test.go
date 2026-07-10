package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPhpDocFunctionTypeEdges 测试 PHPDoc @param 和 @return 类型边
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
	result, err := extractor.Extract("test.php", src)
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

	// 查找从函数发出的 TypedAs 边（指向 float 和 int）
	var typedAsEdges []*basetypes.Edge
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs && e.From == funcNode.ID {
			typedAsEdges = append(typedAsEdges, e)
		}
	}
	if len(typedAsEdges) < 2 {
		t.Fatalf("expected at least 2 TypedAs edges from function, got %d", len(typedAsEdges))
	}
	// 验证 @param float
	var foundFloat, foundInt bool
	for _, e := range typedAsEdges {
		toNode := basetypes.ParseToNode(e.To)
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

	// 查找从函数发出的 References 边（指向 @return 类型）
	var foundReturnRef bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReferences && e.From == funcNode.ID {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "float" {
				foundReturnRef = true
				break
			}
		}
	}
	if !foundReturnRef {
		t.Fatal("expected References edge from function to 'float' (from @return float)")
	}
}

// TestPhpDocMethodTypeEdges 测试方法 PHPDoc 类型边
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
	result, err := extractor.Extract("test.php", src)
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
		if e.Kind == basetypes.EdgeTypedAs && e.From == methodNode.ID {
			typedAsCount++
		}
	}
	if typedAsCount < 1 {
		t.Fatalf("expected at least 1 TypedAs edge from method, got %d", typedAsCount)
	}
}

// TestLaravelRouteGet 测试 Laravel Route::get 路由检测
func TestLaravelRouteGet(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\UserController;

Route::get('/users', 'UserController@index');
`)
	result, err := NewPHPExtractor().Extract("web.php", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := e.To
			if contains(to, "UserController") && contains(to, "index") {
				found = true
				if e.Meta == nil || e.Meta[basetypes.MetaVia] != "laravel.route" {
					t.Fatalf("expected via=laravel.route, got %v", e.Meta[basetypes.MetaVia])
				}
				if e.Meta == nil || e.Meta["route_method"] != "get" {
					t.Fatalf("expected route_method=get, got %v", e.Meta["route_method"])
				}
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls to UserController::index from Route::get")
	}
}

// TestLaravelRoutePost 测试 Laravel Route::post 路由检测
func TestLaravelRoutePost(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\PostController;

Route::post('/posts', 'PostController@store');
`)
	result, err := NewPHPExtractor().Extract("web.php", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls && contains(e.To, "PostController") && contains(e.To, "store") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls to PostController::store from Route::post")
	}
}

// TestLaravelRouteResource 测试 Laravel Route::resource 路由检测
func TestLaravelRouteResource(t *testing.T) {
	src := []byte(`<?php

use App\Http\Controllers\PhotoController;

Route::resource('/photos', 'PhotoController');
`)
	result, err := NewPHPExtractor().Extract("web.php", src)
	if err != nil {
		t.Fatal(err)
	}
	resourceActions := []string{"index", "create", "store", "show", "edit", "update", "destroy"}
	for _, action := range resourceActions {
		found := false
		for _, e := range result.Edges {
			if e.Kind == basetypes.EdgeCalls && contains(e.To, "PhotoController") && contains(e.To, action) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected EdgeCalls for resource action %s", action)
		}
	}
}

// TestLaravelRouteNoMatch 测试非路由调用不误报
func TestLaravelRouteNoMatch(t *testing.T) {
	src := []byte(`<?php

$result = Calculator::add(1, 2);
`)
	result, err := NewPHPExtractor().Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			if e.Meta != nil && e.Meta[basetypes.MetaVia] == "laravel.route" {
				t.Fatalf("unexpected laravel.route edge for non-Route call: %s", e.To)
			}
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
