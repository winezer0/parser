package pipeline_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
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
		{"main.c", []byte("int main() { int value = 1; return value; }\n"), "ec49fe0b71e8fbf2fe31de44c624eb41b7667ebcfb3bedf6f62ff713675a889e", func() *pipeline.ExtractPipeline { return c_lang.NewCExtractor() }},
		{"main.cpp", []byte("int main() { int value = 1; return value; }\n"), "306979bd3b958838ab08713a5bcd9c1de4365573cd47d35b3b4d392c386e72b2", func() *pipeline.ExtractPipeline { return cpp.NewCppExtractor() }},
		{"Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), "62ea31535e65d637daed6d22f40a75627a2a5cc8e172d2e142977a0638a5b83b", func() *pipeline.ExtractPipeline { return csharp.NewCSharpExtractor() }},
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "6277fcf27d6c21915ce0f59c4ce31347d3188d6b860377e0481182385ab4dff8", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"Main.java", []byte("class Main { int run() { int value = 1; return value; } }\n"), "c4479ed5554c495e25ee8b838251a237ad176225779f5475a748d460eeaea04a", func() *pipeline.ExtractPipeline { return java.NewJavaExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "96021aba70e032b1221ca3a6b6bd61cb85518648b013d55d04db5d0292e48161", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		{"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), "95f7a0c57112191d7fa16760829587d2e684a8291c17fdf12353b191dc901b46", func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		{"main.php", []byte("<?php function main() { $value = 1; return $value; }\n"), "e35dca5ca57b7d93679b9539f07a57ecdf8a5e8c3869e6882cb2868646c49edf", func() *pipeline.ExtractPipeline { return php.NewPHPExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "7f89111ce30d8b6b38ddec91eee08ea948efa0130a3498f73bddc5965880dde5", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		{"main.rs", []byte("fn main() { let value = 1; println!(\"{}\", value); }\n"), "dac70db45dabc3f7d885960f174731806b54b246546a44bfac274be64fb8afac", func() *pipeline.ExtractPipeline { return rust.NewRustExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "14138f841b93aad3f712a1928272193e0d89be42dc1f84aaaa88014215c55858", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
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

// TestKtorProvidesIsIdempotentAcrossFullPipeline verifies that parser, in-file
// resolver, metadata normalization, and route synthesis can be repeated without
// adding duplicate authoritative Provides edges.
func TestKtorProvidesIsIdempotentAcrossFullPipeline(t *testing.T) {
	src := []byte(`import io.ktor.server.routing.*

fun Application.module() {
    get("/api/users", ::listUsers)
}

fun listUsers() {}
`)
	extractor := kotlin.NewKotlinExtractor()
	first, err := extractor.Extract("Application.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := countEdges(first, basetypes.EdgeProvides); got != 1 {
		t.Fatalf("initial full pipeline produced %d Provides edges, want 1", got)
	}

	baseline := extractionSnapshot(first)
	for i := 0; i < 2; i++ {
		graphrelations.NormalizeFrameworkMetadata(first)
		graphrelations.EnsureRouteProvides(first)
		first.DeduplicateEdges()
	}
	if got := countEdges(first, basetypes.EdgeProvides); got != 1 {
		t.Fatalf("repeated synthesis produced %d Provides edges, want 1", got)
	}
	if got := extractionSnapshot(first); !reflect.DeepEqual(got, baseline) {
		t.Fatalf("repeated synthesis changed the extraction snapshot:\nbefore=%v\nafter=%v", baseline, got)
	}

	second, err := extractor.Extract("Application.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := countEdges(second, basetypes.EdgeProvides); got != 1 {
		t.Fatalf("repeated full pipeline produced %d Provides edges, want 1", got)
	}
	if got := extractionSnapshot(second); !reflect.DeepEqual(got, baseline) {
		t.Fatalf("repeated full pipeline changed the extraction snapshot:\nfirst=%v\nsecond=%v", baseline, got)
	}
}

func countEdges(result *basetypes.ExtractionResult, kind basetypes.EdgeKind) int {
	count := 0
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == kind {
			count++
		}
	}
	return count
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
