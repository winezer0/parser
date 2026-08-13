package testparser

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsmgr"
)

func newTestRegistry() *tsmgr.Registry {
	registry := tsmgr.NewRegistry()
	registry.RegisterAll()
	return registry
}

func assertProjectFiles(t *testing.T, registry *tsmgr.Registry, root string, project projectSpec) {
	t.Helper()
	want := make(map[string]fixtureFileSpec, len(project.files))
	for _, file := range project.files {
		want[normalizeFixturePath(file.path)] = file
	}
	got := make(map[string]bool)
	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = normalizeFixturePath(rel)
		spec, ok := want[rel]
		if !ok {
			if rel == "go.mod" && project.name == "gofulldemo" {
				return nil
			}
			t.Errorf("unexpected fixture file %s", rel)
			return nil
		}
		got[rel] = true
		assertFixtureFile(t, registry, path, spec)
		return nil
	})
	if err != nil {
		t.Fatalf("walk fixture project: %v", err)
	}
	for path := range want {
		if !got[path] {
			t.Errorf("missing fixture file %s", path)
		}
	}
}

func assertFixtureFile(t *testing.T, registry *tsmgr.Registry, path string, spec fixtureFileSpec) {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	language, ok := registry.DetectLanguageContent(path, source)
	if !ok {
		t.Errorf("%s: language was not detected", path)
		return
	}
	if language != spec.language {
		t.Errorf("%s: language = %q, want %q", path, language, spec.language)
		return
	}
	extractor, ok := registry.GetByLanguage(language)
	if !ok {
		t.Errorf("%s: extractor for %q was not registered", path, language)
		return
	}
	result, err := extractor.Extract(path, source, nil)
	if err != nil {
		t.Errorf("%s: extract failed: %v", path, err)
		return
	}
	if result == nil {
		t.Errorf("%s: extract returned nil result", path)
		return
	}
	assertResultShape(t, path, result)
	for _, nodes := range spec.nodes {
		for _, name := range nodes.names {
			assertNodePresent(t, path, result, nodes.kind, name)
		}
	}
	for _, edge := range spec.edges {
		assertEdgePresent(t, path, result, edge)
	}
}

func assertResultShape(t *testing.T, path string, result *basetypes.ExtractionResult) {
	t.Helper()
	if len(result.Nodes) == 0 {
		t.Errorf("%s: result has no nodes", path)
	}
	if len(result.Edges) == 0 {
		t.Errorf("%s: result has no edges", path)
	}
	seenNodes := map[string]bool{}
	for _, node := range result.Nodes {
		if node == nil {
			t.Errorf("%s: result contains nil node", path)
			continue
		}
		if seenNodes[node.ID] {
			t.Errorf("%s: duplicate node %q", path, node.ID)
		}
		seenNodes[node.ID] = true
	}
	seenEdges := map[string]bool{}
	for _, edge := range result.Edges {
		if edge == nil {
			t.Errorf("%s: result contains nil edge", path)
			continue
		}
		key := basetypes.StableEdgeSignature(edge)
		if seenEdges[key] {
			t.Errorf("%s: duplicate edge %q", path, key)
		}
		seenEdges[key] = true
	}
}

func assertNodePresent(t *testing.T, path string, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) {
	t.Helper()
	if findNode(result, kind, name) == nil {
		t.Errorf("%s: missing %s node %q", path, kind, name)
	}
}

func assertEdgePresent(t *testing.T, path string, result *basetypes.ExtractionResult, want edgeSpec) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != want.kind {
			continue
		}
		from := basetypes.ParseToNode(edge.From)
		if from.Name != want.from {
			continue
		}
		to := basetypes.ParseToNode(edge.To)
		if endpointMatches(to, want.toKind, want.to) {
			return
		}
	}
	t.Errorf("%s: missing %s edge %s -> %s %q", path, want.kind, want.from, want.toKind, want.to)
}

func endpointMatches(node basetypes.ToNode, kind basetypes.NodeKind, name string) bool {
	if node.NodeKind == kind && node.Name == name {
		return true
	}
	if node.NodeKind == basetypes.KindImport && (kind == basetypes.KindType || kind == basetypes.KindInterface) {
		return strings.HasSuffix(node.PkgName, "."+name) || strings.HasSuffix(node.PkgName, "/"+name)
	}
	return node.NodeKind == kind && (strings.HasSuffix(node.PkgName, "."+name) || strings.HasSuffix(node.PkgName, "/"+name))
}

func normalizeFixturePath(path string) string {
	return strings.ReplaceAll(filepath.ToSlash(path), "\\", "/")
}

func expectedFixturePaths(project projectSpec) string {
	paths := make([]string, 0, len(project.files))
	for _, file := range project.files {
		paths = append(paths, file.path)
	}
	sort.Strings(paths)
	return fmt.Sprint(paths)
}
