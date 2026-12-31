package pipeline_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/pipeline"
)

// TestCallableEventWireIdentity preserves nonempty callable identities through persisted facts.
func TestCallableEventWireIdentity(t *testing.T) {
	for _, tc := range []struct {
		file, source string
		column       int
		newPipe      func() *pipeline.ExtractPipeline
	}{
		{"main.js", "const fn = (x) => x;\n", 12, javascript.NewJavaScriptExtractor},
		{"main.ts", "const fn = (x) => x;\n", 12, typescript.NewTypeScriptExtractor},
		{"main.py", "fn = lambda x: x\n", 6, python.NewPythonExtractor},
	} {
		t.Run(tc.file, func(t *testing.T) {
			result, err := tc.newPipe().Extract(tc.file, []byte(tc.source), nil)
			require.NoError(t, err)
			require.NotNil(t, result.LexicalSnapshot)
			assertCallableEventPosition(t, result.LexicalSnapshot, tc.column)
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindFile {
					continue
				}
				wire, ok := node.Meta[basetypes.MetaLexicalSnapshot].(string)
				require.True(t, ok)
				var reopened basetypes.LexicalSnapshot
				require.NoError(t, json.Unmarshal([]byte(wire), &reopened))
				assertCallableEventPosition(t, &reopened, tc.column)
			}
		})
	}
}

// assertCallableEventPosition pins the exact lambda declaration in a binding write event.
func assertCallableEventPosition(t *testing.T, snapshot *basetypes.LexicalSnapshot, column int) {
	t.Helper()
	var positions []basetypes.LexicalPosition
	for _, binding := range snapshot.Bindings {
		if binding.Name != "fn" {
			continue
		}
		for _, event := range binding.Events {
			if event.CallableDeclaration.Identity() != "" {
				positions = append(positions, event.CallableDeclaration)
			}
		}
	}
	require.Equal(t, []basetypes.LexicalPosition{{Line: 1, Column: column}}, positions)
}

// TestJavaLexicalSnapshotContract independently attributes the new Java digest to authoritative metadata.
func TestJavaLexicalSnapshotContract(t *testing.T) {
	const source = "class Main { int run() { int value = 1; return value; } }\n"
	result, err := java.NewJavaExtractor().Extract("Main.java", []byte(source), nil)
	require.NoError(t, err)
	removeHistoricalGraphExtensions(t, result)
	require.True(t, result.LexicalSnapshot.Complete)
	require.Empty(t, result.LexicalSnapshot.Diagnostics)
	query, ok := result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	require.True(t, ok)
	at := basetypes.LexicalPosition{Line: 1, Column: 48}
	for _, tc := range []struct {
		name, namespace, kind string
		column                int
	}{
		{"Main", basetypes.LexicalNamespaceType, basetypes.LexicalType, 7},
		{"run", basetypes.LexicalNamespaceMethod, basetypes.LexicalFunction, 18},
		{"value", basetypes.LexicalNamespaceValue, basetypes.LexicalVariable, 30},
	} {
		got := query.LookupNamespace(tc.name, tc.namespace, at)
		require.Equal(t, basetypes.LexicalBound, got.State)
		require.Equal(t, tc.kind, got.Binding.Kind)
		require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: tc.column}, got.Binding.Declaration)
	}
	require.Equal(t, basetypes.LexicalAbsent, query.LookupNamespace("run", basetypes.LexicalNamespaceValue, at).State)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFile {
			decoded, err := lexical.Decode(node)
			require.NoError(t, err)
			require.Equal(t, query.LookupNamespace("value", basetypes.LexicalNamespaceValue, at), decoded.LookupNamespace("value", basetypes.LexicalNamespaceValue, at))
			delete(node.Meta, basetypes.MetaLexicalSnapshot)
		}
		if node.Kind == basetypes.KindMethod {
			require.Equal(t, "1:18", node.Meta[basetypes.MetaLexicalDeclaration])
			require.Equal(t, basetypes.CallReceiverNone, node.Meta[basetypes.MetaReceiverBinding])
			delete(node.Meta, basetypes.MetaReceiverBinding)
		}
		delete(node.Meta, basetypes.MetaLexicalDeclaration)
	}
	require.Equal(t, "0fb473619c4fc062f4ef68d2357b915646c654bc98814b1c4329455ab6735863", snapshotDigest(historicalIdentitySnapshot(result)))
}

