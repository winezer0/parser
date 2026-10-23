package system

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestBuiltinCallPreservesLexicalDecision prevents later catalog passes from undoing scope evidence.
func TestBuiltinCallPreservesLexicalDecision(t *testing.T) {
	for _, state := range []string{"", basetypes.LexicalAbsent, basetypes.LexicalUnknown, basetypes.LexicalUninitialized, basetypes.LexicalBound} {
		t.Run(state, func(t *testing.T) {
			edge := &basetypes.Edge{Kind: basetypes.EdgeCalls, Meta: map[string]any{basetypes.MetaLexicalState: state}}
			got := ResolveBuiltinCall(basetypes.ToNode{Language: basetypes.LanguageJavaScript, Name: "parseInt", NodeKind: basetypes.KindFunction}, edge, false)
			want := ResolveShadowed
			if state == "" || state == basetypes.LexicalAbsent {
				want = ResolveResolved
			}
			require.Equal(t, want, got.Status)
		})
	}
}

// TestPHPLanguageConstructCall distinguishes reserved syntax from shadowable function and member calls.
func TestPHPLanguageConstructCall(t *testing.T) {
	for _, name := range []string{"isset", "empty", "ISSET", "EmPtY", "strlen", "demo\\isset", "$isset"} {
		t.Run(name, func(t *testing.T) {
			target := basetypes.ToNode{Language: basetypes.LanguagePHP, Name: name, NodeKind: basetypes.KindFunction}
			edge := &basetypes.Edge{Kind: basetypes.EdgeCalls, Meta: map[string]any{basetypes.MetaLexicalState: basetypes.LexicalUnknown}}
			construct := name == "isset" || name == "empty" || name == "ISSET" || name == "EmPtY"
			require.Equal(t, construct, IsLanguageConstructCall(target, edge))
			require.Equal(t, construct, IsLanguageConstructCall(target, nil))
			require.Equal(t, construct, ResolveBuiltinCall(target, edge, false).Resolved())
			if !construct {
				return
			}
			for _, key := range []string{basetypes.MetaReceiver, basetypes.MetaReceiverPath, basetypes.MetaReceiverType, basetypes.MetaLookupQualifiedName} {
				edge.Meta[key] = "demo"
				require.False(t, IsLanguageConstructCall(target, edge))
				delete(edge.Meta, key)
			}
			edge.Kind = basetypes.EdgeArgOf
			require.False(t, IsLanguageConstructCall(target, edge))
			target.QualName = "demo\\" + name
			require.False(t, IsLanguageConstructCall(target, nil))
			target.QualName = ""
			target.Language = basetypes.LanguageJavaScript
			require.False(t, IsLanguageConstructCall(target, nil))
		})
	}
}
