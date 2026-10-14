package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPLaravelInterpolatedClassStaysUnconfirmed checks middleware and binding class evidence.
func TestPHPLaravelInterpolatedClassStaysUnconfirmed(t *testing.T) {
	const source = `<?php
class Controller {
    function __construct($suffix) { $this->middleware("Auth{$suffix}"); }
    function index() {}
    function register($suffix) { $this->app->bind("Contract{$suffix}", Service::class); }
}
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewPHPExtractorWithOptions(options).Extract("dynamic_class.php", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, edge := range result.Edges {
			if edge == nil {
				continue
			}
			if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDispatchMacro] == "middleware" {
				t.Errorf("confirmed dynamic middleware: %#v", edge)
			}
			if edge.Kind == basetypes.EdgeProvides {
				t.Errorf("confirmed dynamic binding: %#v", edge)
			}
		}
	}
}
