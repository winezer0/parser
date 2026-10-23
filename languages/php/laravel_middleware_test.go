package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPLaravelMiddlewareOnlyBindsSelectedAction checks the middleware call chain.
func TestPHPLaravelMiddlewareOnlyBindsSelectedAction(t *testing.T) {
	const source = `<?php
class AuthMiddleware { function handle() {} }
class UserController {
    function __construct() { $this->middleware(AuthMiddleware::class)->only(['index']); }
    function index() {}
    function show() {}
}
`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("middleware.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owners := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.TypeName == "usercontroller" {
					owners[node.Name] = node.ID
				}
			}
			seen := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDispatchMacro] != "middleware" {
					continue
				}
				seen++
				target := basetypes.ToNodeFromID(edge.To)
				if edge.From != owners["index"] || target.TypeName != "AuthMiddleware" || target.Name != "handle" || edge.Line != 4 {
					t.Errorf("wrong middleware edge: %#v target=%#v", edge, target)
				}
			}
			if seen != 1 {
				t.Errorf("middleware edges=%d, want 1", seen)
			}
		})
	}
}
