package tsmgr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/pipeline"
)

type dynamicEvidenceCase struct {
	Language    string                `json:"language"`
	File        string                `json:"file"`
	Ordinary    []string              `json:"ordinary"`
	OpaqueLines []int                 `json:"opaque_lines"`
	Dynamic     []dynamicEvidenceSite `json:"dynamic"`
}

type dynamicEvidenceSite struct {
	Line      int                            `json:"line"`
	Mechanism basetypes.DynamicCallMechanism `json:"mechanism"`
	Key       string                         `json:"key"`
	KeyKind   basetypes.DynamicKeyKind       `json:"key_kind"`
}

// TestAllExtractorDynamicEvidenceMatrix checks language-specific admission through the real registry.
// This deterministic evidence gate intentionally remains enabled in short mode.
func TestAllExtractorDynamicEvidenceMatrix(t *testing.T) {
	registry := NewRegistry()
	require.NoError(t, registry.RegisterAllWithOptions(pipeline.FullValueFlowOptions()))
	t.Cleanup(func() { require.NoError(t, registry.Close()) })
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	root := filepath.Join(filepath.Dir(file), "..", "..", "vulndemo", "others", "dynamic-call-evidence")
	wire, err := os.ReadFile(filepath.Join(root, "matrix.json"))
	require.NoError(t, err)
	var cases []dynamicEvidenceCase
	require.NoError(t, json.Unmarshal(wire, &cases))
	var languages []string
	for _, fixture := range cases {
		languages = append(languages, fixture.Language)
		t.Run(fixture.Language, func(t *testing.T) {
			extractor, found := registry.GetByLanguage(fixture.Language)
			require.True(t, found)
			source, err := os.ReadFile(filepath.Join(root, "reflection", filepath.FromSlash(fixture.File)))
			require.NoError(t, err)
			result, err := extractor.Extract(filepath.Base(fixture.File), source, nil)
			require.NoError(t, err)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Release)
			}
			if fixture.Language != basetypes.LanguageMyBatis {
				require.NotNil(t, result.LexicalSnapshot)
				require.True(t, result.LexicalSnapshot.Complete, "%v", result.LexicalSnapshot.Diagnostics)
			}
			checkExtractorEvidence(t, fixture, result)
		})
	}
	sort.Strings(languages)
	require.Equal(t, registry.SupportedLanguages(), languages, "every registered extractor needs a semantic case")
}

// checkExtractorEvidence distinguishes actual dynamic sites, ordinary calls and opaque returned callables.
func checkExtractorEvidence(t *testing.T, fixture dynamicEvidenceCase, result *basetypes.ExtractionResult) {
	t.Helper()
	actual := []dynamicEvidenceSite{}
	ordinary := map[string]bool{}
	opaque := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		if fixture.Language != basetypes.LanguageMyBatis {
			require.Positive(t, edge.Line)
			require.Positive(t, edge.SourceCol)
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Mechanism != "" {
			actual = append(actual, dynamicEvidenceSite{edge.Line, fact.Mechanism, fact.Key, fact.KeyKind})
			continue
		}
		ordinary[basetypes.ToNodeFromID(edge.To).SymbolName()] = true
		if basetypes.IsUnresolvedTarget(edge.To) && basetypes.ToNodeFromID(edge.To).Name == "*" {
			opaque[edge.Line] = true
		}
		if fixture.Language == basetypes.LanguageJavaScript || fixture.Language == basetypes.LanguageTypeScript {
			t.Fatalf("unexpected non-dynamic call: %+v", edge)
		}
	}
	require.ElementsMatch(t, fixture.Dynamic, actual)
	for _, name := range fixture.Ordinary {
		require.True(t, ordinary[name], "missing ordinary %s call", name)
	}
	for _, line := range fixture.OpaqueLines {
		require.True(t, opaque[line], "missing opaque boundary at line %d", line)
	}
	if fixture.Language == basetypes.LanguageJavaScript || fixture.Language == basetypes.LanguageTypeScript {
		checkDynamicImportScope(t, result.Edges)
	}
	if fixture.Language == basetypes.LanguageMyBatis {
		var namespaces []string
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReferences {
				target := basetypes.ToNodeFromID(edge.To)
				if target.NodeKind != basetypes.KindFunction {
					continue
				}
				require.Equal(t, "columns", target.Name)
				if basetypes.IsResolvedTarget(edge.To) {
					node := result.NodeByID(edge.To)
					require.NotNil(t, node)
					require.Equal(t, 4, edge.Line)
					namespaces = append(namespaces, node.PkgName)
				} else {
					require.Equal(t, 7, edge.Line)
					namespaces = append(namespaces, target.PkgName)
				}
			}
		}
		require.ElementsMatch(t, []string{"evidence.Mapper", "other.Mapper"}, namespaces)
	}
}

// checkDynamicImportScope prevents shadowed parameters from inheriting a module import.
func checkDynamicImportScope(t *testing.T, edges []*basetypes.Edge) {
	t.Helper()
	for _, edge := range edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		if edge.Line == 12 {
			require.Empty(t, basetypes.ToNodeFromID(edge.To).PkgName)
			require.Empty(t, edge.Meta[basetypes.MetaImportPath])
		}
		if edge.Line == 16 {
			require.Equal(t, "./external", edge.Meta[basetypes.MetaImportPath])
		}
	}
}
