package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppSameLineFunctionsKeepFieldOwners checks byte-range ownership.
func TestCppSameLineFunctionsKeepFieldOwners(t *testing.T) {
	const source = `class Box { public: int value; };
void first(Box& box) { box.value = 1; } void second(Box& box) { int n = box.value; }
`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCppExtractorWithOptions(mode.opts).Extract("same-line-owner.cpp", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			first, second, field := "", "", ""
			for _, node := range result.Nodes {
				switch {
				case node.Kind == basetypes.KindFunction && node.Name == "first":
					first = node.ID
				case node.Kind == basetypes.KindFunction && node.Name == "second":
					second = node.ID
				case node.Kind == basetypes.KindField && node.Name == "value":
					field = node.ID
				}
			}
			if first == "" || second == "" || field == "" {
				t.Fatalf("node IDs first=%q second=%q field=%q", first, second, field)
			}
			writes, reads := 0, 0
			for _, edge := range result.Edges {
				if edge.To != field {
					continue
				}
				if edge.Kind == basetypes.EdgeWrites {
					writes++
					if edge.From != first {
						t.Errorf("write owner=%q, want first", edge.From)
					}
				}
				if edge.Kind == basetypes.EdgeReads {
					reads++
					if edge.From != second {
						t.Errorf("read owner=%q, want second", edge.From)
					}
				}
			}
			if writes != 1 || reads != 1 {
				t.Errorf("field facts writes=%d reads=%d, want one each", writes, reads)
			}
		})
	}
}

// TestCppSameLineCallersKeepDistinctReceivers checks call and type ownership.
func TestCppSameLineCallersKeepDistinctReceivers(t *testing.T) {
	const source = `class Alpha { public: void ping() {} }; class Beta { public: void pong() {} };
void first() { Alpha item; item.ping(); } void second() { Beta item; item.pong(); }
`
	result, err := NewCppExtractor().Extract("same-line-calls.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 2 {
			continue
		}
		method := basetypes.ToNodeFromID(edge.To).Method
		if method == "" {
			for _, node := range result.Nodes {
				if node.ID == edge.To {
					method = node.Name
				}
			}
		}
		if method != "ping" && method != "pong" {
			continue
		}
		seen[method] = true
		wantOwner, wantType := owners["first"], "Alpha"
		if method == "pong" {
			wantOwner, wantType = owners["second"], "Beta"
		}
		if edge.From != wantOwner || edge.Meta[basetypes.MetaReceiverType] != wantType {
			t.Errorf("%s call owner=%q receiver=%v, want %q/%s", method, edge.From, edge.Meta[basetypes.MetaReceiverType], wantOwner, wantType)
		}
	}
	if !seen["ping"] || !seen["pong"] {
		t.Fatalf("same-line calls=%v, want ping and pong", seen)
	}
}
