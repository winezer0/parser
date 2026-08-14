package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestTypeScriptDataflow_BinaryPlusFlowsBothSidesToLocal(t *testing.T) {
	src := []byte(`function join(left: string, right: string) {
  const value = left + right;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing binary + flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_BinaryNullishCoalescingFlowsBothSidesToLocal(t *testing.T) {
	src := []byte(`function choose(left: string | undefined, right: string) {
  const value = left ?? right;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing binary ?? flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_BinaryComparisonDoesNotFlowToLocal(t *testing.T) {
	src := []byte(`function compare(left: string, right: string) {
  const value = left === right;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(to, "::[value]::[") && (strings.Contains(from, "::[left]::[") || strings.Contains(from, "::[right]::[")) {
			t.Fatalf("unexpected comparison flow into local value: %s -> %s", from, to)
		}
	}
}

func TestTypeScriptDataflow_UnaryBangFlowsToLocal(t *testing.T) {
	src := []byte(`function negate(input: boolean) {
  const value = !input;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "::[value]::[") {
			hasInputToValue = true
			break
		}
	}
	if !hasInputToValue {
		t.Fatal("missing !input -> local value flow")
	}
}

func TestTypeScriptDataflow_UnaryTypeofDoesNotFlowToLocal(t *testing.T) {
	src := []byte(`function describe(input: string) {
  const value = typeof input;
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(to, "::[value]::[") && strings.Contains(from, "::[input]::[") {
			t.Fatalf("unexpected typeof flow into local value: %s -> %s", from, to)
		}
	}
}

func TestTypeScriptDataflow_ArrayLiteralFlowsElementsToLocal(t *testing.T) {
	src := []byte(`function build(left: string, right: string) {
  const value = [left, right];
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing array flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_ObjectLiteralFlowsValuesToLocal(t *testing.T) {
	src := []byte(`function build(left: string, right: string) {
  const value = { left, right: right };
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing object flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}

func TestTypeScriptDataflow_SpreadElementFlowsIntoAggregate(t *testing.T) {
	src := []byte(`function build(input: string[]) {
  const value = [...input];
  return value;
}
`)
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasInputToValue bool
	for _, edge := range flows {
		if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "::[value]::[") {
			hasInputToValue = true
			break
		}
	}
	if !hasInputToValue {
		t.Fatal("missing spread input -> local value flow")
	}
}

func TestTypeScriptDataflow_TemplateStringFlowsSubstitutionsToLocal(t *testing.T) {
	src := []byte("function build(left: string, right: string) {\n  const value = `${left}-${right}`;\n  return value;\n}\n")
	extractor := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	flows := tsEdgesOfKind(result.Edges, basetypes.EdgeValueFlow)
	var hasLeftToValue, hasRightToValue bool
	for _, edge := range flows {
		from := edge.From
		to := edge.To
		if strings.Contains(from, "::[left]::[") && strings.Contains(to, "::[value]::[") {
			hasLeftToValue = true
		}
		if strings.Contains(from, "::[right]::[") && strings.Contains(to, "::[value]::[") {
			hasRightToValue = true
		}
	}
	if !hasLeftToValue || !hasRightToValue {
		t.Fatalf("missing template flows: left->value=%v right->value=%v", hasLeftToValue, hasRightToValue)
	}
}
