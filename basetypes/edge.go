package basetypes

// Edge is the general relation-edge structure for the code and infrastructure
// semantic graph. It describes dependency, call, association, mount, and other
// topological relations among code, resources, and services.
type Edge struct {
	// From is the source node ID of the relation edge.
	From string `json:"from"`
	// To is the destination node ID of the relation edge, or a formatted string target.
	To string `json:"to"`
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
	// BoundaryKind identifies external execution boundaries such as RPC or HTTP.
	BoundaryKind CallBoundaryKind `json:"boundary_kind,omitempty"`
	// SourceFile is the file path where the relation is defined.
	SourceFile string `json:"source_file"`
	// Line is the source code line number where the relation appears.
	Line int `json:"line"`
	// SourceCol is the zero-based source column where the relation appears.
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
	// Alias is the renamed name carried by a per-binding import or a
	// re-export edge - the local name for `import { x as alias }` and the
	// exported name for `export { x as alias } from `. Empty when the binding
	// is not renamed (the local/exported name equals the upstream name) and
	// on every non-import edge. The edge's To still targets the upstream
	// (original) name, so the alias is the only place the renamed identifier
	// is recorded. It is part of import/re-export edge identity.
	Alias string `json:"alias,omitempty"`

	// Meta stores private internal metadata for system logic.
	// It may contain semantic provenance, resource hints, and temporary markers.
	// In production JSON it should ideally be hidden from external consumers.
	Meta map[string]any `json:"meta,omitempty"`
}

// CloneEdge returns an independently mutable copy of an edge.
func CloneEdge(edge *Edge) *Edge {
	if edge == nil {
		return nil
	}
	cloned := *edge
	if edge.ArgCount != nil {
		argCount := *edge.ArgCount
		cloned.ArgCount = &argCount
	}
	cloned.Vias = append([]string(nil), edge.Vias...)
	if edge.Meta != nil {
		cloned.Meta = make(map[string]any, len(edge.Meta))
		for key, value := range edge.Meta {
			cloned.Meta[key] = cloneEdgeMetaValue(value)
		}
	}
	return &cloned
}

// cloneEdgeMetaValue recursively copies JSON-shaped mutable metadata values.
func cloneEdgeMetaValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		cloned := make(map[string]any, len(typed))
		for key, child := range typed {
			cloned[key] = cloneEdgeMetaValue(child)
		}
		return cloned
	case []any:
		cloned := make([]any, len(typed))
		for index, child := range typed {
			cloned[index] = cloneEdgeMetaValue(child)
		}
		return cloned
	case []string:
		return append([]string(nil), typed...)
	case map[string]string:
		cloned := make(map[string]string, len(typed))
		for key, child := range typed {
			cloned[key] = child
		}
		return cloned
	default:
		return value
	}
}
