package basetypes

// Edge is the general relation-edge structure for the code and infrastructure
// semantic graph. It describes dependency, call, association, mount, and other
// topological relations among code, resources, and services.
type Edge struct {
	// From is the source node ID of the relation edge.
	From string `json:"from"`
	// UnresolvedSource carries parser-only identity facts until dataflow detachment.
	UnresolvedSource *ToNode `json:"unresolved_source,omitempty"`
	// To is the destination node or unresolved target identity.
	To string `json:"to"`
	// UnresolvedTarget describes a virtual endpoint for which no node row exists.
	UnresolvedTarget *ToNode `json:"unresolved_target,omitempty"`
	// SyntheticTarget carries a prepared declaration until the indexer materializes it.
	SyntheticTarget *ToNode `json:"synthetic_target,omitempty"`
	// Kind is the edge type, using EdgeKind values such as call, inherit,
	// implement, mount, or cross-repository relation.
	Kind EdgeKind `json:"kind"`
	// TargetModuleClass classifies the target module when it is known.
	TargetModuleClass ModuleClass `json:"target_module_class,omitempty"`
	// ResolutionState records non-default target resolution outcomes.
	ResolutionState ResolutionState `json:"resolution_state,omitempty"`
	// TargetRelation records the resolved structural relationship to the target.
	TargetRelation TargetRelation `json:"target_relation,omitempty"`
	// ResolutionEvidence records the facts used to resolve the target.
	ResolutionEvidence ResolutionEvidence `json:"resolution_evidence,omitempty"`
	// CallBoundaryKind identifies external execution boundaries such as RPC or HTTP.
	CallBoundaryKind CallBoundaryKind `json:"call_boundary_kind,omitempty"`
	// SourceFile is the file path where the relation is defined.
	SourceFile string `json:"source_file"`
	// Line is the one-based source code line number where the relation appears; zero is unknown.
	Line int `json:"line"`
	// SourceCol is the one-based UTF-8 byte column where the relation appears; zero is unknown.
	SourceCol int `json:"source_col"`

	// ArgCount records the number of arguments for a call edge.
	ArgCount *ArityRange `json:"arg_count,omitempty"`

	// Origin is the original resolution source, such as ast_resolved,
	// lsp_resolved, or ast_inferred.
	Origin string `json:"origin,omitempty"`
	// CrossRepo marks whether the edge links across repositories.
	CrossRepo bool `json:"cross_repo,omitempty"`
	// Vias records all readable provenance channels that produced a synthesized
	// or inferred edge, for example grpc.stub, sql.callsite, or temporal.start.
	// It is evidence only and is not part of edge identity or deduplication.
	Vias []string `json:"vias,omitempty"`
	// Alias is optional relation evidence used by unresolved call and path
	// diagnostics. Import aliases belong to ImportBindingFact and are not
	// persisted as graph-edge identity.
	Alias string `json:"alias,omitempty"`

	// Meta stores private internal metadata for system logic.
	// It may contain semantic provenance, resource hints, and temporary markers.
	// In production JSON it should ideally be hidden from external consumers.
	Meta map[string]any `json:"meta,omitempty"`
}
