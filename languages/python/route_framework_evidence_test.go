package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonRouteFrameworkEvidence separates overlapping decorator APIs using imported receiver types.
func TestPythonRouteFrameworkEvidence(t *testing.T) {
	const source = `from flask import Blueprint as Web
from fastapi import APIRouter as API
web = Web('web', __name__)
api = API()
@web.get('/web')
def web_items(): pass
@api.get('/api')
def api_items(): pass
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{
		"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly,
	} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("mixed.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"/web": basetypes.FrameworkFlask, "/api": basetypes.FrameworkFastAPI}
			seen := map[string]int{}
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
					continue
				}
				path, _ := node.Meta[basetypes.MetaPath].(string)
				if want[path] == "" || node.Meta[basetypes.MetaFramework] != want[path] {
					t.Errorf("wrong framework: %v", node.Meta)
				}
				seen[path]++
			}
			for path := range want {
				if seen[path] != 1 {
					t.Errorf("%s count=%d, want 1", path, seen[path])
				}
			}
		})
	}
}

// TestPythonReboundRouterConstructorDoesNotRejectCandidates avoids stale imported type exclusions.
func TestPythonReboundRouterConstructorDoesNotRejectCandidates(t *testing.T) {
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for name, source := range map[string]string{
		"function-definition": "from flask import Blueprint as API\ndef API(): return unknown_factory()\napp = API()\n@app.get('/unknown')\ndef items(): pass\n",
		"class-definition":    "from flask import Blueprint as API\nclass API: pass\napp = API()\n@app.get('/unknown')\ndef items(): pass\n",
		"assignment":          "from flask import Blueprint as API\nAPI = unknown_factory\napp = API()\n@app.get('/unknown')\ndef items(): pass\n",
		"parameter":           "from flask import Blueprint as API\ndef setup(API):\n    app = API()\n    @app.get('/unknown')\n    def items(): pass\n",
		"unrelated-import":    "from other import Blueprint\napp = Blueprint()\n@app.get('/unknown')\ndef items(): pass\n",
	} {
		for mode, options := range map[string]pipeline.ExtractOptions{
			"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly,
		} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				result, err := NewPythonExtractorWithOptions(options).Extract("unknown.py", []byte(source), nil)
				if err != nil {
					t.Fatal(err)
				}
				seen := map[string]bool{}
				for _, node := range result.Nodes {
					if node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
						framework, _ := node.Meta[basetypes.MetaFramework].(string)
						seen[framework] = true
					}
				}
				if !seen[basetypes.FrameworkFastAPI] || !seen[basetypes.FrameworkFlask] {
					t.Fatalf("unproved constructor excluded framework: %v", seen)
				}
			})
		}
	}
}
