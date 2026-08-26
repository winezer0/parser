package basetypes

import "testing"

func TestApplyLegacyNodeSourceSeparatesClassification(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		module      ModuleClass
		state       ResolutionState
		boundary    CallBoundaryKind
		declaration DeclarationOrigin
	}{
		{name: "local", source: SourceLocal, module: ModuleLocalProject},
		{name: "dependency", source: SourceDep, module: ModuleDependency},
		{name: "standard library", source: SourceStd, module: ModuleStandardLibrary},
		{name: "rpc", source: SourceRpc, state: ResolutionExternal, boundary: BoundaryRPC},
		{name: "inline", source: SourceInline, declaration: DeclarationInline},
		{name: "missing", source: SourceMiss, state: ResolutionMissing},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node := &Node{}
			ApplyLegacyNodeSource(node, test.source)
			if node.ModuleClass != test.module || node.ResolutionState != test.state ||
				node.BoundaryKind != test.boundary || node.DeclarationOrigin != test.declaration {
				t.Fatalf("classification = %#v", node)
			}
		})
	}
}

func TestApplyLegacyEdgeSourceSeparatesClassification(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		module   ModuleClass
		state    ResolutionState
		evidence ResolutionEvidence
	}{
		{name: "local", source: SourceLocal, module: ModuleLocalProject},
		{name: "dependency", source: SourceDep, module: ModuleDependency},
		{name: "standard library", source: SourceStd, module: ModuleStandardLibrary},
		{name: "import", source: SourceImport, state: ResolutionUnresolved, evidence: EvidenceExplicitImport},
		{name: "missing", source: SourceMiss, state: ResolutionMissing},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			edge := &Edge{}
			ApplyLegacyEdgeSource(edge, test.source)
			if edge.TargetModuleClass != test.module || edge.ResolutionState != test.state ||
				edge.ResolutionEvidence != test.evidence {
				t.Fatalf("classification = %#v", edge)
			}
		})
	}
}

func TestExternalClassificationUsesIndependentDimensions(t *testing.T) {
	if IsExternalNode(&Node{ResolutionState: ResolutionMissing}) {
		t.Fatal("missing node must not be classified as external")
	}
	if !IsExternalNode(&Node{ModuleClass: ModuleDependency}) {
		t.Fatal("dependency node must be external")
	}
	if !IsExternalEdge(&Edge{BoundaryKind: BoundaryHTTP}) {
		t.Fatal("HTTP edge must be external")
	}
}
