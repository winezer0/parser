package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPConstructorPropertyKeepsQualifiedReceiver checks same-name classes across namespaces.
func TestPHPConstructorPropertyKeepsQualifiedReceiver(t *testing.T) {
	const source = `<?php
namespace X { class A { function ping() {} } }
namespace Y { class A { function ping() {} } }
namespace Z {
    class Holder {
        private $service;
        function __construct() { $this->service = new \X\A(); }
        function run() { $this->service->ping(); }
    }
}
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewPHPExtractorWithOptions(options).Extract("property_namespace.php", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeCalls || edge.Line != 8 {
				continue
			}
			target := basetypes.ToNodeFromID(edge.To)
			if target.Method != "ping" && target.Name != "ping" {
				continue
			}
			found = true
			if !target.IsResolved || target.QualName != "X.A.ping" {
				t.Errorf("constructor property resolved to wrong class: %#v", target)
			}
		}
		if !found {
			t.Error("missing property call")
		}
	}
}
