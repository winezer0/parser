package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestSymfonyRouteMethodArrays checks one route fact per known HTTP method.
func TestSymfonyRouteMethodArrays(t *testing.T) {
	const source = `<?php
class Controller {
    #[Route('/single', methods: ['GET'])]
    public function single() {}
    #[Route('/multi/{id}', methods: ['GET', 'POST'])]
    public function multi() {}
    #[Route('/dynamic', methods: [METHOD])]
    public function dynamic() {}
    #[Route('/interpolated', methods: ["G{$verb}"])]
    public function interpolated() {}
}`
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
			want := map[string]string{
				"http::GET::/single":      "/single",
				"http::GET::/multi/{p1}":  "/multi/{p1}",
				"http::POST::/multi/{p1}": "/multi/{p1}",
			}
			seen := map[string]int{}
			for _, node := range result.Nodes {
				if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkSymfony {
					continue
				}
				contract, _ := node.Meta[basetypes.MetaContractID].(string)
				path, ok := want[contract]
				if !ok || node.Meta[basetypes.MetaPath] != path || node.Meta[basetypes.MetaHTTPMethod] != contract[6:len(contract)-len(path)-2] {
					t.Errorf("unexpected route: contract=%q meta=%#v", contract, node.Meta)
				}
				seen[contract]++
			}
			if len(seen) != len(want) {
				t.Errorf("routes=%#v, want %#v", seen, want)
			}
			for contract := range want {
				if seen[contract] != 1 {
					t.Errorf("%s count=%d, want 1", contract, seen[contract])
				}
			}
		})
	}
}
