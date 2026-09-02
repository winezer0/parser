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
		edge := &Edge{}
		ImportTargetClassification(test.class).ApplyToEdge(edge)
		if edge.TargetModuleClass != test.class || edge.ResolutionState != test.state || edge.TargetRelation != test.relation || edge.ResolutionEvidence&EvidenceExplicitImport == 0 {
			t.Fatalf("classification for %d = %#v", test.class, edge)
		}
	}
}

func TestTargetClassificationPreservesIndependentEvidence(t *testing.T) {
	edge := &Edge{ResolutionEvidence: EvidenceLexicalScope}
	TargetClassification{
		ModuleClass: ModuleWorkspace,
		State:       ResolutionResolved,
		Relation:    RelationSameWorkspace,
		Evidence:    EvidenceReceiverType | EvidenceExplicitImport,
		Boundary:    BoundaryRPC,
	}.ApplyToEdge(edge)
	wantEvidence := EvidenceLexicalScope | EvidenceReceiverType | EvidenceExplicitImport
	if edge.TargetModuleClass != ModuleWorkspace || edge.ResolutionState != ResolutionResolved || edge.TargetRelation != RelationSameWorkspace || edge.BoundaryKind != BoundaryRPC || edge.ResolutionEvidence != wantEvidence {
		t.Fatalf("classification = %#v", edge)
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
