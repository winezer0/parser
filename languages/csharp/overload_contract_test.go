package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpSameArityOverloadsRemainUnresolved checks ambiguous method targets.
func TestCSharpSameArityOverloadsRemainUnresolved(t *testing.T) {
	const source = `class Box {
    int Convert(int value) { return value; }
    string Convert(string value) { return value; }
}
class Use { int Run(Box box, int value) { return box.Convert(value); } }`
	result, err := NewCSharpExtractor().Extract("overload.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := ""
	converts := make([]string, 0)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Run" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "Convert" {
			converts = append(converts, node.ID)
		}
	}
	if owner == "" {
		t.Fatal("missing Run method")
	}
	if methodID := buildCSharpMethodIndex(result)["Box::Convert"]; methodID != "" {
		t.Fatalf("ambiguous method index=%q, methods=%v", methodID, converts)
	}
	calls := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.From != owner || edge.Line != 5 {
			continue
		}
		calls++
		if basetypes.IsResolvedTarget(edge.To) {
			t.Errorf("ambiguous Convert call resolved to %q; methods=%v meta=%v", edge.To, converts, edge.Meta)
		}
	}
	if calls != 1 {
		t.Fatalf("Convert calls=%d, want one", calls)
	}
}

func TestCSharpDifferentArityOverloadResolvesUniquely(t *testing.T) {
	const source = `class Box {
    int Convert(int value) { return value; }
    int Convert(int left, int right) { return left + right; }
}
class Use { int Run(Box box, int value) { return box.Convert(value); } }`
	result, err := NewCSharpExtractor().Extract("arity.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, target := "", ""
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod || node.Name != "Run" && node.Name != "Convert" {
			continue
		}
		if node.Name == "Run" {
			owner = node.ID
			continue
		}
		if node.ArgCount != nil && node.ArgCount.Contains(1) {
			target = node.ID
		}
	}
	if owner == "" || target == "" {
		t.Fatalf("owner=%q target=%q", owner, target)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == owner && edge.Line == 5 {
			if edge.To != target {
				t.Fatalf("call target=%q, want one-argument overload %q", edge.To, target)
			}
			return
		}
	}
	t.Fatal("missing one-argument overload call")
}

func TestCSharpUniqueArityOverloadKeepsFlowTargets(t *testing.T) {
	const source = `class Box {
    int Convert(int value) { return value; }
    int Convert(int left, int right) { return left + right; }
}
class Use { int Run(Box box, int value) { int output = box.Convert(value); return output; } }`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewCSharpExtractorWithOptions(tc.options).Extract("flow-overload.cs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			methodID, outputID := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "Convert" && node.ArgCount != nil && node.ArgCount.Contains(1) {
					methodID = node.ID
				}
				if node.Kind == basetypes.KindLocal && node.Name == "output" {
					outputID = node.ID
				}
			}
			if methodID == "" || outputID == "" {
				t.Fatalf("method=%q output=%q", methodID, outputID)
			}
			seenArg, seenResult := false, false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && edge.To == methodID && edge.Line == 5 {
					seenArg = true
				}
				if edge.Kind == basetypes.EdgeReturnsTo && edge.From == methodID && edge.To == outputID && edge.Line == 5 {
					seenResult = true
				}
			}
			if !seenArg || !seenResult {
				t.Fatalf("arg_of=%v returns_to=%v, want unique method targets", seenArg, seenResult)
			}
		})
	}
}
