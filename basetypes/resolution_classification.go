package basetypes

// ModuleClass identifies where a declaration or import target belongs.
type ModuleClass uint8

const (
	ModuleUnknown ModuleClass = iota
	ModuleLocalProject
	ModuleWorkspace
	ModuleStandardLibrary
	ModuleSystem
	ModuleDependency
	ModuleGenerated
)

// ResolutionState identifies whether a relation or binding has a concrete target.
type ResolutionState uint8

const (
	ResolutionUnspecified ResolutionState = iota
	ResolutionUnresolved
	ResolutionResolved
	ResolutionAmbiguous
	ResolutionMissing
	ResolutionExternal
)

const (
	// ResolutionStateUnspecifiedName is the display name for an unset state.
	ResolutionStateUnspecifiedName = "unspecified"
	// ResolutionStateUnresolvedName is the display name for an unresolved state.
	ResolutionStateUnresolvedName = "unresolved"
	// ResolutionStateResolvedName is the display name for a resolved state.
	ResolutionStateResolvedName = "resolved"
	// ResolutionStateAmbiguousName is the display name for an ambiguous state.
	ResolutionStateAmbiguousName = "ambiguous"
	// ResolutionStateMissingName is the display name for a missing state.
	ResolutionStateMissingName = "missing"
	// ResolutionStateExternalName is the display name for an external state.
	ResolutionStateExternalName = "external"
)

// ResolutionStateName returns the canonical display name for a resolution state.
func ResolutionStateName(state ResolutionState) string {
	switch state {
	case ResolutionResolved:
		return ResolutionStateResolvedName
	case ResolutionUnresolved:
		return ResolutionStateUnresolvedName
	case ResolutionAmbiguous:
		return ResolutionStateAmbiguousName
	case ResolutionMissing:
		return ResolutionStateMissingName
	case ResolutionExternal:
		return ResolutionStateExternalName
	default:
		return ResolutionStateUnspecifiedName
	}
}

// TargetRelation identifies the structural relationship between caller and target.
type TargetRelation uint8

const (
	RelationUnknown TargetRelation = iota
	RelationSameFile
	RelationSameType
	RelationSamePackage
	RelationSameProject
	RelationSameWorkspace
	RelationExternalModule
)

// ResolutionEvidence records the independent facts used to resolve a relation.
type ResolutionEvidence uint32

const (
	EvidenceNone         ResolutionEvidence = 0
	EvidenceLexicalScope ResolutionEvidence = 1 << iota
	EvidenceReceiverType
	EvidenceSamePackage
	EvidenceExplicitImport
	EvidenceModuleBinding
	EvidenceWorkspaceIndex
	EvidenceManifest
	EvidenceTypeInference
	EvidenceLSP
	EvidenceHeuristic
)

// CallBoundaryKind identifies a code or external execution boundary.
type CallBoundaryKind uint8

const (
	BoundaryCode CallBoundaryKind = iota
	BoundaryRPC
	BoundaryHTTP
	BoundaryMessage
	BoundaryDatabase
	BoundaryNative
)

// DeclarationOrigin identifies how a declaration node was produced.
type DeclarationOrigin uint8

const (
	DeclarationSource DeclarationOrigin = iota
	DeclarationInline
	DeclarationGenerated
	DeclarationSynthetic
)

// TargetClassification is the parser/resolver hand-off for target identity.
// It keeps orthogonal module, resolution, relation, evidence, and boundary
// dimensions together without collapsing them into a string tag.
type TargetClassification struct {
	ModuleClass ModuleClass
	State       ResolutionState
	Relation    TargetRelation
	Evidence    ResolutionEvidence
	Boundary    CallBoundaryKind
}

// ApplyToEdge copies a target classification to an edge.
func (classification TargetClassification) ApplyToEdge(edge *Edge) {
	if edge == nil {
		return
	}
	edge.TargetModuleClass = classification.ModuleClass
	edge.ResolutionState = classification.State
	edge.TargetRelation = classification.Relation
	edge.ResolutionEvidence |= classification.Evidence
	edge.BoundaryKind = classification.Boundary
}

// ImportTargetClassification constructs the common explicit-import shape.
func ImportTargetClassification(class ModuleClass) TargetClassification {
	state := ResolutionUnresolved
	relation := RelationUnknown
	if IsExternalModuleClass(class) {
		state = ResolutionExternal
		relation = RelationExternalModule
	}
	return TargetClassification{ModuleClass: class, State: state, Relation: relation, Evidence: EvidenceExplicitImport}
}

// UnresolvedTargetClassification constructs an unresolved parser target.
func UnresolvedTargetClassification() TargetClassification {
	return TargetClassification{State: ResolutionUnresolved}
}

// IsExternalModuleClass reports whether a module class is outside the workspace.
func IsExternalModuleClass(class ModuleClass) bool {
	switch class {
	case ModuleStandardLibrary, ModuleSystem, ModuleDependency:
		return true
	default:
		return false
	}
}

// IsLocalModuleClass reports whether a module class belongs to local code.
func IsLocalModuleClass(class ModuleClass) bool {
	return class == ModuleLocalProject || class == ModuleWorkspace
}

// IsExternalNode reports whether a node belongs to an external module or boundary.
func IsExternalNode(node *Node) bool {
	return node != nil && (IsExternalModuleClass(node.ModuleClass) ||
		node.BoundaryKind != BoundaryCode || node.ResolutionState == ResolutionExternal)
}

// IsExternalEdge reports whether an edge targets an external module or boundary.
func IsExternalEdge(edge *Edge) bool {
	return edge != nil && (IsExternalModuleClass(edge.TargetModuleClass) ||
		edge.BoundaryKind != BoundaryCode || edge.ResolutionState == ResolutionExternal)
}
