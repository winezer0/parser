package php

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestSymfonyRepeatedRoutes preserves each attribute without leaking method restrictions.
func TestSymfonyRepeatedRoutes(t *testing.T) {
	const source = `<?php
use Symfony\Component\Routing\Attribute\Route;
class Controller {
    #[Route('/first', methods: ['GET', 'POST'])]
    #[Route('/second')]
    #[Route(path: Paths::DYNAMIC)]
    public function items() {}
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{
		"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly,
	} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(options).Extract("routes.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"http::GET::/first": "GET", "http::POST::/first": "POST", "http::ANY::/second": "ANY"}
			seen := map[string]int{}
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkSymfony {
					continue
				}
				contract, _ := node.Meta[basetypes.MetaContractID].(string)
				wantLine := 4
				if contract == "http::ANY::/second" {
					wantLine = 5
				}
				if node.StartLine != wantLine {
					t.Errorf("%s line=%d, want %d", contract, node.StartLine, wantLine)
				}
				if want[contract] == "" || node.Meta[basetypes.MetaHTTPMethod] != want[contract] || !reflect.DeepEqual(node.Meta[basetypes.MetaRouteHandlers], []string{"items"}) {
					t.Errorf("route=%+v", node)
				}
				seen[contract]++
			}
			for contract := range want {
				if seen[contract] != 1 {
					t.Errorf("%s: count=%d, want 1", contract, seen[contract])
				}
			}
		})
	}
}
