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
