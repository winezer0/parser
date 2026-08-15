package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsmgr"
)

// TestParserRegressionMatrix is the compact release gate for parser-owned
// semantics. Detailed language tests remain in their own packages; this
// matrix protects the shared output contract across representative languages.
func TestParserRegressionMatrix(t *testing.T) {
	cases := []struct {
		name      string
		path      string
		src       string
		wantLang  string
		wantEdges []regressionEdge
	}{
		{
			name: "go-call", path: `src\sample.go`, wantLang: basetypes.LanguageGo,
			src:       "package p\nfunc source() {}\nfunc run() { source() }\n",
			wantEdges: []regressionEdge{{kind: basetypes.EdgeCalls, to: "source"}},
		},
		{
			name: "python-returns-to", path: `src\sample.py`, wantLang: basetypes.LanguagePython,
			src:       "def source(x):\n    return x\ndef run():\n    result = source(1)\n    return result\n",
			wantEdges: []regressionEdge{{kind: basetypes.EdgeReturnsTo, to: "result"}},
		},
		{
			name: "typescript-union-alias", path: `src\sample.ts`, wantLang: basetypes.LanguageTypeScript,
			src: "type Identifier = string | number;\n",
			wantEdges: []regressionEdge{
				{kind: basetypes.EdgeAliases, from: "Identifier", to: "string"},
				{kind: basetypes.EdgeAliases, from: "Identifier", to: "number"},
			},
		},
		{
			name: "c-typedef", path: `src\sample.c`, wantLang: basetypes.LanguageC,
			src:       "typedef unsigned long Identifier;\n",
			wantEdges: []regressionEdge{{kind: basetypes.EdgeAliases, from: "Identifier", to: "unsigned long"}},
		},
		{
			name: "javascript-route", path: `src\routes.js`, wantLang: basetypes.LanguageJavaScript,
			src:       "function getUser(req, res) { return res; }\nconst app = express();\napp.get('/users/:id', getUser);\n",
			wantEdges: []regressionEdge{{kind: basetypes.EdgeRouteDispatches, to: "getUser"}},
		},
		{
			name: "mybatis-include", path: `mapper\UserMapper.xml`, wantLang: "mybatis",
			src:       `<mapper namespace="com.acme.UserMapper"><sql id="columns">id</sql><select id="find">SELECT <include refid="columns"/></select></mapper>`,
			wantEdges: []regressionEdge{{kind: basetypes.EdgeReferences, to: "columns"}},
		},
	}

	registry := tsmgr.NewRegistry()
	registry.RegisterAll()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok || language != tc.wantLang {
				t.Fatalf("detected language = (%q, %v), want %q", language, ok, tc.wantLang)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("missing extractor for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			if result == nil || len(result.Nodes) == 0 {
				t.Fatalf("empty extraction result: %#v", result)
			}
			assertPhysicalPathSeparators(t, result, basetypes.NormalizePhysicalPath(tc.path))
			assertEdgeSemanticContracts(t, result, basetypes.NormalizePhysicalPath(tc.path))
			for _, want := range tc.wantEdges {
				if !hasRegressionEdge(result.Edges, want) {
					t.Fatalf("missing %s edge %q -> %q; edges=%#v", want.kind, want.from, want.to, result.Edges)
				}
			}
		})
	}
}

type regressionEdge struct {
	kind basetypes.EdgeKind
	from string
	to   string
}

func hasRegressionEdge(edges []*basetypes.Edge, want regressionEdge) bool {
	for _, edge := range edges {
		if edge == nil || edge.Kind != want.kind {
			continue
		}
		from := basetypes.ParseToNode(edge.From)
		to := basetypes.ParseToNode(edge.To)
		if (want.from == "" || from.Name == want.from) && (want.to == "" || to.Name == want.to) {
			return true
		}
	}
	return false
}
