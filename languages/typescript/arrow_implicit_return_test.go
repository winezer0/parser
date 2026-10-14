package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSArrowExpressionBodyReturnsParameter checks implicit arrow returns.
func TestTSArrowExpressionBodyReturnsParameter(t *testing.T) {
	src := []byte(`const identity = item => item;`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full-only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.options).Extract("arrow-return.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var paramID, ownerID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindParam && node.Name == "item" {
					paramID = node.ID
				}
				if node.Kind == basetypes.KindFunction && node.Name == "identity" {
					ownerID = node.ID
				}
			}
			if paramID == "" || ownerID == "" {
				t.Fatalf("missing param or closure: %q %q", paramID, ownerID)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.From == paramID && edge.To == ownerID {
					return
				}
			}
			t.Fatalf("missing implicit return value_flow: %q -> %q", paramID, ownerID)
		})
	}
}

// TestTSNestedArrowExpressionReturnsStayWithClosure checks callback and property owners.
func TestTSNestedArrowExpressionReturnsStayWithClosure(t *testing.T) {
	src := []byte(`function host(input: string) {
  consume(input, value => value);
  const box = { map: value => source(value) };
  return box;
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full-only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.options).Extract("nested-arrow.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			params := map[int]string{}
			closures := map[int]string{}
			var hostID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindParam && node.Name == "value" {
					params[node.StartLine] = node.ID
				}
				if node.Kind == basetypes.KindClosure {
					closures[node.StartLine] = node.ID
				}
				if node.Kind == basetypes.KindFunction && node.Name == "host" {
					hostID = node.ID
				}
			}
			if params[2] == "" || params[3] == "" || closures[2] == "" || closures[3] == "" || hostID == "" {
				t.Fatalf("missing nested arrow identities: params=%v closures=%v host=%q", params, closures, hostID)
			}
			parameterReturns, callReturns := 0, 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.From == params[2] && edge.To == closures[2] {
					parameterReturns++
				}
				if edge.Kind == basetypes.EdgeReturnsTo && basetypes.ToNodeFromID(edge.From).Name == "source" && edge.To == closures[3] {
					callReturns++
				}
				if (edge.Kind == basetypes.EdgeValueFlow || edge.Kind == basetypes.EdgeReturnsTo) && (edge.From == params[2] || basetypes.ToNodeFromID(edge.From).Name == "source") && edge.To == hostID {
					t.Fatalf("nested return attributed to host: %#v", edge)
				}
			}
			if parameterReturns != 1 || callReturns != 1 {
				t.Fatalf("nested returns: param=%d call=%d, want one each", parameterReturns, callReturns)
			}
		})
	}
}

// TestTSArrowImplicitReturnsRespectFullCandidates checks closure selection.
func TestTSArrowImplicitReturnsRespectFullCandidates(t *testing.T) {
	src := []byte(`function host() {
  consume(first => first);
  consume(second => second);
}`)
	baseline, err := NewTypeScriptExtractorWithOptions(pipeline.DefaultExtractOptions()).Extract("arrow-candidates.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := map[int]string{}
	params := map[int]string{}
	for _, node := range baseline.Nodes {
		if node.Kind == basetypes.KindClosure {
			closures[node.StartLine] = node.ID
		}
		if node.Kind == basetypes.KindParam {
			params[node.StartLine] = node.ID
		}
	}
	if closures[2] == "" || closures[3] == "" || params[2] == "" || params[3] == "" {
		t.Fatalf("missing candidate identities: closures=%v params=%v", closures, params)
	}
	options := pipeline.FullValueFlowForCandidates(closures[2])
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewTypeScriptExtractorWithOptions(options).Extract("arrow-candidates.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	selected, rejected := false, false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		if edge.From == params[2] && edge.To == closures[2] {
			selected = true
		}
		if edge.From == params[3] && edge.To == closures[3] {
			rejected = true
		}
	}
	if !selected || rejected {
		t.Fatalf("candidate implicit returns: selected=%v rejected=%v", selected, rejected)
	}
}
