package php

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestThinkPHPRouteDetection(t *testing.T) {
	src := []byte(`<?php
\think\facade\Route::get('users', 'UserController@index');
\think\facade\Route::post('users', 'UserController@store');
\think\facade\Route::put('users/:id', 'UserController@update');
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("route.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	for _, e := range result.Edges {
		if e.Via == basetypes.ViaThinkPHPRoute {
			count++
		}
	}
	if count < 3 {
		t.Fatalf("expected at least 3 ThinkPHP route edges, got %d", count)
	}
}

func TestThinkPHPResourceRoute(t *testing.T) {
	src := []byte(`<?php
\think\facade\Route::resource('users', 'UserController');
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("route.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundResource bool
	for _, e := range result.Edges {
		if e.Via == basetypes.ViaThinkPHPRoute {
			foundResource = true
			break
		}
	}
	if !foundResource {
		t.Fatal("expected thinkphp.route edge for resource action 'index'")
	}
}

func TestThinkPHPFullNamespaceRoute(t *testing.T) {
	src := []byte(`<?php
\think\facade\Route::get('articles', 'ArticleController@index');
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("route.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, e := range result.Edges {
		if e.Via == basetypes.ViaThinkPHPRoute && strings.Contains(e.To, "ArticleController") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected thinkphp.route edge for fully qualified think facade Route")
	}
}

func TestThinkPHPRoutePath(t *testing.T) {
	src := []byte(`<?php
\think\Route::get('api/users', 'ApiController@list');
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("route.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, e := range result.Edges {
		if e.Via == basetypes.ViaThinkPHPRoute {
			path, ok := e.Meta[basetypes.MetaRoutePath].(string)
			if ok && path == "api/users" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected thinkphp.route edge with path 'api/users'")
	}
}

func TestThinkPHPRuleRoute(t *testing.T) {
	src := []byte(`<?php
\think\facade\Route::rule('items', 'ItemController@list', 'GET|POST');
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("route.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, e := range result.Edges {
		if e.Via == basetypes.ViaThinkPHPRoute {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected thinkphp.route edge for Rule method")
	}
}

func TestThinkPHPLaravelNotConfused(t *testing.T) {
	src := []byte(`<?php
Route::get('page', 'PageController@show');
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("web.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Bare Route::get() should be detected as Laravel, not ThinkPHP
	for _, e := range result.Edges {
		if e.Via == basetypes.ViaThinkPHPRoute {
			t.Fatal("bare Route::get should not be detected as ThinkPHP")
		}
	}
}

// TestThinkPHPHandlerFormats verifies slash and class-array controller syntax.
func TestThinkPHPHandlerFormats(t *testing.T) {
	src := []byte(`<?php
\think\facade\Route::get('users', 'user/index');
\think\facade\Route::post('users', [\app\controller\User::class, 'store']);`)
	result, err := NewPHPExtractor().Extract("route.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	handlers := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkThinkPHP {
			for _, handler := range node.Meta[basetypes.MetaRouteHandlers].([]string) {
				handlers[handler] = true
			}
		}
	}
	if !handlers["user.index"] || !handlers["app\\controller\\User.store"] {
		t.Fatalf("handlers = %#v", handlers)
	}
}

// TestThinkPHPNestedGroupsAndRuleMethods verifies final paths and method expansion.
func TestThinkPHPNestedGroupsAndRuleMethods(t *testing.T) {
	src := []byte(`<?php
\think\facade\Route::group('api', function () {
  \think\facade\Route::group('v1', function () {
    \think\facade\Route::rule('users/:id', 'user/read', 'GET|POST');
  });
});`)
	result, err := NewPHPExtractor().Extract("route.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaPath] == "/api/v1/users/{p1}" {
			methods[node.Meta[basetypes.MetaHTTPMethod].(string)] = true
		}
	}
	if !methods["GET"] || !methods["POST"] {
		t.Fatalf("methods = %#v", methods)
	}
}

// TestThinkPHPResourceEmitsHTTPEvents verifies conventional resource contracts.
func TestThinkPHPResourceEmitsHTTPEvents(t *testing.T) {
	src := []byte(`<?php \think\facade\Route::resource('users', 'UserController');`)
	result, err := NewPHPExtractor().Extract("route.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkThinkPHP {
			count++
		}
	}
	if count != 7 {
		t.Fatalf("resource events = %d, want 7", count)
	}
}
