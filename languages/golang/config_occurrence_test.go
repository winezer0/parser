package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoConfigReadsPreserveSameLineOwners checks each AST occurrence.
func TestGoConfigReadsPreserveSameLineOwners(t *testing.T) {
	src := []byte(`package main
import "os"
func first() { os.Getenv("TOKEN"); os.Getenv("TOKEN") }; func second() { os.Getenv("TOKEN") }
`)
	result, err := NewGoExtractor().Extract("config.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	keyID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.ID] = node.Name
		}
		if node.Kind == basetypes.KindConfigKey && node.Name == "TOKEN" {
			if keyID != "" {
				t.Fatal("duplicate TOKEN configuration key")
			}
			keyID = node.ID
		}
	}
	if keyID == "" {
		t.Fatal("missing TOKEN configuration key")
	}
	reads := map[string][]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig && edge.Line == 3 {
			if edge.To != keyID {
				t.Fatalf("config read target = %q, want %q", edge.To, keyID)
			}
			reads[owners[edge.From]] = append(reads[owners[edge.From]], edge.SourceCol)
		}
	}
	if len(reads["first"]) != 2 || reads["first"][0] == reads["first"][1] || len(reads["second"]) != 1 || len(reads) != 2 {
		t.Fatalf("same-line config reads=%v", reads)
	}
}

// TestGoConfigReadInLiteralDoesNotClaimOuterFunction checks closure boundaries.
func TestGoConfigReadInLiteralDoesNotClaimOuterFunction(t *testing.T) {
	src := []byte(`package main
import "os"
func outer() { read := func() { os.Getenv("INNER") }; os.Getenv("OUTER"); read() }
`)
	result, err := NewGoExtractor().Extract("closure_config.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindConfigKey {
			keys[node.ID] = node.Name
		}
	}
	seen := map[string]bool{}
	owners := map[string]basetypes.NodeKind{}
	for _, node := range result.Nodes {
		owners[node.ID] = node.Kind
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig {
			seen[keys[edge.To]] = true
			if keys[edge.To] == "INNER" && owners[edge.From] != basetypes.KindClosure {
				t.Fatalf("INNER owner=%q", owners[edge.From])
			}
		}
	}
	if !seen["INNER"] || !seen["OUTER"] {
		t.Fatalf("closure config reads=%v", seen)
	}
}

// TestGoSameLineLiteralsOwnSeparateConfigReads checks distinct closure IDs.
func TestGoSameLineLiteralsOwnSeparateConfigReads(t *testing.T) {
	src := []byte(`package main
import "os"
func run() { first := func() { os.Getenv("FIRST") }; second := func() { os.Getenv("SECOND") }; _, _ = first, second }
`)
	result, err := NewGoExtractor().Extract("closures.go", src, nil)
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

// TestGoConfigKeyDecodesLiteralEscapes checks canonical environment identities.
func TestGoConfigKeyDecodesLiteralEscapes(t *testing.T) {
	src := []byte(`package main
import "os"
func run() { os.Getenv("PRE\x41"); os.Getenv(` + "`RAW`" + `) }
`)
	result, err := NewGoExtractor().Extract("escaped_config.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindConfigKey {
			keys[node.Name] = true
		}
	}
	if !keys["PREA"] || !keys["RAW"] || len(keys) != 2 {
		t.Fatalf("decoded config keys=%v", keys)
	}
}
