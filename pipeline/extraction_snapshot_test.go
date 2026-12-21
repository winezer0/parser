package pipeline_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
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
	"github.com/winezer0/parser/modelutils/lexical"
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
		// C persists independent ordinary/tag/label/member facts and exact declaration identities.
		{"main.c", []byte("int main() { int value = 1; return value; }\n"), "a78b0bb45a8c10de5fd15aae0a0afdd71f32cade987e51199953f826c44d0d69", func() *pipeline.ExtractPipeline { return c_lang.NewCExtractor() }},
		{"main.cpp", []byte("int main() { int value = 1; return value; }\n"), "3d8e999d43406bf2dfe9ee03d621e92f33b747da0269b668c79a6a9d4378adfd", func() *pipeline.ExtractPipeline { return cpp.NewCppExtractor() }},
		{"Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), "791d96a67905ce8914b2becf0023136ca99c430a9606576b68c60b6e29dfe0fd", func() *pipeline.ExtractPipeline { return csharp.NewCSharpExtractor() }},
		// Digests retain wire 5 as an independent semantic baseline.
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "02e5970141fb3eb0e34a56997d17fb5aace1fc35b18a8ef0b4cbba3e9dc14e3c", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"Main.java", []byte("class Main { int run() { int value = 1; return value; } }\n"), "8a0ce645c32545a007ef1b24eda8e3d31deff8d73b9e112d7f3d9ad68ea022d9", func() *pipeline.ExtractPipeline { return java.NewJavaExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "6f16053908f5156ab143e16785916e3be33322b42c5d2cc4c43b67b2fc3e036a", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		// Kotlin persists lexical facts and exact call occurrence identities.
		{"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), "91ed90f788bd40ea07efac0cf454c91a65a215bd643cc5e3f46c08adcaf4c53c", func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		// PHP persists independent namespaces and canonical declaration identities.
		{"main.php", []byte("<?php function main() { $value = 1; return $value; }\n"), "4fd26bdd79ceaae53ceb5b56acbb6fd2c0e5d4ecf5f8af77beffd92b99c65bc5", func() *pipeline.ExtractPipeline { return php.NewPHPExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "6d64b34b063e91a3ed4ee68bdbee7eff8f32a2bf740008dc09a322cafc641571", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		// Rust persists authoritative declarations, separates macro lookup, and records exact call occurrences.
		{"main.rs", []byte("fn main() { let value = 1; println!(\"{}\", value); }\n"), "17e8363310b7374f6f1e877f483edbf662e05745577f03e515511c6b04b210e4", func() *pipeline.ExtractPipeline { return rust.NewRustExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "141ca0b2c7ecb161ca1e8578abc76804c7ac441dbb23055a01aa9461d5f83203", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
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
			// Attribute new object identities while preserving the independent historical graph digest.
			removeHistoricalGraphExtensions(t, first)
			// Compare semantic baselines independently from the shared wire-version bump.
			for _, node := range first.Nodes {
				if wire, ok := node.Meta[basetypes.MetaLexicalSnapshot].(string); ok {
					current := fmt.Sprintf(`"version":%d`, basetypes.LexicalVersion)
					node.Meta[basetypes.MetaLexicalSnapshot] = strings.Replace(wire, current, `"version":5`, 1)
				}
			}
			if got := snapshotDigest(extractionSnapshot(first)); got != fixture.expectedDigest {
				t.Fatalf("snapshot digest = %s, want %s", got, fixture.expectedDigest)
			}
			if fixture.filePath == "main.go" {
				// Only the exact Go function-name token identity changes the existing graph snapshot.
				for _, node := range first.Nodes {
					if node.Kind == basetypes.KindFunction && node.Name == "main" {
						if node.Meta[basetypes.MetaLexicalDeclaration] != "2:6" {
							t.Fatalf("unexpected Go declaration identity: %v", node.Meta)
						}
						delete(node.Meta, basetypes.MetaLexicalDeclaration)
					}
				}
				if got := snapshotDigest(extractionSnapshot(first)); got != "b7f18216437689d0a0f54be838d71b90a4981072591ce12319de18ba6b043361" {
					t.Fatalf("Go graph changed beyond declaration identity: %s", got)
				}
			}
			if fixture.filePath == "main.cpp" {
				// The previous graph identity is unchanged after removing only the new language facts.
				for _, node := range first.Nodes {
					if node.Kind == basetypes.KindFunction && node.Name == "main" {
						if node.Meta[basetypes.MetaCPPCallableIdentity] != `["","int"]` || node.Meta[basetypes.MetaCPPDefinition] != true {
							t.Fatalf("unexpected C++ callable facts: %v", node.Meta)
						}
					}
					delete(node.Meta, basetypes.MetaCPPCallableIdentity)
					delete(node.Meta, basetypes.MetaCPPDefinition)
					delete(node.Meta, basetypes.MetaCPPOutOfLine)
				}
				if got := snapshotDigest(extractionSnapshot(first)); got != "e062e84816a106c8fb502ca0c5c3dee34d486114851ba451ee0e79da2872067f" {
					t.Fatalf("C++ legacy graph changed beyond redeclaration facts: %s", got)
				}
			}
		})
	}
}

// TestCSharpLexicalMetadataRoundTrip checks persistence and exact declaration adapters independently.
func TestCSharpLexicalMetadataRoundTrip(t *testing.T) {
	result, err := csharp.NewCSharpExtractor().Extract("Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	removeHistoricalGraphExtensions(t, result)
	if result.LexicalIndex == nil || result.LexicalSnapshot == nil || !result.LexicalSnapshot.Complete {
		t.Fatal("missing complete C# lexical facts")
	}
	at := basetypes.LexicalPosition{Line: 1, Column: 59}
	want := result.LexicalIndex.Lookup("value", at)
	if want.State != basetypes.LexicalBound || want.Binding.Declaration != (basetypes.LexicalPosition{Line: 1, Column: 41}) {
		t.Fatalf("unexpected source-local declaration: %+v", want)
	}
	foundFile := false
	declarations := map[string]string{"Program": "1:7", "Main": "1:28", "value": "1:41"}
	checked := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod {
			if node.Meta[basetypes.MetaReceiverBinding] != basetypes.CallReceiverNone {
				t.Fatalf("unexpected C# receiver declaration: %v", node.Meta)
			}
			delete(node.Meta, basetypes.MetaReceiverBinding)
		}
		if node.Kind == basetypes.KindMethod && node.Name == "Main" && (node.StartCol != 17 || node.EndCol != 67) {
			t.Fatalf("Main declaration span = %d:%d, want 17:67", node.StartCol, node.EndCol)
		}
		if node.Kind == basetypes.KindType && node.Name == "Program" && (node.StartCol != 1 || node.EndCol != 69) {
			t.Fatalf("Program declaration span = %d:%d, want 1:69", node.StartCol, node.EndCol)
		}
		if want, ok := declarations[node.Name]; ok && node.Kind != basetypes.KindFile {
			if node.Meta[basetypes.MetaLexicalDeclaration] != want {
				t.Fatalf("%s declaration = %v, want %s", node.Name, node.Meta[basetypes.MetaLexicalDeclaration], want)
			}
			checked[node.Name] = true
		}
		if node.Kind == basetypes.KindFile {
			foundFile = true
			decoded, err := lexical.Decode(node)
			if err != nil || decoded == nil {
				t.Fatalf("missing persisted C# lexical query: %v", err)
			}
			if got := decoded.Lookup("value", at); !reflect.DeepEqual(want, got) {
				t.Fatalf("persisted declaration changed: %+v", got)
			}
		}
		delete(node.Meta, basetypes.MetaLexicalSnapshot)
		delete(node.Meta, basetypes.MetaLexicalDeclaration)
	}
	if !foundFile {
		t.Fatal("missing C# file node")
	}
	if len(checked) != len(declarations) {
		t.Fatalf("checked %d exact declarations, want %d", len(checked), len(declarations))
	}
	if got := snapshotDigest(extractionSnapshot(result)); got != "c723dd1de72a9d6d912b8026b04b648b6c630053899be1c64c18b7f452179abb" {
		t.Fatalf("C# graph with exact declaration spans changed: %s", got)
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
