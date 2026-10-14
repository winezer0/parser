package python

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestFlaskMultiMethodRouteIdentity keeps every method at a single decorator.
func TestFlaskMultiMethodRouteIdentity(t *testing.T) {
	const source = `from flask import Flask
app = Flask(__name__)
@app.route('/items', methods=['GET', 'POST'])
def items():
    return 'ok'
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{
		"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly,
	} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("routes.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFlask {
					continue
				}
				contract, _ := node.Meta[basetypes.MetaContractID].(string)
				if node.StartLine != 3 || node.Meta[basetypes.MetaPath] != "/items" || !reflect.DeepEqual(node.Meta[basetypes.MetaRouteHandlers], []string{"items"}) {
					t.Errorf("route=%+v", node)
				}
				if seen[contract] != "" {
					t.Errorf("duplicate contract %s", contract)
				}
				seen[contract] = node.ID
			}
			if len(seen) != 2 || seen["http::GET::/items"] == "" || seen["http::POST::/items"] == "" || seen["http::GET::/items"] == seen["http::POST::/items"] {
				t.Fatalf("route identities=%v", seen)
			}
		})
	}
}

// TestFlaskBlueprintRoutesKeepRegistrationOwners preserves equal local paths on distinct routers.
func TestFlaskBlueprintRoutesKeepRegistrationOwners(t *testing.T) {
	const source = `from flask import Blueprint
first = Blueprint('first', __name__)
second = Blueprint('second', __name__)
@first.get('/items')
def first_items():
    return 'first'
@second.get('/items')
def second_items():
    return 'second'
`
	for mode, options := range map[string]pipeline.ExtractOptions{
		"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(),
	} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("blueprints.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"first": "first_items", "second": "second_items"}
			seen := map[string]int{}
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastAPI {
					t.Errorf("Flask receiver produced FastAPI route: %v", node.Meta)
				}
				if node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFlask || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
					continue
				}
				router, _ := node.Meta[basetypes.MetaRouterSymbol].(string)
				line := 4
				if router == "second" {
					line = 7
				}
				if want[router] == "" || node.StartLine != line || node.Meta[basetypes.MetaContractID] != "http::GET::/items" || !reflect.DeepEqual(node.Meta[basetypes.MetaRouteHandlers], []string{want[router]}) {
					t.Errorf("route=%+v", node)
				}
				seen[router]++
			}
			for router := range want {
				if seen[router] != 1 {
					t.Errorf("%s route count=%d, want 1", router, seen[router])
				}
			}
		})
	}
}
