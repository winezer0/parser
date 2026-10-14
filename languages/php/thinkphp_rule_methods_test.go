package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestThinkPHPRuleMethodsRequireLiteral checks exact route contracts for rule methods.
func TestThinkPHPRuleMethodsRequireLiteral(t *testing.T) {
	const source = `<?php
\think\facade\Route::rule('items', 'ItemController@index', 'get|POST');
\think\facade\Route::rule('dynamic', 'ItemController@index', $method);
\think\facade\Route::rule('invalid', 'ItemController@index', 'GET|NONSENSE');
`
	result, err := NewPHPExtractor().Extract("route.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkThinkPHP {
			continue
		}
		got[node.Meta[basetypes.MetaContractID].(string)] = true
	}
	if len(got) != 2 || !got["http::GET::/items"] || !got["http::POST::/items"] {
		t.Fatalf("contracts = %#v", got)
	}
}
