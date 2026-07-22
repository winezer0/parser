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
	// Source classifies the edge source.
	Source string `json:"source,omitempty"`
	// SourceFile is the file path where the relation is defined.
	SourceFile string `json:"source_file"`
	// Line is the source code line number where the relation appears.
	Line int `json:"line"`

	// ArgCount records the number of arguments for a call edge.
	ArgCount *int `json:"arg_count,omitempty"`

	// Confidence is a 0~1 confidence score used for internal filtering and
	// threshold decisions. It is excluded from JSON to reduce payload size.
	Confidence float64 `json:"-"`
	// ConfidenceLabel is the display label for the confidence level.
	ConfidenceLabel string `json:"confidence_label,omitempty"`
	// Origin is the original resolution source, such as ast_resolved,
	// lsp_resolved, or ast_inferred.
	Origin string `json:"origin,omitempty"`
	// Tier groups resolution quality derived from Origin, such as ast, lsp, or
	// heuristic. It is primarily used for UI display, filtering, and comparison,
	// and is typically filled by a later pipeline stage.
	Tier string `json:"tier,omitempty"`
	// CrossRepo marks whether the edge links across repositories.
	CrossRepo bool `json:"cross_repo,omitempty"`
	// Context describes the reference role this usage plays relative to the
	// target symbol. Expected values include parameter_type, return_type, field,
	// value, type, attribute, generic_arg, and call.
	// The stored value is usually empty and is populated on demand when
	// RefContextOf classifies usages in `find_usages`, for example
	// `find_usages context:"parameter_type"`.
	// It is query-time context only and is not part of edge identity or the
	// deduplication key.
	Context string `json:"context,omitempty"`

	// ReturnUsage records how the caller uses a function's return value.
	// Expected values include discarded, assigned, partially_ignored, returned,
	// goroutine, deferred, argument, and condition.
	// It is derived from internal metadata analysis and is used to determine
	// whether the return value is actually consumed. It is not part of edge
	// identity or deduplication.
	ReturnUsage string `json:"return_usage,omitempty"`

	// Via is a readable provenance channel for synthesized or inferred edges,
	// for example grpc.stub, sql.callsite, or temporal.start. It identifies the
	// framework or rule that produced the edge and is not part of edge identity
	// or deduplication.
	Via string `json:"via,omitempty"`
	// Alias is the renamed name carried by a per-binding import or a
	// re-export edge - the local name for `import { x as alias }` and the
	// exported name for `export { x as alias } from `. Empty when the binding
	// is not renamed (the local/exported name equals the upstream name) and
	// on every non-import edge. The edge's To still targets the upstream
	// (original) name, so the alias is the only place the renamed identifier
	// is recorded. Not part of the edge identity / dedup key.
	Alias string `json:"alias,omitempty"`

	// Meta stores private internal metadata for system logic.
	// It may contain semantic provenance, resource hints, and temporary markers.
	// In production JSON it should ideally be hidden from external consumers.
	Meta map[string]any `json:"meta,omitempty"`
}
