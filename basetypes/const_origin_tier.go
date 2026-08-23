package basetypes

// The codebase uses two related resolution taxonomies for edges.
//  1. Fine-grained origin: Origin records the concrete resolution mechanism.
//     Examples: lsp_resolved, lsp_dispatch, ast_resolved,
//     ast_inferred, text_matched, speculative.
//  2. Coarse-grained tier: Tier groups origins into three display-friendly bands.
//     ResolvedBy() merges origins into:
//     lsp       - high-precision LSP/compiler-backed resolution
//     ast       - structured AST-backed resolution
//     heuristic - inferred or low-precision matching
//
// Origin constants define the resolution source of semantic edges.
// They represent the confidence level of code-semantic relationships from high to low.
// Use OriginScore for all ordering and threshold checks. Tier remains a
// presentation-only grouping and must not define a second score scale.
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

	// OriginTextMatched represents name-only text matching with low confidence.
	// It is generated from identifier-name matching without syntax or structural validation, so false positives are possible.
	OriginTextMatched = "text_matched"

	// OriginSpeculative represents speculative or hidden dispatch inference with the lowest confidence.
	// It covers guessed relationships such as dynamic calls, reflection, decorators, or registry-driven implicit dispatch.
	// It is hidden by default and only shown when explicitly requested; nodes may also set Meta[MetaSpeculative]=true.
	OriginSpeculative = "speculative"

	// OriginUnknown represents an edge whose provenance is not available.
	// It remains queryable but must never receive a neutral or high score.
	OriginUnknown = "unknown"
)

// Tier constants are coarse-grained resolution classes derived from fine-grained Origin values.
// They are intended for UI display, reporting, metrics, and generic filtering.
const (
	// TierLSP represents compiler/LSP-grade precise resolution and has the highest confidence.
	TierLSP = "lsp"
	// TierAST represents structured AST-based resolution with unambiguous structure.
	TierAST = "ast"
	// TierHeuristic represents heuristic, inferred, or text-matched resolution with uncertainty.
	TierHeuristic = "heuristic"
)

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

// MeetsMinTier is retained for the legacy data-flow request shape, but it
// delegates all ordering to OriginScore. New query APIs should prefer an
// explicit minimum score or an allowed-origin set.
func MeetsMinTier(origin, minimum string) bool {
	if minimum == "" {
		return true
	}
	threshold := minimum
	switch minimum {
	case TierLSP:
		threshold = OriginLSPDispatch
	case TierAST:
		threshold = OriginASTResolved
	case TierHeuristic:
		threshold = OriginSpeculative
	}
	return OriginScore(origin) >= OriginScore(threshold)
}

// OriginToTier maps a fine-grained Origin into the three coarse-grained Tier values.
// The result is derived on demand for display, analytics, and graph filtering.
// Empty or unknown origins are treated as heuristic for backward compatibility.
func OriginToTier(origin string) string {
	switch origin {
	case OriginLSPResolved, OriginLSPDispatch:
		// Precise LSP resolution and interface dispatch both map to the LSP tier.
		return TierLSP
	case OriginASTResolved:
		// Precise AST structural resolution maps to the AST tier.
		return TierAST
	case OriginASTInferred, OriginTextMatched:
		// AST inference and text matching both map to the heuristic tier.
		return TierHeuristic
	}
	// Empty, unknown, or speculative origins all fall back to heuristic.
	return TierHeuristic
}

// OriginForEdgeEvidence classifies edge evidence into an Origin.
// Edge kind and domain-specific evidence are inputs to classification only;
// OriginScore remains the sole Origin-to-confidence mapping.
func OriginForEdgeEvidence(kind EdgeKind, confidence float64, semanticSource string) string {
	// Semantic-source metadata takes priority. If present, classify as LSP-grade.
	if semanticSource != "" {
		// Interface implementation is marked as LSP dispatch.
		if kind == EdgeImplements {
			return OriginLSPDispatch
		}
		// All other semantic-source-backed relationships are marked as precise LSP resolution.
		return OriginLSPResolved
	}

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
