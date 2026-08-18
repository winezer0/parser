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
// Use MeetsMinTier and OriginRank for all ordering and threshold checks.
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

// OriginRank converts a resolution-origin string into a numeric rank for confidence comparison, sorting, and filtering.
// Higher numbers mean higher confidence and precision. Empty or unknown origins return 0.
// Unknown origins are treated conservatively for backward compatibility.
func OriginRank(origin string) int {
	switch origin {
	case OriginLSPResolved:
		// Precise LSP resolution with the highest confidence.
		return 6
	case OriginLSPDispatch:
		// LSP-backed interface or semantic dispatch resolution.
		return 5
	case OriginASTResolved:
		// Precise AST-structured resolution.
		return 4
	case OriginASTInferred:
		// AST-based inferred resolution.
		return 3
	case OriginTextMatched:
		// Name-only text matching.
		return 2
	case OriginSpeculative:
		// Speculative or dynamic-call inference with the lowest non-zero confidence.
		return 1
	}
	// Empty or unknown resolution origins rank as 0.
	return 0
}

// EdgeTierScore converts an edge Origin into a 0..1 confidence weight.
// If Origin is missing, it falls back to edge-kind-specific defaults.
// This provides one shared scoring entry point for data-flow, call-chain,
// and trace-confidence ordering across features such as flow_between,
// taint_paths, and trace_path.
func EdgeTierScore(origin string, kind EdgeKind) float64 {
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
	}

	// Without an explicit origin, fall back to edge-kind defaults.
	// Intra-function data-flow edges are usually more reliable;
	// argument and return edges cross call boundaries and start lower
	// until later resolution raises them.
	switch kind {
	case EdgeValueFlow:
		// Intra-procedural data-flow relationship.
		return 0.85
	case EdgeArgOf, EdgeReturnsTo:
		// Function argument and return-value linkage.
		return 0.7
	}
	// All remaining unknown kinds use a neutral default.
	return 0.5
}

// MeetsMinTier checks whether a resolution origin satisfies a minimum confidence threshold.
// Rules:
// 1. If minTier is empty, no filtering is applied.
// 2. If minTier is present, compare the numeric ranks and accept origins that meet or exceed it.
// 3. If origin is empty while a minimum threshold is required, it does not pass.
// For older data, populate origin first with OriginTierByEdge before validating.
func MeetsMinTier(origin, minTier string) bool {
	if minTier == "" {
		// No minimum threshold; allow everything.
		return true
	}
	// Compare numeric ranks: current origin rank must be >= required minimum rank.
	return OriginRank(origin) >= OriginRank(minTier)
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

// OriginTierByEdge assigns a default Origin to edges that do not already carry one.
// It exists for legacy data, partially upgraded sources, and older indexes.
// The decision combines edge kind, confidence score, and semantic-source metadata.
// This function never returns an empty result so every edge receives a valid origin level.
func OriginTierByEdge(kind EdgeKind, confidence float64, semanticSource string) string {
	// Semantic-source metadata takes priority. If present, classify as LSP-grade.
	if semanticSource != "" {
		// Interface implementation and overrides are marked as LSP dispatch.
		if kind == EdgeImplements || kind == EdgeOverrides {
			return OriginLSPDispatch
		}
		// All other semantic-source-backed relationships are marked as precise LSP resolution.
		return OriginLSPResolved
	}

	// First class: pure structured-syntax relationships extracted directly by parsers.
	// These are unambiguous and therefore default to precise AST resolution.
	switch kind {
	case EdgeDefines, EdgeImports, EdgeContains, EdgeExtends, EdgeMemberOf,
		EdgeImplements, EdgeProvides, EdgeConsumes, EdgeMatches, EdgeBridges,
		// Coverage structural edges:
		// the extractor emits an explicit source-to-target binding for each edge,
		// so they share the post-AST structural layer.
		EdgeParamOf, EdgeAliases, EdgeComposes, EdgeOverrides, EdgeLicensedAs,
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
		EdgeReadsEnv, EdgeAccessesField,
		// Cross-repository type hierarchy relationships, excluding cross-repo calls.
		// These parallel normal implementation and inheritance structure, so they also use precise AST resolution.
		EdgeCrossRepoImplements, EdgeCrossRepoExtends:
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
