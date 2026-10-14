package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestLaravelInterpolatedPathStaysUnconfirmed checks dynamic paths do not produce confirmed route events.
func TestLaravelInterpolatedPathStaysUnconfirmed(t *testing.T) {
	const source = `<?php
Route::get("/users/{$id}", 'UserController@show');
Route::get('/users', 'UserController@index');
`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.opts).Extract("web.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, node := range result.Nodes {
				if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkLaravel {
					continue
				}
				count++
				if node.Meta[basetypes.MetaContractID] != "http::GET::/users" {
					t.Errorf("unexpected route: %#v", node.Meta)
				}
			}
			if count != 1 {
				t.Errorf("routes=%d, want 1", count)
			}
		})
	}
}
