package pipeline_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/pipeline"
)

type snapshotFixture struct {
	filePath       string
	source         []byte
	expectedDigest string
	newPipe        func() *pipeline.ExtractPipeline
}

// TestRepeatedExtractionPreservesNodeAndEdgeSnapshot verifies deterministic semantic output after index reuse.
func TestRepeatedExtractionPreservesNodeAndEdgeSnapshot(t *testing.T) {
	fixtures := []snapshotFixture{
		{"main.c", []byte("int main() { int value = 1; return value; }\n"), "2906de95816b0a86d7478d95fafeb4a2295ed396fe9367934f7bc01178a8e9f6", func() *pipeline.ExtractPipeline { return c_lang.NewCExtractor() }},
		{"main.cpp", []byte("int main() { int value = 1; return value; }\n"), "becf637d363826f2e2aa5932f8e1400e2388e76a1dd3bc2a2f85f843d186491c", func() *pipeline.ExtractPipeline { return cpp.NewCppExtractor() }},
		{"Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), "ba09462aa0045309ba425849d944062b023ae86d63632563a14266f543963977", func() *pipeline.ExtractPipeline { return csharp.NewCSharpExtractor() }},
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "47105e32c2c02465476bc29ad057a10349c00b589ff82e6dd55eec3418269f11", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"Main.java", []byte("class Main { int run() { int value = 1; return value; } }\n"), "2ddac767a00fba57d1bf879f188759a778acce5ac84e998400b90a449ad7837d", func() *pipeline.ExtractPipeline { return java.NewJavaExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "11aacd4e26f2d510602dfeec3c8fe2dca72afa4ff7067bd111305f618ff94634", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		{"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), "a65be42d8083cafeb243dcc68f4c2dd026c76bf74081388e09862fce73a518fd", func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		{"main.php", []byte("<?php function main() { $value = 1; return $value; }\n"), "be50c4289e098e7b04cdbb0d4a18976fb2cbad7a938f2e2c657ff9e2a0ff04fa", func() *pipeline.ExtractPipeline { return php.NewPHPExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "c3cd4e9cd2873586492867691e2c450f981eafd15b57d0df3efc8092b17e60d3", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		{"main.rs", []byte("fn main() { let value = 1; println!(\"{}\", value); }\n"), "b89325c1caba41df50db10248f8d275cc12724cc7854da4343be31952ca296ba", func() *pipeline.ExtractPipeline { return rust.NewRustExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "b2d42f9483d983c8f6c66a65159cf38ca704c353d5e166f0e755a8ba02cb7580", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
	}

	for _, fixture := range fixtures {
		fixture := fixture
		t.Run(fixture.filePath, func(t *testing.T) {
			first, err := fixture.newPipe().Extract(fixture.filePath, fixture.source, nil)
			if err != nil {
				t.Fatal(err)
			}
			second, err := fixture.newPipe().Extract(fixture.filePath, fixture.source, nil)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil || second == nil {
				t.Fatal("extraction returned nil result")
			}
			if left, right := extractionSnapshot(first), extractionSnapshot(second); !reflect.DeepEqual(left, right) {
				t.Fatalf("repeated extraction changed snapshot:\nfirst=%v\nsecond=%v", left, right)
			}
			if got := snapshotDigest(extractionSnapshot(first)); got != fixture.expectedDigest {
				t.Fatalf("snapshot digest = %s, want %s", got, fixture.expectedDigest)
			}
		})
	}
}

type extractionSnapshotValue struct {
	Nodes []string
	Edges []string
}

// extractionSnapshot serializes and sorts semantic records while excluding parse-tree handles and timing.
func extractionSnapshot(result *basetypes.ExtractionResult) extractionSnapshotValue {
	snapshot := extractionSnapshotValue{
		Nodes: make([]string, 0, len(result.Nodes)),
		Edges: make([]string, 0, len(result.Edges)),
	}
	for _, node := range result.Nodes {
		snapshot.Nodes = append(snapshot.Nodes, marshalSnapshotRecord(node))
	}
	for _, edge := range result.Edges {
		snapshot.Edges = append(snapshot.Edges, marshalSnapshotRecord(edge))
	}
	sort.Strings(snapshot.Nodes)
	sort.Strings(snapshot.Edges)
	return snapshot
}

// marshalSnapshotRecord produces a deterministic JSON record for a semantic graph item.
func marshalSnapshotRecord(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return "<marshal-error>"
	}
	return string(data)
}

// snapshotDigest creates a stable digest over all normalized node and edge records.
func snapshotDigest(snapshot extractionSnapshotValue) string {
	hasher := sha256.New()
	for _, node := range snapshot.Nodes {
		_, _ = fmt.Fprintf(hasher, "node\n%s\n", node)
	}
	for _, edge := range snapshot.Edges {
		_, _ = fmt.Fprintf(hasher, "edge\n%s\n", edge)
	}
	return fmt.Sprintf("%x", hasher.Sum(nil))
}
