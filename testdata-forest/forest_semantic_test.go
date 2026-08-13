package foresttest

import (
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

type forestSemanticSpec struct {
	name       string
	extensions []string
	getLang    forest.GetLanguageFn
	getQuery   forest.GetQueryFn
	nodes      []forestNodeSpec
	edges      []forestEdgeSpec
}

type forestNodeSpec struct {
	kind basetypes.NodeKind
	name string
}

type forestEdgeSpec struct {
	kind   basetypes.EdgeKind
	from   string
	toKind basetypes.NodeKind
	to     string
}

// TestForestSemanticResults checks the expected symbols and relations in every forest fixture.
func TestForestSemanticResults(t *testing.T) {
	for _, spec := range forestSemanticSpecs() {
		spec := spec
		t.Run(spec.name, func(t *testing.T) {
			path := filepath.Join("..", "testdata", "forest", spec.name, "demo"+spec.extensions[0])
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			result, err := forest.New(spec.name, spec.extensions, spec.getLang, spec.getQuery).Extract(path, source, nil)
			if err != nil {
				t.Fatalf("extract fixture: %v", err)
			}
			for _, node := range spec.nodes {
				if findForestNode(result, node.kind, node.name) == nil {
					t.Errorf("missing %s node %q", node.kind, node.name)
				}
			}
			for _, edge := range spec.edges {
				assertForestEdge(t, result, edge)
			}
			if spec.name == "vue" {
				assertVueSemanticFields(t, result)
			}
		})
	}
}

func assertVueSemanticFields(t *testing.T, result *basetypes.ExtractionResult) {
	t.Helper()
	component := findForestNode(result, basetypes.KindType, "App")
	if component == nil {
		t.Fatal("missing Vue component node")
	}
	for _, name := range []string{"data", "handleClick"} {
		node := findForestNode(result, basetypes.KindMethod, name)
		if node == nil {
			t.Fatalf("missing Vue method node %q", name)
		}
		if node.TypeName != "App" || node.Meta[basetypes.MetaReceiver] != "App" {
			t.Fatalf("Vue method %q owner mismatch: type=%q meta=%#v", name, node.TypeName, node.Meta)
		}
		if node.StartLine <= component.StartLine || node.EndLine < node.StartLine {
			t.Fatalf("Vue method %q has invalid source range: %#v", name, node)
		}
	}
}

func forestSemanticSpecs() []forestSemanticSpec {
	return []forestSemanticSpec{
		{name: "crystal", extensions: []string{".cr"}, getLang: crystal.GetLanguage, getQuery: crystal.GetQuery, nodes: []forestNodeSpec{{basetypes.KindType, "Demo"}, {basetypes.KindType, "Greeter"}, {basetypes.KindMethod, "initialize"}, {basetypes.KindMethod, "greet"}, {basetypes.KindMethod, "run"}}, edges: []forestEdgeSpec{{basetypes.EdgeMemberOf, "greet", basetypes.KindType, "Greeter"}}},
		{name: "dotenv", extensions: []string{".env"}, getLang: dotenv.GetLanguage, getQuery: dotenv.GetQuery, nodes: []forestNodeSpec{{basetypes.KindVariable, "DB_HOST"}, {basetypes.KindVariable, "DB_PORT"}, {basetypes.KindVariable, "DB_NAME"}, {basetypes.KindVariable, "APP_ENV"}, {basetypes.KindVariable, "APP_DEBUG"}}},
		{name: "elm", extensions: []string{".elm"}, getLang: elm.GetLanguage, getQuery: elm.GetQuery, nodes: []forestNodeSpec{{basetypes.KindPackage, "Demo"}, {basetypes.KindType, "Color"}, {basetypes.KindType, "Red"}, {basetypes.KindFunction, "add"}, {basetypes.KindFunction, "greet"}, {basetypes.KindFunction, "apply"}}},
		{name: "gotmpl", extensions: []string{".gotmpl"}, getLang: gotmpl.GetLanguage, getQuery: gotmpl.GetQuery, nodes: []forestNodeSpec{{basetypes.KindFunction, "header"}, {basetypes.KindFunction, "footer"}}, edges: []forestEdgeSpec{{basetypes.EdgeReferences, "demo.gotmpl", basetypes.KindFunction, "Title"}}},
		{name: "haskell", extensions: []string{".hs"}, getLang: haskell.GetLanguage, getQuery: haskell.GetQuery, nodes: []forestNodeSpec{{basetypes.KindType, "Color"}, {basetypes.KindType, "Name"}, {basetypes.KindFunction, "add"}, {basetypes.KindFunction, "greet"}, {basetypes.KindFunction, "apply"}, {basetypes.KindImport, "Data.List"}}, edges: []forestEdgeSpec{{basetypes.EdgeImports, "demo.hs", basetypes.KindImport, "Data.List"}}},
		{name: "solidity", extensions: []string{".sol"}, getLang: solidity.GetLanguage, getQuery: solidity.GetQuery, nodes: []forestNodeSpec{{basetypes.KindType, "Counter"}, {basetypes.KindType, "CountChanged"}, {basetypes.KindMethod, "increment"}, {basetypes.KindMethod, "getCount"}, {basetypes.KindImport, "\"./other.sol\""}}, edges: []forestEdgeSpec{{basetypes.EdgeMemberOf, "increment", basetypes.KindType, "Counter"}, {basetypes.EdgeImports, "demo.sol", basetypes.KindImport, "\"./other.sol\""}}},
		{name: "vue", extensions: []string{".vue"}, getLang: vue.GetLanguage, getQuery: vue.GetQuery, nodes: []forestNodeSpec{{basetypes.KindType, "App"}, {basetypes.KindMethod, "data"}, {basetypes.KindMethod, "handleClick"}}, edges: []forestEdgeSpec{{basetypes.EdgeMemberOf, "data", basetypes.KindType, "App"}, {basetypes.EdgeMemberOf, "handleClick", basetypes.KindType, "App"}}},
	}
}

func findForestNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range result.Nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}

func assertForestEdge(t *testing.T, result *basetypes.ExtractionResult, want forestEdgeSpec) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != want.kind {
			continue
		}
		from := basetypes.ParseToNode(edge.From)
		if from.Name != want.from && !strings.HasSuffix(from.FilePath, want.from) {
			continue
		}
		to := basetypes.ParseToNode(edge.To)
		if to.NodeKind == want.toKind && to.Name == want.to {
			return
		}
	}
	t.Errorf("missing %s edge %s -> %s %q", want.kind, want.from, want.toKind, want.to)
}
