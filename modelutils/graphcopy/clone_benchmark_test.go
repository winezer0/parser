package graphcopy

import (
	"runtime"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// BenchmarkCloneMeta measures ordinary graph metadata separately from typed fallback containers.
func BenchmarkCloneMeta(b *testing.B) {
	for _, fixture := range []struct {
		name  string
		value map[string]any
	}{
		{name: "scalar", value: map[string]any{
			"workspace_id": "workspace", "repo_prefix": "github.com/example/repo",
			"project_id": "project", "scope_id": "scope", "module": "example",
			"file": "pkg/example.go", "symbol": "example.Run", "line": 19,
		}},
		{name: "nested", value: map[string]any{
			"labels": map[string]any{"name": "Run", "tags": []string{"one", "two"}},
			"items":  []any{map[string]any{"name": "first"}, "second"},
		}},
		{name: "typed", value: map[string]any{"value": namedMetadataFixture()}},
		{name: "diagnostics", value: map[string]any{"value": []basetypes.StageDiagnostic{{Code: basetypes.DiagnosticReadFailed, Message: "original", FilePath: "pkg/example.go", Line: 19}}}},
		{name: "candidates", value: map[string]any{
			basetypes.MetaCandidateEvidence: []basetypes.CandidateEvidence{{
				CandidateID: "candidate", Supports: []basetypes.CandidateSupport{{Reason: "local", MatchType: "exact"}},
			}},
		}},
	} {
		b.Run(fixture.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				runtime.KeepAlive(CloneMeta(fixture.value))
			}
		})
	}
}
