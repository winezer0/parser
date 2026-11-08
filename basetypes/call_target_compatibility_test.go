package basetypes

import "testing"

func TestUnresolvedCallTargetMatchesResolvedIdentity(t *testing.T) {
	unresolved := ToNode{NodeKind: KindFunction, Name: "Sprintf", PkgName: "fmt", Language: LanguageGo}.ToNodeID()
	resolved := ToNode{NodeKind: KindFunction, Name: "Sprintf", QualName: "fmt.Sprintf", PkgName: "fmt", Language: LanguageGo, SystemLayer: SystemLayerStdlib, IsResolved: true}.ToNodeID()
	if !UnresolvedCallTargetMatches(unresolved, resolved) {
		t.Fatal("same package and symbol at one callsite should be compatible")
	}

	for name, target := range map[string]string{
		"different symbol":   ToNode{NodeKind: KindFunction, Name: "Sprint", QualName: "fmt.Sprint", PkgName: "fmt", Language: LanguageGo, IsResolved: true}.ToNodeID(),
		"different package":  ToNode{NodeKind: KindFunction, Name: "Sprintf", QualName: "other.Sprintf", PkgName: "other", Language: LanguageGo, IsResolved: true}.ToNodeID(),
		"different language": ToNode{NodeKind: KindFunction, Name: "Sprintf", QualName: "fmt.Sprintf", PkgName: "fmt", Language: LanguagePython, IsResolved: true}.ToNodeID(),
		"different kind":     ToNode{NodeKind: KindMethod, Method: "Sprintf", QualName: "fmt.Sprintf", PkgName: "fmt", Language: LanguageGo, IsResolved: true}.ToNodeID(),
		"both unresolved":    ToNode{NodeKind: KindFunction, Name: "Sprintf", PkgName: "fmt", Language: LanguageGo}.ToNodeID(),
	} {
		t.Run(name, func(t *testing.T) {
			if UnresolvedCallTargetMatches(unresolved, target) {
				t.Fatalf("target %q unexpectedly matched", target)
			}
		})
	}
}
