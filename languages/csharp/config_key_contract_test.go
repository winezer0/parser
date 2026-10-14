package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpConfigKeySharedAcrossMethodsKeepsBothReads checks occurrence edges.
func TestCSharpConfigKeySharedAcrossMethodsKeepsBothReads(t *testing.T) {
	const source = `class Settings {
    string First() { return Environment.GetEnvironmentVariable("TOKEN"); }
    string Second() { return Environment.GetEnvironmentVariable("TOKEN"); }
}`
	result, err := NewCSharpExtractor().Extract("Settings.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	keyID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "First" || node.Name == "Second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindConfigKey && node.Name == "TOKEN" {
			keyID = node.ID
		}
	}
	if owners["First"] == "" || owners["Second"] == "" || keyID == "" {
		t.Fatalf("missing owners=%v key=%q", owners, keyID)
	}
	reads := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig && edge.To == keyID {
			reads[edge.From]++
		}
	}
	if reads[owners["First"]] != 1 || reads[owners["Second"]] != 1 || len(reads) != 2 {
		t.Fatalf("configuration reads=%v", reads)
	}
}

// TestCSharpConfigReadsUseASTOccurrences checks same-line ownership and comments.
func TestCSharpConfigReadsUseASTOccurrences(t *testing.T) {
	const source = `class Settings {
    // Environment.GetEnvironmentVariable("PHANTOM")
    void First() { var a = Environment.GetEnvironmentVariable("TOKEN"); var b = Environment.GetEnvironmentVariable("TOKEN"); } void Second() { var c = Environment.GetEnvironmentVariable("TOKEN"); }
}`
	result, err := NewCSharpExtractor().Extract("SameLine.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && (node.Name == "First" || node.Name == "Second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindConfigKey && node.Name == "PHANTOM" {
			t.Fatal("comment text created a configuration key")
		}
	}
	if owners["First"] == "" || owners["Second"] == "" {
		t.Fatalf("missing owners=%v", owners)
	}
	reads := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig && edge.Line == 3 {
			reads[edge.From]++
		}
	}
	if reads[owners["First"]] != 2 || reads[owners["Second"]] != 1 || len(reads) != 2 {
		t.Fatalf("same-line configuration reads=%v", reads)
	}
}

// TestCSharpComputedConfigKeyStaysUnconfirmed checks a nonliteral argument.
func TestCSharpComputedConfigKeyStaysUnconfirmed(t *testing.T) {
	const source = `class Settings {
    string Read(string suffix) { return Environment.GetEnvironmentVariable("PRE" + suffix); }
}`
	result, err := NewCSharpExtractor().Extract("Computed.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindConfigKey && node.Name == "PRE" {
			t.Fatal("computed environment key was confirmed as PRE")
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReadsConfig {
			t.Fatalf("computed environment key emitted reads_config: %#v", edge)
		}
	}
}
