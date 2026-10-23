package tsemitter

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppExplicitQualNameSurvivesNodeEmission keeps native class ownership from being prefixed twice.
func TestCppExplicitQualNameSurvivesNodeEmission(t *testing.T) {
	for _, kind := range []basetypes.NodeKind{basetypes.KindMethod, basetypes.KindField, basetypes.KindEnumMember, basetypes.KindType, basetypes.KindFunction} {
		t.Run(string(kind), func(t *testing.T) {
			emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "main.cpp", Language: basetypes.LanguageCpp})
			node := emitter.Node(NodeSpec{Name: "member", Kind: kind, PkgName: "ns", TypeName: "ns::User", QualName: "ns::User::member", StartLine: 2, StartCol: 5})
			if node.QualName != "ns::User::member" {
				t.Fatalf("qualified declaration changed: %q", node.QualName)
			}
			if target := basetypes.ToNodeFromID(node.ID); target.QualName != node.QualName {
				t.Fatalf("node identity lost qualified declaration: %q", node.ID)
			}
		})
	}
}
