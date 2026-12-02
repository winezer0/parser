package dynamicdispatch

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestSourceCallPriorityRequiresProof checks source identity, receiver strength and catalog separation.
func TestSourceCallPriorityRequiresProof(t *testing.T) {
	method := &basetypes.Node{ID: "source", Kind: basetypes.KindMethod, Name: "GetMethod", TypeName: "Fake", FilePath: "source.cs", StartLine: 1}
	synthetic := *method
	synthetic.ID, synthetic.Meta = "synthetic", map[string]any{basetypes.MetaSynthetic: true}
	closure := *method
	closure.ID, closure.Kind = "closure", basetypes.KindClosure
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{method, &synthetic, &closure}}
	for _, test := range []struct {
		name     string
		evidence SourceCallEvidence
		want     bool
	}{
		{"exact source", SourceCallEvidence{TargetID: "source", SourceFile: "source.cs"}, true},
		{"source closure", SourceCallEvidence{TargetID: "closure", SourceFile: "source.cs"}, true},
		{"foreign source", SourceCallEvidence{TargetID: "source", SourceFile: "other.cs"}, false},
		{"missing source", SourceCallEvidence{TargetID: "missing", SourceFile: "source.cs"}, false},
		{"synthetic endpoint", SourceCallEvidence{TargetID: "synthetic", SourceFile: "source.cs"}, false},
		{"typed lookup", SourceCallEvidence{SourceFile: "source.cs", ReceiverType: "Fake", Method: "GetMethod", ReceiverEvidence: basetypes.ReceiverEvidenceTyped}, true},
		{"explicit lookup", SourceCallEvidence{SourceFile: "source.cs", ReceiverType: "Fake", Method: "GetMethod", ReceiverEvidence: basetypes.ReceiverEvidenceExplicit}, true},
		{"unproved lookup", SourceCallEvidence{SourceFile: "source.cs", ReceiverType: "Fake", Method: "GetMethod", ReceiverEvidence: basetypes.ReceiverEvidenceNone}, false},
		{"different type", SourceCallEvidence{SourceFile: "source.cs", ReceiverType: "Type", Method: "GetMethod", ReceiverEvidence: basetypes.ReceiverEvidenceTyped}, false},
		{"different method", SourceCallEvidence{SourceFile: "source.cs", ReceiverType: "Fake", Method: "Invoke", ReceiverEvidence: basetypes.ReceiverEvidenceTyped}, false},
		{"missing file", SourceCallEvidence{TargetID: "source"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, PreferSourceCall(result, test.evidence))
			result.FileFactIndex = basetypes.BuildFileFactIndex(result)
			require.Equal(t, test.want, PreferSourceCall(result, test.evidence))
			result.FileFactIndex = nil
		})
	}
	require.False(t, PreferSourceCall(nil, SourceCallEvidence{TargetID: "source", SourceFile: "source.cs"}))
}

// TestFunctionValueIdentityRejectsAmbiguity keeps alias spelling separate from target declaration proof.
func TestFunctionValueIdentityRejectsAmbiguity(t *testing.T) {
	at := basetypes.LexicalPosition{Line: 2, Column: 3}
	binding := basetypes.LexicalBindingFact{Name: "callback_fn", Kind: basetypes.LexicalVariable, Stable: true, CallableDeclaration: &at}
	target := &basetypes.Node{ID: "run", Name: "run", Kind: basetypes.KindFunction, Meta: map[string]any{basetypes.MetaLexicalDeclaration: at.Identity()}}
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{nil, target}}
	require.Equal(t, target, SourceCallableValue(result, binding))
	require.True(t, CallableValueMatches(binding, target))
	mutable := binding
	mutable.Stable = false
	require.Nil(t, SourceCallableValue(result, mutable))
	mutable.CallableAt = &at
	require.Equal(t, target, SourceCallableValue(result, mutable))
	missing := binding
	missing.CallableDeclaration = nil
	require.Nil(t, SourceCallableValue(result, missing))
	invalid := binding
	invalid.CallableDeclaration = &basetypes.LexicalPosition{}
	require.Nil(t, SourceCallableValue(result, invalid))
	require.Nil(t, SourceCallableValue(nil, binding))
	duplicate := *target
	duplicate.ID = "other"
	result.Nodes = append(result.Nodes, &duplicate)
	require.Nil(t, SourceCallableValue(result, binding))
	closure := *target
	closure.Kind = basetypes.KindClosure
	require.False(t, CallableValueMatches(binding, &closure))
}
