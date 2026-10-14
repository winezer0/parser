package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestLaravelMatchMethodsProduceDistinctContracts checks static method arrays and dynamic uncertainty.
func TestLaravelMatchMethodsProduceDistinctContracts(t *testing.T) {
	const source = `<?php
Route::match(['get', 'GET', 'POST'], '/items', 'ItemController@index');
Route::match([$method], '/dynamic', 'ItemController@index');
Route::match(['GET', $method], '/mixed', 'ItemController@index');
Route::match([], '/none', 'ItemController@index');
`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.opts).Extract("routes.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, node := range result.Nodes {
				if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkLaravel {
					continue
				}
				contract, _ := node.Meta[basetypes.MetaContractID].(string)
				got[contract] = node.ID
			}
			if len(got) != 2 || got["http::GET::/items"] == "" || got["http::POST::/items"] == "" || got["http::GET::/items"] == got["http::POST::/items"] {
				t.Errorf("route contracts=%#v", got)
			}
		})
	}
}
