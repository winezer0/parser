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
		{"main.c", []byte("int main() { int value = 1; return value; }\n"), "b15aafa1de4ceb4e895a675fb8b8322df050d317b9b01c3a0cb4483c9bccb7c4", func() *pipeline.ExtractPipeline { return c_lang.NewCExtractor() }},
		{"main.cpp", []byte("int main() { int value = 1; return value; }\n"), "75da65eeafb5f7809430a16df8a2e4c9fa710168ac5a5d7a81f1f9fbe66439cc", func() *pipeline.ExtractPipeline { return cpp.NewCppExtractor() }},
		{"Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), "41898414866d098faec6f600a10bb2243d58ad052648ccbd3c2b48fdb89a2669", func() *pipeline.ExtractPipeline { return csharp.NewCSharpExtractor() }},
		// Digests retain wire 5 as an independent semantic baseline.
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "8be687394be2f31a15df9269b3835fe905dbef90c008548a4ca97261592e674a", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"Main.java", []byte("class Main { int run() { int value = 1; return value; } }\n"), "6ebd4dc3bd5d25558cf5ecfedb00b37cad518e0c6ec3d3bd5a052143aff925e0", func() *pipeline.ExtractPipeline { return java.NewJavaExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "efaf47bdc7ed1d7bb120975fbd8ea6ed8bfb025b598bc7c1e74278fd5fc754a1", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		// Kotlin persists lexical facts and exact call occurrence identities.
		{"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), "8c670dc8ab71d14c829ec7343dc240ea76c9050f3ca06d4b21cd767abb3600a0", func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		// PHP persists independent namespaces and canonical declaration identities.
		{"main.php", []byte("<?php function main() { $value = 1; return $value; }\n"), "e0adebde5e574215938e10ac89b4fb90545bb422d735ec20f029c127664e2283", func() *pipeline.ExtractPipeline { return php.NewPHPExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "413b7e84f3113293a6005c270246eadd668c563c0ac4383b2d2ef9b92cfdaf94", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		// Rust persists authoritative declarations, separates macro lookup, and records exact call occurrences.
		{"main.rs", []byte("fn main() { let value = 1; println!(\"{}\", value); }\n"), "17e8363310b7374f6f1e877f483edbf662e05745577f03e515511c6b04b210e4", func() *pipeline.ExtractPipeline { return rust.NewRustExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "796b9815c422451fd423671f4560d05fba68cd14b131e61b9e4438fe1e9d148e", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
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
			switch fixture.filePath {
			case "main.c", "Program.cs", "main.js", "Main.kt", "main.rs":
				projectLegacyLocalFlow(t, first)
			}
			// Compare semantic baselines independently from the shared wire-version bump.
			for _, node := range first.Nodes {
				if wire, ok := node.Meta[basetypes.MetaLexicalSnapshot].(string); ok {
					current := fmt.Sprintf(`"version":%d`, basetypes.LexicalVersion)
					node.Meta[basetypes.MetaLexicalSnapshot] = strings.Replace(wire, current, `"version":5`, 1)
				}
			}
			if got := snapshotDigest(historicalIdentitySnapshot(first)); got != fixture.expectedDigest {
				t.Fatalf("snapshot digest = %s, want %s", got, fixture.expectedDigest)
			}
			if fixture.filePath == "main.go" {
				// Go callable spans and canonical IDs include the actual definition columns.
				for _, node := range first.Nodes {
					if node.Kind == basetypes.KindFunction && node.Name == "main" {
						if node.Meta[basetypes.MetaLexicalDeclaration] != "2:6" {
							t.Fatalf("unexpected Go declaration identity: %v", node.Meta)
						}
						delete(node.Meta, basetypes.MetaLexicalDeclaration)
					}
				}
				if got := snapshotDigest(historicalIdentitySnapshot(first)); got != "63c526555ae89ad7b50b3824489b5f0e489ea6f4823da92dbdce147c507e3c15" {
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
				if got := snapshotDigest(historicalIdentitySnapshot(first)); got != "1931bbfab8ed21bcce8e98feeb47747ef5e45bebb7655e75395905deff677bd2" {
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
	projectLegacyLocalFlow(t, result)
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
	if got := snapshotDigest(historicalIdentitySnapshot(result)); got != "6261cbfe6c77c5d64a44ccc9ed8cadd812a360a4962ace8b85458eab724c84b2" {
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

// historicalIdentitySnapshot projects native declarations and virtual endpoints into
// the archived encoding for comparison with independent saved fixture digests.
func historicalIdentitySnapshot(result *basetypes.ExtractionResult) extractionSnapshotValue {
	ids := make(map[string]string, len(result.Nodes))
	for _, node := range result.Nodes {
		ids[node.ID] = node.IdentityTarget().InitToNodeID()
	}
	for _, edge := range result.Edges {
		for _, endpoint := range []*basetypes.ToNode{edge.UnresolvedSource, edge.UnresolvedTarget, edge.SyntheticTarget} {
			if endpoint != nil && ids[endpoint.ID] == "" {
				ids[endpoint.ID] = endpoint.InitToNodeID()
			}
		}
	}
	pairs := make([]string, 0, 2*len(ids))
	for id, historical := range ids {
		if id != "" && id != historical {
			pairs = append(pairs, id, historical)
		}
	}
	replacer := strings.NewReplacer(pairs...)
	snapshot := extractionSnapshotValue{
		Nodes: make([]string, 0, len(result.Nodes)),
		Edges: make([]string, 0, len(result.Edges)),
	}
	for _, node := range result.Nodes {
		snapshot.Nodes = append(snapshot.Nodes, replacer.Replace(marshalSnapshotRecord(node)))
	}
	for _, edge := range result.Edges {
		historical := *edge
		historical.UnresolvedSource, historical.SyntheticTarget = nil, nil
		snapshot.Edges = append(snapshot.Edges, replacer.Replace(marshalSnapshotRecord(&historical)))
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
