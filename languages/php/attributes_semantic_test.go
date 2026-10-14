package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPAsEventListenerAttributeArgument verifies named class arguments and semantic edges.
func TestPHPAsEventListenerAttributeArgument(t *testing.T) {
	const source = `<?php
#[AsEventListener(event: App\Event\UserCreated::class)]
class UserListener {
 public function __invoke() {}
}

`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("attribute.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var annotated, consumed int
			for _, edge := range result.Edges {
				if edge == nil {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				switch edge.Kind {
				case basetypes.EdgeAnnotated:
					if edge.Meta[basetypes.MetaAttribute] == "AsEventListener" {
						annotated++
					}
				case basetypes.EdgeConsumes:
					if edge.Meta[basetypes.MetaSymfonyEvent] != "App\\Event\\UserCreated" || target.Name != "App\\Event\\UserCreated" {
						t.Errorf("unexpected event edge=%#v target=%#v", edge, target)
					}
					consumed++
				}
			}
			if annotated != 1 || consumed != 1 {
				t.Fatalf("attribute edges annotated/consumed=%d/%d, want 1/1", annotated, consumed)
			}
		})
	}
}
