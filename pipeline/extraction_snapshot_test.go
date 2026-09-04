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
		{"main.c", []byte("int main() { int value = 1; return value; }\n"), "1ee16056be812f7a52569a1d3f8feafa3ca09c6284068146463281ee0036198d", func() *pipeline.ExtractPipeline { return c_lang.NewCExtractor() }},
		{"main.cpp", []byte("int main() { int value = 1; return value; }\n"), "8dc43c8416228a83fc21396b7f48a8a6c8ff53b9346e13376522f0044e59daea", func() *pipeline.ExtractPipeline { return cpp.NewCppExtractor() }},
		{"Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), "ea1a8f48a626605c5197ac31205caaa3e3ff64f1e979b9150c01c90c236453e9", func() *pipeline.ExtractPipeline { return csharp.NewCSharpExtractor() }},
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "701c30592294251a3f3af733f3942b8835a1c2bab56a3ee85ad7cc1dddafd1a9", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"Main.java", []byte("class Main { int run() { int value = 1; return value; } }\n"), "3939d558696d5c4d907dfdd824aeb8b4d0bcbabb5808a74d76c5c9c128707aec", func() *pipeline.ExtractPipeline { return java.NewJavaExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "5a489e4ce184a2a27ef707ac76cae793ad3120bc76d5d1b13b9b8c036649eb10", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		{"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), "9b52635d6a3a64a872a1075236e344a51d3e8d95d969b35747f351ecb3e29221", func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		{"main.php", []byte("<?php function main() { $value = 1; return $value; }\n"), "2a193e957764dd985372cf5c91ef56751a2ee98bd96b898b89734bda81eb967e", func() *pipeline.ExtractPipeline { return php.NewPHPExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "559911ed8b3d9fcfbd50755c3e8598ef96a63edc0fcf365b17cca87a84647abb", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		{"main.rs", []byte("fn main() { let value = 1; println!(\"{}\", value); }\n"), "179645687644a96c8b9ed12fdd4cbbcad817aaee7e15f4305a37910fd1ac98d7", func() *pipeline.ExtractPipeline { return rust.NewRustExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "96f52383ed0c2a03f6ddb34a45cdea18c95208252d62d42109c91ec4b087e048", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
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
