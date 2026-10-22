package system

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestResolveBuiltinCall verifies that member syntax cannot bind a global homonym.
func TestResolveBuiltinCall(t *testing.T) {
	tests := []struct {
		name     string
		target   basetypes.ToNode
		meta     map[string]any
		shadowed bool
		want     ResolveStatus
		kind     basetypes.NodeKind
	}{
		{name: "global", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Name: "run", NodeKind: basetypes.KindFunction}, want: ResolveResolved, kind: basetypes.KindFunction},
		{name: "bare method placeholder", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Method: "run", TypeName: "*", NodeKind: basetypes.KindMethod}, want: ResolveResolved, kind: basetypes.KindFunction},
		{name: "typed member", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Method: "run", TypeName: "Alpha", NodeKind: basetypes.KindMethod}, want: ResolveNotFound},
		{name: "receiver metadata", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Method: "run", TypeName: "*", NodeKind: basetypes.KindMethod}, meta: map[string]any{basetypes.MetaReceiverType: "Alpha"}, want: ResolveNotFound},
		{name: "unknown member", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Method: "run", NodeKind: basetypes.KindMethod}, meta: map[string]any{basetypes.MetaReceiver: "worker"}, want: ResolveNotFound},
		{name: "extension", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Method: "let", TypeName: "Alpha", NodeKind: basetypes.KindMethod}, want: ResolveResolved, kind: basetypes.KindMethod},
		{name: "qualified", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Name: "run", PkgName: "business"}, want: ResolveNotFound},
		{name: "local shadow", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Name: "run"}, shadowed: true, want: ResolveShadowed},
		{name: "import shadow", target: basetypes.ToNode{Language: basetypes.LanguageKotlin, Name: "run"}, meta: map[string]any{basetypes.MetaImportShadowed: true}, want: ResolveShadowed},
		{name: "missing language", target: basetypes.ToNode{Name: "run"}, want: ResolveNotFound},
		{name: "empty", want: ResolveNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveBuiltinCall(tt.target, &basetypes.Edge{Meta: tt.meta}, tt.shadowed)
			if got.Status != tt.want || got.Result.Kind != tt.kind {
				t.Fatalf("decision = %#v, want status=%s kind=%s", got, tt.want, tt.kind)
			}
		})
	}
	if got := ResolveBuiltinCall(basetypes.ToNode{Language: basetypes.LanguageKotlin, Name: "run"}, nil, false); !got.Resolved() {
		t.Fatalf("nil edge decision = %#v", got)
	}
}
