package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPQualifiedInheritanceKeepsDistinctTargets checks same-short-name relations.
func TestPHPQualifiedInheritanceKeepsDistinctTargets(t *testing.T) {
	const source = `<?php
namespace X { class A {} interface I {} }
namespace Y { class A {} interface I {} }
namespace Z { class B extends \X\A implements \X\I {} }
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewPHPExtractorWithOptions(options).Extract("inherit.php", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		var extends, implements bool
		for _, edge := range result.Edges {
			if edge.Line != 4 || edge.Kind != basetypes.EdgeExtends && edge.Kind != basetypes.EdgeImplements {
				continue
			}
			target := basetypes.ToNodeFromID(edge.To)
			if edge.Kind == basetypes.EdgeExtends {
				extends = true
				if !target.IsResolved || target.QualName != "x\\a" {
					t.Errorf("wrong extends target: %#v", target)
				}
			} else {
				implements = true
				if !target.IsResolved || target.QualName != "x\\i" {
					t.Errorf("wrong implements target: %#v", target)
				}
			}
		}
		if !extends || !implements {
			t.Errorf("relations: extends=%v implements=%v", extends, implements)
		}
	}
}
