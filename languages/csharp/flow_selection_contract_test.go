package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// TestCSharpFullFlowSelectionRestrictsComplexArguments keeps skipped methods outside the full-flow candidate set.
func TestCSharpFullFlowSelectionRestrictsComplexArguments(t *testing.T) {
	const source = `class Service {
 void Sink(int x) {}
 void Pick(int chosen) { Sink(chosen+1); }
 void Skip(int other) { Sink(other+1); }
}`
	base, err := NewCSharpExtractor().Extract("selection.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var owner, chosen, other string
	for _, node := range base.Nodes {
		if node.Name == "Pick" && node.Kind == basetypes.KindMethod {
			owner = node.ID
		}
		if node.Name == "chosen" && node.Kind == basetypes.KindParam {
			chosen = node.ID
		}
		if node.Name == "other" && node.Kind == basetypes.KindParam {
			other = node.ID
		}
	}
	if owner == "" || chosen == "" || other == "" {
		t.Fatal("missing candidate identities")
	}
	options := pipeline.FullValueFlowForCandidates(owner)
	result, err := NewCSharpExtractorWithOptions(options).Extract("selection.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf {
			continue
		}
		if edge.From == other {
			t.Fatal("unselected method emitted complex argument flow")
		}
		if edge.From == chosen {
			found = true
		}
	}
	if !found {
		t.Fatal("selected method lost argument flow")
	}
}

// TestCSharpStagesWithoutPriorCollection tolerate empty extraction context without inventing facts.
func TestCSharpStagesWithoutPriorCollection(t *testing.T) {
	h := NewCSharpHandler()
	t.Cleanup(func() {
		if err := h.Close(); err != nil {
			t.Error(err)
		}
	})
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "empty.cs", Language: basetypes.LanguageCSharp, Result: result})
	ctx := &basetypes.HandlerCtx{}
	h.ProcessCalls(nil, em, ctx)
	h.ProcessStructuralFacts(nil, em, ctx)
	h.ProcessBaseValueFlow(nil, em, nil)
	h.ProcessFullValueFlow(nil, em, nil)
	h.ProcessClosures(nil, em, nil)
	h.ProcessSQL(nil, em, nil)
	if len(result.Nodes) != 0 || len(result.Edges) != 0 {
		t.Fatalf("empty stages emitted nodes=%v edges=%v", result.Nodes, result.Edges)
	}
}
