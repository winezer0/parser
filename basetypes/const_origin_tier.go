package basetypes

// Origin constants define the resolution source of semantic edges.
// They represent the confidence level of code-semantic relationships from high to low.
// OriginScore is the only conversion from graph evidence to confidence.
const (
	// OriginLSPResolved is the highest-confidence level: precise LSP/compiler-grade resolution.
	// It is confirmed by tools such as LSP, Go type information, or SCIP, with an exact target-symbol match.
	// The result is effectively compiler-equivalent and safe for refactoring or strict architecture analysis.
	OriginLSPResolved = "lsp_resolved"

	// OriginLSPDispatch represents LSP-backed interface or dynamic dispatch resolution.
	// It captures semantic dispatch from an interface to an implementation and is slightly less direct than a concrete symbol match.
	OriginLSPDispatch = "lsp_dispatch"

	// OriginASTResolved represents precise AST-based resolution.
	// It is derived from parser structure within a compilation unit, with a unique and unambiguous target.
	// It does not require a complete type system but still reflects reliable native code structure.
	OriginASTResolved = "ast_resolved"

	// OriginASTInferred represents AST-based inferred resolution.
	// It is derived from AST-extracted type information and logical inference without compiler validation.
	OriginASTInferred = "ast_inferred"

	// OriginASTInferredFallback represents AST-backed evidence whose target remains ambiguous or unresolved.
	OriginASTInferredFallback = "ast_inferred_fallback"

	// OriginTextMatched represents name-only text matching with low confidence.
	// It is generated from identifier-name matching without syntax or structural validation, so false positives are possible.
	OriginTextMatched = "text_matched"

	// OriginSpeculative represents speculative dispatch inference with the lowest confidence.
	// It covers guessed relationships such as dynamic calls, reflection, decorators, or registry-driven implicit dispatch.
	OriginSpeculative = "speculative"

	// OriginUnknown represents an edge whose provenance is not available.
	// It remains queryable but must never receive a neutral or high score.
	OriginUnknown = "unknown"
)

// KnownOrigins returns every supported edge evidence origin in confidence order.
func KnownOrigins() []string {
	return []string{
		OriginLSPResolved, OriginLSPDispatch, OriginASTResolved, OriginASTInferred,
		OriginTextMatched, OriginASTInferredFallback, OriginSpeculative, OriginUnknown,
	}
}

// IsKnownOrigin reports whether origin belongs to the public evidence contract.
func IsKnownOrigin(origin string) bool {
	switch origin {
	case OriginLSPResolved, OriginLSPDispatch, OriginASTResolved, OriginASTInferred,
		OriginTextMatched, OriginASTInferredFallback, OriginSpeculative, OriginUnknown:
		return true
	}
	return false
}

// OriginScore converts an edge Origin into its sole derived 0..1 confidence
// weight. Edge kind is deliberately excluded: relation semantics and
// provenance are separate dimensions, and a second edge-kind score would
// recreate the multiple-scoring problem this function is meant to prevent.
// This provides one shared scoring entry point for data-flow, call-chain,
// and trace-confidence ordering across features such as flow_between,
// taint_paths, and trace_path.
func OriginScore(origin string) float64 {
	// Prefer the fine-grained origin when it is present.
	switch origin {
	case OriginLSPResolved:
		// Precise LSP resolution receives full confidence.
		return 1
	case OriginLSPDispatch:
		// LSP-backed interface or semantic dispatch.
		return 0.95
	case OriginASTResolved:
		// Precise AST-structured resolution.
		return 0.9
	case OriginASTInferred:
		// AST-based inferred resolution.
		return 0.7
	case OriginASTInferredFallback:
		// AST evidence exists, but the target is not uniquely established.
		return 0.35
	case OriginTextMatched:
		// Name-only text matching.
		return 0.4
	case OriginSpeculative:
		// Speculative or dynamic-call inference is below text matching.
		return 0.2
	case OriginUnknown, "":
		// Missing provenance must not receive a neutral edge-kind default.
		return 0
	}
	return 0
}

// OriginForEdgeEvidence classifies edge evidence into an Origin.
// Edge kind and domain-specific confidence are inputs to classification only;
// provider names are deliberately excluded because semantic_source is provenance, not proof strength.
func OriginForEdgeEvidence(kind EdgeKind, confidence float64) string {
	// First class: pure structured-syntax relationships extracted directly by parsers.
	// These are unambiguous and therefore default to precise AST resolution.
	switch kind {
	case EdgeDefines, EdgeImports, EdgeContains, EdgeExtends, EdgeMemberOf,
		EdgeImplements, EdgeProvides, EdgeConsumes, EdgeMatches,
		// Coverage structural edges:
		// the extractor emits an explicit source-to-target binding for each edge,
		// so they share the post-AST structural layer.
		EdgeParamOf, EdgeAliases, EdgeComposes, EdgeLicensedAs,
		EdgeOwns, EdgeAuthored, EdgeGeneratedBy, EdgeDependsOnModule,
		EdgePackageWorkspaceMember,
		EdgeCaptures,
		// Framework-layer edges:
		// routes, message queues, ORM relations, and rendered-child structure
		// are all extracted by dedicated extractors with explicit structural evidence.
		EdgeFrameworkEntry, EdgeRouteDispatches, EdgeDispatchesTo, EdgeProducesTopic, EdgeConsumesTopic,
		EdgeModelsTable, EdgeRendersChild,

		// Data-flow edges: variable flow, arguments, and return-value links.
		// EdgeValueFlow is extracted inside the program structure and is already resolved.
		// EdgeArgOf and EdgeReturnsTo inherit ast_resolved once both endpoints are linked.
		// This classifier only assigns the default tier for newly created edges.
		EdgeValueFlow, EdgeArgOf, EdgeReturnsTo,

		// Infrastructure resource relationships: containers, config, mounts, ports, env usage, and similar links.
		// These edges are extracted structurally from configuration text by dedicated parsers such as K8s, Kustomize, and Dockerfile extractors.
		EdgeConfigures, EdgeMounts, EdgeExposes, EdgeDependsOn, EdgeUsesEnv,
		// Capability edges synthesized from existing structural edges.
		// reads_config, reads, and writes belong to the same structural layer.
		EdgeReadsEnv, EdgeAccessesField:
		return OriginASTResolved
	}

	// Second class: inferred relationships ranked by confidence score.
	switch {
	case confidence >= 0.9:
		// High confidence maps to precise AST resolution.
		return OriginASTResolved
	case confidence >= 0.5:
		// Medium confidence maps to inferred AST resolution.
		return OriginASTInferred
	}
	// Low confidence degrades to text-based name matching.
	return OriginTextMatched
}