// TestNamespaceWireVersionMigration pins the namespace migration snapshot with exact call identity metadata.
func TestNamespaceWireVersionMigration(t *testing.T) {
	for _, tc := range []snapshotFixture{
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "6f6bbf716ec70ae4a23d602b16ac93a1997bc421d90d3298e51c46cbbc44c86b", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "55675b4708f0ce74e400e8da1d9933d38818c59e7738ad4eb5297ed2436fddc6", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		{"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), "17c989391ee263d901185cbe08e4e989bf3801e748a9214ed7db6333489d2409", func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "5ea4cdb15399fbe59256dbcccf0d65d594e5157724bd884d61c1f81bf3fd1b18", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "082a142606c56fbf6aa6fc64d5a15a80afcfe53bb7e6d198d1e04ca1a6d02d74", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
	} {
		t.Run(tc.filePath, func(t *testing.T) {
			result, err := tc.newPipe().Extract(tc.filePath, tc.source, nil)
			require.NoError(t, err)
			removeHistoricalGraphExtensions(t, result)
			if tc.filePath == "main.js" || tc.filePath == "Main.kt" {
				projectLegacyLocalFlow(t, result)
			}
			require.NotNil(t, result.LexicalSnapshot)
			require.Equal(t, basetypes.LexicalVersion, result.LexicalSnapshot.Version)
			found := false
			for _, node := range result.Nodes {
				if node.Language == basetypes.LanguageGo && node.Kind == basetypes.KindFunction {
					// Keep the historical wire migration baseline independent of new callable metadata.
					require.Equal(t, "2:6", node.Meta[basetypes.MetaLexicalDeclaration])
					delete(node.Meta, basetypes.MetaLexicalDeclaration)
				}
				if node.Kind != basetypes.KindFile {
					continue
				}
				wire, ok := node.Meta[basetypes.MetaLexicalSnapshot].(string)
				require.True(t, ok)
				var facts basetypes.LexicalSnapshot
				require.NoError(t, json.Unmarshal([]byte(wire), &facts))
				require.Equal(t, basetypes.LexicalVersion, facts.Version)
				require.NotContains(t, wire, `"namespace":`)
				current := fmt.Sprintf(`"version":%d`, basetypes.LexicalVersion)
				node.Meta[basetypes.MetaLexicalSnapshot] = strings.Replace(wire, current, `"version":4`, 1)
				found = true
			}
			require.True(t, found)
			require.Equal(t, tc.expectedDigest, snapshotDigest(historicalIdentitySnapshot(result)))
		})
	}
}

// TestLexicalSnapshotContractMigration attributes fixture digest changes to lexical metadata only.
func TestLexicalSnapshotContractMigration(t *testing.T) {
	for _, tc := range []snapshotFixture{
		{"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), "9de961ea561a15b435a3b714ac5fe7269ca950bcfc366ef743beca5d203bede6", func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		{"main.js", []byte("function main() { const value = 1; return value; }\n"), "298df2de1a01e3d8678010b61a45759a847a7b8de7563a78f3b066d104f34420", func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		{"main.py", []byte("def main():\n    value = 1\n    return value\n"), "400a6bd8e150532ed63eef7f198c1fc718be7e037a4cb9a3a415da69c02c0235", func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		{"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), "87429dad52bde4d64741821c59ec21162290d736d1ebd30367e78ec67a42c70e", func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
	} {
		t.Run(tc.filePath, func(t *testing.T) {
			result, err := tc.newPipe().Extract(tc.filePath, tc.source, nil)
			require.NoError(t, err)
			removeHistoricalGraphExtensions(t, result)
			if tc.filePath == "main.js" {
				projectLegacyLocalFlow(t, result)
			}
			for _, node := range result.Nodes {
				if node.Language == basetypes.LanguageGo && node.Kind == basetypes.KindFunction {
					// Keep the historical wire migration baseline independent of new callable metadata.
					require.Equal(t, "2:6", node.Meta[basetypes.MetaLexicalDeclaration])
					delete(node.Meta, basetypes.MetaLexicalDeclaration)
				}
				if node.Kind != basetypes.KindFile {
					continue
				}
				value, ok := node.Meta[basetypes.MetaLexicalSnapshot].(string)
				require.True(t, ok)
				if node.Language == basetypes.LanguageGo {
					current := fmt.Sprintf(`"version":%d`, basetypes.LexicalVersion)
					require.Contains(t, value, current)
					node.Meta[basetypes.MetaLexicalSnapshot] = strings.Replace(value, current, `"version":1`, 1)
				} else {
					delete(node.Meta, basetypes.MetaLexicalSnapshot)
				}
			}
			require.Equal(t, tc.expectedDigest, snapshotDigest(historicalIdentitySnapshot(result)))
		})
	}
}

// TestKotlinLexicalSnapshotContract verifies the intentional callable and persisted binding changes.
func TestKotlinLexicalSnapshotContract(t *testing.T) {
	result, err := kotlin.NewKotlinExtractor().Extract("Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), nil)
	require.NoError(t, err)
	var facts *lexical.Index
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFile {
			facts, err = lexical.Decode(node)
			require.NoError(t, err)
		}
	}
	require.NotNil(t, facts)
	at := basetypes.LexicalPosition{Line: 1, Column: 29}
	value := facts.Lookup("value", at)
	require.Equal(t, basetypes.LexicalBound, value.State)
	require.Equal(t, basetypes.LexicalVariable, value.Binding.Kind)
	require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: 18}, value.Binding.Declaration)
	require.Equal(t, basetypes.LexicalAbsent, facts.Lookup("println", at).State)
	var targets []string
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls && edge.Kind != basetypes.EdgeArgOf {
			continue
		}
		target := result.EdgeTargetIdentity(edge)
		require.NotZero(t, edge.ResolutionEvidence&basetypes.EvidenceSystemCatalog)
		targets = append(targets, fmt.Sprintf("%s|%s|%s|%s|%t|%d:%d", edge.Kind, target.NodeKind, target.Name, target.SystemLayer, target.IsResolved, edge.Line, edge.SourceCol))
	}
	require.Equal(t, []string{"calls|function|println|builtin|true|1:29", "arg_of|function|println|builtin|true|1:29"}, targets)
}
