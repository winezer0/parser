package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonHTTPCallsKeepSemanticArgumentCategory checks request and response flows.
func TestPythonHTTPCallsKeepSemanticArgumentCategory(t *testing.T) {
	cases := []struct{ name, call, category string }{
		{"query", `request.args.get("name")`, pySemanticQueryGet},
		{"form", `request.form.get("name")`, pySemanticFormValue},
		{"header", `request.headers.get("x")`, pySemanticHeaderValue},
		{"response", `response.set_cookie("x")`, pySemanticResponseEncode},
		{"json", `json.dumps("x")`, pySemanticResponseEncode},
		{"client", `requests.post("x")`, pySemanticHTTPClient},
		{"abort", `abort(404)`, pySemanticStatusWrite},
		{"jsonify", `jsonify("x")`, pySemanticResponseEncode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := "def handler(request, response):\n    " + tc.call + "\n"
			result, err := NewPythonExtractor().Extract("http_flow.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 && edge.Meta[basetypes.MetaSemanticCategory] == tc.category {
					found++
				}
			}
			if found == 0 {
				t.Errorf("%s: missing %s argument flow", tc.call, tc.category)
			}
		})
	}
}
