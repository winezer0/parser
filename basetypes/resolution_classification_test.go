package basetypes

import "testing"

func TestImportTargetClassificationSeparatesDimensions(t *testing.T) {
	tests := []struct {
		class    ModuleClass
		state    ResolutionState
		relation TargetRelation
	}{
		{ModuleUnknown, ResolutionUnresolved, RelationUnknown},
		{ModuleLocalProject, ResolutionUnresolved, RelationUnknown},
		{ModuleDependency, ResolutionExternal, RelationExternalModule},
		{ModuleStandardLibrary, ResolutionExternal, RelationExternalModule},
	}
	for _, test := range tests {
		classification := ImportTargetClassification(test.class)
		if classification.ModuleClass != test.class || classification.State != test.state || classification.Relation != test.relation || classification.Evidence&EvidenceExplicitImport == 0 {
			t.Fatalf("classification for %d = %#v", test.class, classification)
		}
	}
}

func TestResolutionStateName(t *testing.T) {
	tests := []struct {
		state ResolutionState
		want  string
	}{
		{ResolutionUnspecified, ResolutionStateUnspecifiedName},
		{ResolutionUnresolved, ResolutionStateUnresolvedName},
		{ResolutionResolved, ResolutionStateResolvedName},
		{ResolutionAmbiguous, ResolutionStateAmbiguousName},
		{ResolutionMissing, ResolutionStateMissingName},
		{ResolutionExternal, ResolutionStateExternalName},
		{ResolutionState(255), ResolutionStateUnspecifiedName},
	}
	for _, test := range tests {
		if got := ResolutionStateName(test.state); got != test.want {
			t.Fatalf("ResolutionStateName(%d) = %q, want %q", test.state, got, test.want)
		}
	}
}

// TestEffectiveEdgeResolutionState prioritizes persisted state over endpoint shape.
func TestEffectiveEdgeResolutionState(t *testing.T) {
	resolved := ToNode{NodeKind: KindFunction, Name: "target", IsResolved: true}.InitToNodeID()
	unresolved := ToNode{NodeKind: KindFunction, Name: "target"}.InitToNodeID()
	tests := []struct {
		name string
		edge *Edge
		want ResolutionState
	}{
		{name: "explicit ambiguous node", edge: &Edge{To: resolved, ResolutionState: ResolutionAmbiguous}, want: ResolutionAmbiguous},
		{name: "legacy node", edge: &Edge{To: resolved}, want: ResolutionResolved},
		{name: "legacy unresolved", edge: &Edge{To: unresolved}, want: ResolutionUnresolved},
		{name: "scoped unresolved", edge: &Edge{To: "repo::" + unresolved}, want: ResolutionUnresolved},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := EffectiveEdgeResolutionState(test.edge); got != test.want {
				t.Fatalf("EffectiveEdgeResolutionState() = %v, want %v", got, test.want)
			}
		})
	}
}
