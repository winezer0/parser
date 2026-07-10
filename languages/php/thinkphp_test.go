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
	result, err := extractor.Extract("route.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	for _, e := range result.Edges {
		if e.Meta != nil && e.Meta[basetypes.MetaVia] == "thinkphp.route" {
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
	result, err := extractor.Extract("route.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var foundResource bool
	for _, e := range result.Edges {
		if e.Meta != nil && e.Meta[basetypes.MetaVia] == "thinkphp.route" {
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
	result, err := extractor.Extract("route.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, e := range result.Edges {
		if e.Meta != nil && e.Meta[basetypes.MetaVia] == "thinkphp.route" && strings.Contains(e.To, "ArticleController") {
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
	result, err := extractor.Extract("route.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, e := range result.Edges {
		if e.Meta != nil && e.Meta[basetypes.MetaVia] == "thinkphp.route" {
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
	result, err := extractor.Extract("route.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, e := range result.Edges {
		if e.Meta != nil && e.Meta[basetypes.MetaVia] == "thinkphp.route" {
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
	result, err := extractor.Extract("web.php", src)
	if err != nil {
		t.Fatal(err)
	}

	// Bare Route::get() should be detected as Laravel, not ThinkPHP
	for _, e := range result.Edges {
		if e.Meta != nil && e.Meta[basetypes.MetaVia] == "thinkphp.route" {
			t.Fatal("bare Route::get should not be detected as ThinkPHP")
		}
	}
}
