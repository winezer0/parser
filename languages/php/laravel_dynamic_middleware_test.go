package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPLaravelDynamicOnlyDoesNotConfirmEveryAction checks unknown filters.
func TestPHPLaravelDynamicOnlyDoesNotConfirmEveryAction(t *testing.T) {
	const source = `<?php
class AuthMiddleware { function handle() {} }
class UserController {
    function __construct($actions) { $this->middleware(AuthMiddleware::class)->only($actions); }
    function index() {}
    function show() {}
}
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewPHPExtractorWithOptions(options).Extract("middleware_dynamic.php", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDispatchMacro] == "middleware" {
				t.Errorf("dynamic only filter confirmed action call: %#v", edge)
			}
		}
	}
}
