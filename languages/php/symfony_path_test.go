package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestSymfonyRouteConstantPathDoesNotCreateFalseContract checks unresolved path expressions.
func TestSymfonyRouteConstantPathDoesNotCreateFalseContract(t *testing.T) {
	const source = `<?php
class Controller {
    #[Route(path: Routes::USERS)]
    public function users() {}
    #[Route(path: '/users/' . SUFFIX)]
    public function concatenated() {}
    #[Route(path: "/users/{$id}")]
    public function interpolated() {}
    #[Route(path: '/literal')]
    public function literal() {}
}
`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.opts).Extract("routes.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, node := range result.Nodes {
				if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkSymfony {
					continue
				}
				count++
				if node.Meta[basetypes.MetaContractID] != "http::ANY::/literal" || node.Meta[basetypes.MetaPath] != "/literal" {
					t.Errorf("unexpected confirmed route: %#v", node.Meta)
				}
			}
			if count != 1 {
				t.Errorf("confirmed routes=%d, want 1", count)
			}
		})
	}
}
