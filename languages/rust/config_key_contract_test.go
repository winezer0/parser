package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustConfigReadsPreserveOccurrences checks owner, position, and uncertain keys.
func TestRustConfigReadsPreserveOccurrences(t *testing.T) {
	src := []byte(`fn first() { std::env::var("TOKEN"); std::env::var("TOKEN"); } fn second() { std::env::var("TOKEN"); }
fn dynamic() { std::env::var("PRE".to_owned() + suffix); }
// std::env::var("COMMENT")
`)
	result, err := NewRustExtractor().Extract("config.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			owners[node.ID] = node.Name
		}
		if node.Kind == basetypes.KindConfigKey && node.Name != "TOKEN" {
			t.Errorf("unexpected config key %q", node.Name)
		}
	}
	byOwner := map[string][]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReadsConfig {
			continue
		}
		byOwner[owners[edge.From]] = append(byOwner[owners[edge.From]], edge.SourceCol)
		if edge.Line != 1 || edge.SourceCol <= 0 {
			t.Errorf("config position: %#v", edge)
		}
	}
	if len(byOwner["first"]) != 2 || byOwner["first"][0] == byOwner["first"][1] || len(byOwner["second"]) != 1 || len(byOwner) != 2 {
		t.Fatalf("config read owners: %#v", byOwner)
	}
}

// TestRustConfigReadInClosureDoesNotClaimOuterFunction checks callable ownership.
func TestRustConfigReadInClosureDoesNotClaimOuterFunction(t *testing.T) {
	src := []byte(`fn outer() { let read = || std::env::var("INNER"); std::env::var("OUTER"); let _ = read(); }`)
	result, err := NewRustExtractor().Extract("closure_config.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	owners := map[string]basetypes.NodeKind{}
	for _, node := range result.Nodes {
		owners[node.ID] = node.Kind
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReadsConfig {
			continue
		}
		for _, node := range result.Nodes {
			if node.ID == edge.To {
				seen[node.Name] = true
				if node.Name == "INNER" && owners[edge.From] != basetypes.KindClosure {
					t.Fatalf("INNER owner kind=%q", owners[edge.From])
				}
			}
		}
	}
	if !seen["INNER"] || !seen["OUTER"] {
		t.Fatalf("closure config attribution: %#v", seen)
	}
}

// TestRustSameLineClosuresOwnSeparateConfigReads checks closure identities.
func TestRustSameLineClosuresOwnSeparateConfigReads(t *testing.T) {
	src := []byte(`fn run() { let first = || std::env::var("FIRST"); let second = || std::env::var("SECOND"); let _ = (first, second); }`)
	result, err := NewRustExtractor().Extract("closures.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]basetypes.NodeKind{}
	keys := map[string]string{}
	for _, node := range result.Nodes {
		kinds[node.ID] = node.Kind
		if node.Kind == basetypes.KindConfigKey {
			keys[node.ID] = node.Name
		}
	}
	readers := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig && keys[edge.To] != "" {
			if kinds[edge.From] != basetypes.KindClosure || edge.SourceCol <= 0 {
				t.Fatalf("invalid closure read: %#v", edge)
			}
			readers[keys[edge.To]] = edge.From
		}
	}
	if readers["FIRST"] == "" || readers["SECOND"] == "" || readers["FIRST"] == readers["SECOND"] {
		t.Fatalf("same-line closure readers=%v", readers)
	}
}
