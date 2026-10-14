package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSImportVisibilityAcrossSwitchCatchAndGenerator checks lexical call targets.
func TestTSImportVisibilityAcrossSwitchCatchAndGenerator(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		localLine  int
		sharedLine int
		outerLine  int
	}{
		{"switch lexical binding", `function run(kind: number) {
  switch (kind) {
    case 0: const api = local; api.send(); break;
    default: api.send();
  }
  api.send();
}`, 4, 5, 7},
		{"catch destructuring", `function run() {
  try { throw { api: local }; }
  catch ({ api }) { api.send(); }
  api.send();
}`, 4, 0, 5},
		{"generator parameter", `function* run(api: {send(): void}) {
  api.send();
  yield 1;
}
function host() { api.send(); }`, 3, 0, 6},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("import * as api from './api';\n" + tc.body)
			result, err := NewTypeScriptExtractor().Extract("scope.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || (edge.Line != tc.localLine && edge.Line != tc.sharedLine && edge.Line != tc.outerLine) {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Name != "send" {
					continue
				}
				if (edge.Line == tc.localLine || edge.Line == tc.sharedLine) && target.PkgName != "" {
					t.Fatalf("local binding borrowed import: %#v", target)
				}
				if edge.Line == tc.outerLine && target.PkgName != "./api" {
					t.Fatalf("visible import lost: %#v", target)
				}
				seen[edge.Line] = true
			}
			if !seen[tc.localLine] || !seen[tc.outerLine] {
				t.Fatalf("missing local/outer calls: %v", seen)
			}
			if tc.sharedLine != 0 && !seen[tc.sharedLine] {
				t.Fatalf("missing shared switch scope call: %v", seen)
			}
		})
	}
}
