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
	"github.com/winezer0/parser/modelutils/edgededup"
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
		{"main.c", []byte("int main() { int value = 1; return value; }\n"), "3b8a021d74f8d6c1687251027f1cf2311b22688e1a64545887c90d2e72b23604", func() *pipeline.ExtractPipeline { return c_lang.NewCExtractor() }},
		{"main.cpp", []byte("int main() { int value = 1; return value; }\n"), "cbf02f3e2bc15379b687d5bf9045e3d2f32bdda6405c430c0a085c0beb9cbd58", func() *pipeline.ExtractPipeline { return cpp.NewCppExtractor() }},
		{"Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), "88fc405e8408b58045d576d1310ca434d0a7b446d1412353481834cafa9bce4e", func() *pipeline.ExtractPipeline { return csharp.NewCSharpExtractor() }},
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "8e82cd78a2361b3db3275d2395f11f9bb8441f70924733116560b3da910602f9", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"Main.java", []byte("class Main { int run() { int value = 1; return value; } }\n"), "a04aef4dfcb33867bc99f3040ebcda2f1c9543622c7379d66ae81fef34924d21", func() *pipeline.ExtractPipeline { return java.NewJavaExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "c98a5d56ca9101247dff48923074f42af7039c21b7b282f60e504d7603b93899", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		{"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), "81e76ecb867f1024005975074a75a30266c70a0f2d37a0c7d7f844eac8e6bdf6", func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		{"main.php", []byte("<?php function main() { $value = 1; return $value; }\n"), "6f6fecb1591b3e9b050c1d1ac96278fca2d8b2cbb734071ae5531d8121ff87b9", func() *pipeline.ExtractPipeline { return php.NewPHPExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "c36fd43574c70fe26828c491ff5ab7901a2c018b87929abb4c5ea4ca98fc4e5d", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		{"main.rs", []byte("fn main() { let value = 1; println!(\"{}\", value); }\n"), "3fedc922b00c84d35216875ca2be097d9780e98fc0ebe9be268da30caf184004", func() *pipeline.ExtractPipeline { return rust.NewRustExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "8951714ff808bbbe055500de114aa11ecad1610ea7e1073422b3eff820d41df0", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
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
		edgededup.Deduplicate(first)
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
