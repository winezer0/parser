package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSFunctionExpressionCallsAndFlow checks callable ownership across all flow modes.
func TestJSFunctionExpressionCallsAndFlow(t *testing.T) {
	source := []byte(`function sink(v) { return v; }
function outer() {
    const cb = function(input) {
        const value = sink(input);
        return value;
    };
    const obj = {run: function(input) {
        return sink(input);
    }};
}
const top = function(input) {
    return sink(input);
};`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("callable_flow.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			owners := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure || node.Kind == basetypes.KindFunction && node.Name == "run" {
					owners[node.StartLine] = node.ID
				}
			}
			want := map[int]int{4: 3, 8: 7, 12: 11}
			for _, line := range want {
				if owners[line] == "" {
					t.Fatalf("missing owner at line %d: %#v", line, owners)
				}
			}
			calls, args := map[int]int{}, map[int]int{}
			for _, edge := range result.Edges {
				ownerLine, ok := want[edge.Line]
				if !ok {
					continue
				}
				switch edge.Kind {
				case basetypes.EdgeCalls:
					calls[edge.Line]++
					if edge.From != owners[ownerLine] || basetypes.ToNodeFromID(edge.To).Name != "sink" || edge.SourceCol == 0 {
						t.Errorf("line %d call = %#v", edge.Line, edge)
					}
				case basetypes.EdgeArgOf:
					args[edge.Line]++
					if edge.Meta[basetypes.MetaCallerCallable] != owners[ownerLine] || edge.Meta[basetypes.MetaArgIndex] != 1 {
						t.Errorf("line %d argument = %#v", edge.Line, edge)
					}
				}
			}
			for line := range want {
				if calls[line] != 1 || args[line] != 1 {
					t.Errorf("line %d calls/args = %d/%d, want 1/1", line, calls[line], args[line])
				}
			}
			var localID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindLocal && node.Name == "value" {
					localID = node.ID
				}
			}
			if localID == "" {
				t.Fatal("missing closure-local value")
			}
			var localOwner, localReturn, closureReturn bool
			for _, edge := range result.Edges {
				localOwner = localOwner || edge.Kind == basetypes.EdgeMemberOf && edge.From == localID && edge.To == owners[3]
				localReturn = localReturn || edge.Kind == basetypes.EdgeReturnsTo && edge.To == localID && edge.Line == 4
				closureReturn = closureReturn || edge.Kind == basetypes.EdgeValueFlow && edge.From == localID && edge.To == owners[3] && edge.Line == 5
			}
			if !localOwner || !localReturn || !closureReturn {
				t.Errorf("closure local/return facts = %v/%v/%v", localOwner, localReturn, closureReturn)
			}
		})
	}
}

// TestExtractAnonymousArrowDoesNotOwnEnclosingCall rejects line-only call attribution.
func TestExtractAnonymousArrowDoesNotOwnEnclosingCall(t *testing.T) {
	source := []byte(`const result = [1, 2, 3].map(x => x * 2);`)
	result, err := NewJavaScriptExtractor().Extract("test.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var arrowID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "<anonymous>" {
			arrowID = node.ID
		}
	}
	if arrowID == "" {
		t.Fatal("expected anonymous arrow function node")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == arrowID && basetypes.ToNodeFromID(edge.To).Name == "map" {
			t.Fatalf("arrow owns enclosing call: %#v", edge)
		}
	}
}

// TestJSFileLevelCallsUseFileOwner checks calls outside any callable body.
func TestJSFileLevelCallsUseFileOwner(t *testing.T) {
	source := []byte(`const value = sink(1);
const result = [1, 2].map(x => x * 2);
function outer() { sink(2); }`)
	result, err := NewJavaScriptExtractor().Extract("file_calls.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fileID, functionID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFile {
			fileID = node.ID
		}
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			functionID = node.ID
		}
	}
	if fileID == "" || functionID == "" {
		t.Fatalf("missing file/function owner: %q %q", fileID, functionID)
	}
	want := map[int]struct {
		name, owner string
	}{1: {name: "sink", owner: fileID}, 2: {name: "map", owner: fileID}, 3: {name: "sink", owner: functionID}}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line < 1 || edge.Line > 3 {
			continue
		}
		seen[edge.Line]++
		endpoint := basetypes.ToNodeFromID(edge.To)
		if edge.From != want[edge.Line].owner || endpoint.Name != want[edge.Line].name || edge.SourceCol == 0 {
			t.Errorf("line %d call = %#v, want %q -> %q", edge.Line, edge, want[edge.Line].owner, want[edge.Line].name)
		}
	}
	for line := range want {
		if seen[line] != 1 {
			t.Errorf("line %d calls = %d, want 1", line, seen[line])
		}
	}
}
