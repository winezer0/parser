// Package foresttest 对 testdata/forest/ 下各语言 demo 文件执行解析验证
// 验证 forest 通用提取器在小众语言上的节点/边产出
package foresttest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexaandru/go-sitter-forest/crystal"
	"github.com/alexaandru/go-sitter-forest/dotenv"
	"github.com/alexaandru/go-sitter-forest/elm"
	"github.com/alexaandru/go-sitter-forest/gotmpl"
	"github.com/alexaandru/go-sitter-forest/haskell"
	"github.com/alexaandru/go-sitter-forest/solidity"
	"github.com/alexaandru/go-sitter-forest/vue"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/forest"
)

// forestLang 描述一个 forest 测试语言
type forestLang struct {
	name       string
	extensions []string
	getLang    forest.GetLanguageFn
	getQuery   forest.GetQueryFn
}

// demoFile 返回该语言在 testdata/forest/<name>/ 下的 demo 文件名
func (fl forestLang) demoFile() string {
	ext := fl.extensions[0]
	return "demo" + ext
}

// testLanguages 所有参与测试的 forest 语言
var testLanguages = []forestLang{
	{"elm", []string{".elm"}, elm.GetLanguage, elm.GetQuery},
	{"gotmpl", []string{".gotmpl"}, gotmpl.GetLanguage, gotmpl.GetQuery},
	{"vue", []string{".vue"}, vue.GetLanguage, vue.GetQuery},
	{"haskell", []string{".hs"}, haskell.GetLanguage, haskell.GetQuery},
	{"crystal", []string{".cr"}, crystal.GetLanguage, crystal.GetQuery},
	{"solidity", []string{".sol"}, solidity.GetLanguage, solidity.GetQuery},
	{"dotenv", []string{".env"}, dotenv.GetLanguage, dotenv.GetQuery},
}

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

// TestForestAllLanguages 遍历所有 forest 测试语言，解析 demo 文件并生成 JSON 报告
func TestForestAllLanguages(t *testing.T) {
	for _, fl := range testLanguages {
		t.Run(fl.name, func(t *testing.T) {
			testForestLanguage(t, fl)
		})
	}
}

func testForestLanguage(t *testing.T, fl forestLang) {
	root := filepath.Join("..", "testdata", "forest", fl.name)
	info, err := os.Stat(root)
	if err != nil {
		t.Fatalf("forest testdata dir %s: %v", fl.name, err)
	}
	if !info.IsDir() {
		t.Fatalf("%s is not a directory", root)
	}

	// 构造 forest 提取器（独立于 Registry，兼容 slim/full 模式）
	ext := forest.New(fl.name, fl.extensions, fl.getLang, fl.getQuery)
	report := jsonReport{Language: fl.name}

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
		fr := jsonFileResult{File: fi.Name(), Lang: fl.name}
		result, xerr := ext.Extract(path, src)
		if xerr != nil {
			fr.Error = xerr.Error()
		} else if result != nil {
			for _, n := range result.Nodes {
				fr.Nodes = append(fr.Nodes, jsonNode{
					ID: string(n.ID), Kind: string(n.Kind), Name: n.Name,
					StartLine: n.StartLine, EndLine: n.EndLine, Meta: n.Meta,
				})
			}
			for _, e := range result.Edges {
				fr.Edges = append(fr.Edges, jsonEdge{
					From: string(e.From), To: string(e.To), Kind: string(e.Kind),
					Line: e.Line, Meta: e.Meta,
				})
			}
			if issue := checkResult(result); issue != "" {
				fr.Error = issue
			}
		}
		report.Files = append(report.Files, fr)
		return nil
	})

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

	// 输出 JSON 结果到 testdata-forest-results/
	jsonDir := filepath.Join("..", "testdata-forest-results")
	os.MkdirAll(jsonDir, 0755)
	jsonPath := filepath.Join(jsonDir, fl.name+".json")
	jdata, _ := json.MarshalIndent(report, "", "  ")
	os.WriteFile(jsonPath, jdata, 0644)

	// 打印摘要
	t.Logf("=== %s (%d files) ===", fl.name, len(report.Files))
	var failed int
	for _, f := range report.Files {
		if f.Error != "" {
			failed++
			t.Logf("  [FAIL] %-30s nodes=%-3d edges=%-3d err=%s", f.File, len(f.Nodes), len(f.Edges), f.Error)
		} else {
			kinds := nodeKindSummary(f.Nodes)
			t.Logf("  [ OK ] %-30s nodes=%-3d edges=%-3d [%s]", f.File, len(f.Nodes), len(f.Edges), kinds)
		}
	}
	if failed > 0 {
		t.Fatalf("%d/%d files failed", failed, len(report.Files))
	}
}

func nodeKindSummary(nodes []jsonNode) string {
	m := map[string]int{}
	for _, n := range nodes {
		m[n.Kind]++
	}
	var parts []string
	for k := range m {
		parts = append(parts, fmt.Sprintf("%s:%d", k, m[k]))
	}
	return strings.Join(parts, " ")
}

func checkResult(result *basetypes.ExtractionResult) string {
	if result == nil {
		return "nil result"
	}
	if len(result.Nodes) == 0 {
		return "no nodes"
	}
	return ""
}
