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
		{"main.c", []byte("int main() { int value = 1; return value; }\n"), "dfc04626b9b25fac593749265437f17f1419ae612f5dfb1064c935ab28c20993", func() *pipeline.ExtractPipeline { return c_lang.NewCExtractor() }},
		{"main.cpp", []byte("int main() { int value = 1; return value; }\n"), "194e7e47e391b258d3e0b7629ee35eb483563aaac7077efa0570bba0cdfc9cfb", func() *pipeline.ExtractPipeline { return cpp.NewCppExtractor() }},
		{"Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), "45e6b7b2a3b2f3bd6ccacf9f0f968aad61a1cab1abefe5479a12417094c0cfa5", func() *pipeline.ExtractPipeline { return csharp.NewCSharpExtractor() }},
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "61cfd11fd2f5e3cba832d1722e44c0ea6645e9b93401dcbb2bb8ef671a65279d", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"Main.java", []byte("class Main { int run() { int value = 1; return value; } }\n"), "c18a15b955365cb7261222564f720fc69aed53cd71c0cab041c6377ea6001a4f", func() *pipeline.ExtractPipeline { return java.NewJavaExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "ca26c1ec98835d6dd5945c5d7026b626bfbba9fda2f74d93748b2e1ed7c7b83f", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		{"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), "16dd8f2d10a52b8b4684545e1886d4c94ab17e1426bbeb149e7470a50b9b99f8", func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		{"main.php", []byte("<?php function main() { $value = 1; return $value; }\n"), "90b0e9389f075eda70e99cfab9e6da04fda3103679e92be255da4dd6355933f3", func() *pipeline.ExtractPipeline { return php.NewPHPExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "b357fda227ac562eb8dee92ed5befaf154552dee0b67ea37471db498c67c6a74", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		{"main.rs", []byte("fn main() { let value = 1; println!(\"{}\", value); }\n"), "8a4fe24972a2c32ae0b67cc0bd913387781e7007bf777d1a3ab409f2db3585da", func() *pipeline.ExtractPipeline { return rust.NewRustExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "abce9ca511483ed22354fae6c17252de811dbd00db6fb207eb0e1a6d741c0324", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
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
