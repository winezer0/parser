package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPLaravelProviderBindingsKeepTokenAndImplementation checks container facts.
func TestPHPLaravelProviderBindingsKeepTokenAndImplementation(t *testing.T) {
	const source = `<?php
class Contract {}
class Impl {}
class Provider {
    function register() { $this->app->bind(Contract::class, Impl::class); }
}
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewPHPExtractorWithOptions(options).Extract("provider.php", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		providerID := ""
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindType && node.Name == "Provider" {
				providerID = node.ID
			}
		}
		if providerID == "" {
			t.Fatal("missing Provider type")
		}
		var token, implementation bool
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeProvides || edge.From != providerID || edge.Line != 5 {
				continue
			}
			target := basetypes.ToNodeFromID(edge.To)
			if target.Name == "Contract" && edge.Meta[basetypes.MetaDIToken] == "Contract" && edge.Meta[basetypes.MetaBinding] == "bind" {
				token = true
			}
			if target.Name == "Impl" && edge.Meta[basetypes.MetaProvidesFor] == "Contract" && edge.Meta[basetypes.MetaBinding] == "useClass" {
				implementation = true
			}
		}
		if !token || !implementation {
			t.Errorf("provider edges: token=%v implementation=%v", token, implementation)
		}
	}
}
