package testparser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsmgr"
)

type jsonNode struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	Name      string         `json:"name"`
	StartLine int            `json:"startLine"`
	EndLine   int            `json:"endLine"`
	Meta      map[string]any `json:"meta,omitempty"`
}

type jsonEdge struct {
	From string         `json:"from"`
	To   string         `json:"to"`
	Kind string         `json:"kind"`
	Line int            `json:"line"`
	Meta map[string]any `json:"meta,omitempty"`
}

type jsonFileResult struct {
	File  string     `json:"file"`
	Lang  string     `json:"lang"`
	Nodes []jsonNode `json:"nodes"`
	Edges []jsonEdge `json:"edges"`
	Error string     `json:"error,omitempty"`
}

type jsonReport struct {
	Language string           `json:"language"`
	Files    []jsonFileResult `json:"files"`
	Pass     bool             `json:"pass"`
}

func walkTestdata(t *testing.T, relDir string) {
	reg := tsmgr.NewRegistry()
	reg.RegisterAll()

	// 根据目录名自动选择子目录：fulldemo 进入 testdata/fulldemo/，其余进入 testdata/basedemo/
	subDir := "basedemo"
	if strings.Contains(strings.ToLower(relDir), "fulldemo") {
		subDir = "fulldemo"
	}
	root := filepath.Join("..", "testdata", subDir, relDir)
	info, err := os.Stat(root)
	if err != nil {
		t.Fatalf("testdata dir %s: %v", relDir, err)
	}
	if !info.IsDir() {
		t.Fatalf("%s is not a directory", root)
	}

	report := jsonReport{Language: relDir}
	allResults := map[string]*basetypes.ExtractionResult{}

	filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if fi.IsDir() {
			return nil
		}
		src, rerr := os.ReadFile(path)
		if rerr != nil {
			t.Logf("  [SKIP] read error: %v", rerr)
			return nil
		}
		lang, ok := reg.DetectLanguageContent(path, src)
		if !ok {
			t.Logf("  [SKIP] %s: unknown language", relPath(root, path))
			return nil
		}
		extractor, ok := reg.GetByLanguage(lang)
		if !ok {
			t.Logf("  [SKIP] %s: no extractor", relPath(root, path))
			return nil
		}
		result, xerr := extractor.Extract(path, src)
		fr := jsonFileResult{
			File: relPath(root, path),
			Lang: lang,
		}
		if xerr != nil {
			fr.Error = xerr.Error()
		} else if result != nil {
			assertUnifiedEdgeEndpoints(t, result, relPath(root, path))
			for _, n := range result.Nodes {
				fr.Nodes = append(fr.Nodes, jsonNode{
					ID:        n.ID,
					Kind:      string(n.Kind),
					Name:      n.Name,
					StartLine: n.StartLine,
					EndLine:   n.EndLine,
					Meta:      n.Meta,
				})
			}
			for _, e := range result.Edges {
				fr.Edges = append(fr.Edges, jsonEdge{
					From: e.From,
					To:   e.To,
					Kind: string(e.Kind),
					Line: e.Line,
					Meta: e.Meta,
				})
			}
			if issue := checkParseResult(result); issue != "" {
				fr.Error = issue
			}
			// 精确语义断言：验证节点属性、边类型、元数据等
			runAssertions(t, relDir, relPath(root, path), result)
			allResults[relPath(root, path)] = result
		}
		report.Files = append(report.Files, fr)
		return nil
	})

	// 跨文件断言：验证 UNRS 引用可在组内解析
	runGroupAssertions(t, relDir, allResults)

	if len(report.Files) == 0 {
		t.Fatal("no files parsed")
	}

	report.Pass = true
	for _, f := range report.Files {
		if f.Error != "" {
			report.Pass = false
			break
		}
	}

	// 输出 JSON 到文件
	jsonDir := filepath.Join("..", "testdata-parser-results")
	os.MkdirAll(jsonDir, 0755)
	jsonPath := filepath.Join(jsonDir, relDir+".json")
	jdata, _ := json.MarshalIndent(report, "", "  ")
	os.WriteFile(jsonPath, jdata, 0644)

	// 打印摘要
	t.Logf("=== %s (%d files) JSON: %s ===", relDir, len(report.Files), jsonPath)
	var failed int
	for _, f := range report.Files {
		if f.Error != "" {
			failed++
			kinds := nodeKindSummary2(f.Nodes)
			t.Logf("  [FAIL] %-30s nodes=%-3d edges=%-3d [%s] err=%s", f.File, len(f.Nodes), len(f.Edges), kinds, f.Error)
		} else {
			kinds := nodeKindSummary2(f.Nodes)
			t.Logf("  [ OK ] %-30s nodes=%-3d edges=%-3d [%s]", f.File, len(f.Nodes), len(f.Edges), kinds)
		}
	}
	if failed > 0 {
		t.Fatalf("%d/%d files failed", failed, len(report.Files))
	}
}

func relPath(root, full string) string {
	r, _ := filepath.Rel(root, full)
	return r
}

func nodeKindSummary2(nodes []jsonNode) string {
	m := map[string]int{}
	for _, n := range nodes {
		m[n.Kind]++
	}
	var parts []string
	for k := range m {
		parts = append(parts, k)
	}
	return strings.Join(parts, " ")
}

func assertUnifiedEdgeEndpoints(t *testing.T, result *basetypes.ExtractionResult, file string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if !isUnifiedEndpoint(edge.From) {
			t.Fatalf("%s: edge %s has non-unified from endpoint %q", file, edge.Kind, edge.From)
		}
		if hasNestedUnresolvedEndpoint(edge.From) {
			t.Fatalf("%s: edge %s has nested unresolved from endpoint %q", file, edge.Kind, edge.From)
		}
		if !isUnifiedEndpoint(edge.To) {
			t.Fatalf("%s: edge %s has non-unified to endpoint %q", file, edge.Kind, edge.To)
		}
		if hasNestedUnresolvedEndpoint(edge.To) {
			t.Fatalf("%s: edge %s has nested unresolved to endpoint %q", file, edge.Kind, edge.To)
		}
	}
}

func isUnifiedEndpoint(id string) bool {
	return strings.HasPrefix(id, basetypes.ResolvedNodePrefix) ||
		strings.HasPrefix(id, basetypes.UnresolvedNodePrefix)
}

func hasNestedUnresolvedEndpoint(id string) bool {
	return strings.Count(id, basetypes.UnresolvedNodePrefix) > 1
}

func checkParseResult(result *basetypes.ExtractionResult) string {
	if result == nil {
		return "nil result"
	}
	if len(result.Nodes) == 0 {
		return "no nodes"
	}
	hasSymbol := false
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindFile {
			hasSymbol = true
			break
		}
	}
	if !hasSymbol && len(result.Edges) == 0 {
		return "only file node (no symbols extracted, no edges)"
	}
	return ""
}
