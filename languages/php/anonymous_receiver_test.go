package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPAnonymousClassReceiverDoesNotClaimBaseType checks constructor type evidence.
func TestPHPAnonymousClassReceiverDoesNotClaimBaseType(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
function make() {
    $p = new class extends A { function ping() {} };
    $p->ping();
}
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewPHPExtractorWithOptions(options).Extract("anonymous.php", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeCalls || edge.Line != 5 {
				continue
			}
			target := basetypes.ToNodeFromID(edge.To)
			if target.Method != "ping" {
				continue
			}
			found = true
			if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
				t.Errorf("anonymous class call incorrectly claims base class: target=%#v meta=%#v", target, edge.Meta)
			}
		}
		if !found {
			t.Error("missing anonymous class call")
		}
	}
}

// TestPHPQualifiedConstructorKeepsNamespace checks distinct same-short-name classes.
func TestPHPQualifiedConstructorKeepsNamespace(t *testing.T) {
	const source = `<?php
namespace X { class A { function ping() {} } }
namespace Y { class A { function ping() {} } }
namespace Z {
    function run() {
        $p = new \X\A();
        $p->ping();
    }
}
`
	result, err := NewPHPExtractorWithOptions(pipeline.DefaultExtractOptions()).Extract("qualified.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 7 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Method != "ping" && target.Name != "ping" {
			continue
		}
		found = true
		if !target.IsResolved || target.QualName != "X.A.ping" || target.PkgName != "X" {
			t.Errorf("qualified receiver resolved to wrong class: %#v", target)
		}
	}
	if !found {
		t.Error("missing qualified receiver call")
	}
}
