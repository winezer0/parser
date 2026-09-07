package basetypes

// Resolver, candidate, cross-repository, and parser-extra metadata keys.
const (
	MetaResolverReason  = "resolver_reason"  // Reason why unresolved-target resolution is needed.
	MetaRelationSubtype = "relation_subtype" // Relation subtype; example: interface_impl/inferred_method_set.
	MetaArgNames        = "arg_names"        // Argument name list.
	MetaContractMeta    = "contract_meta"    // Supplemental contract metadata.
	MetaContractOrigin  = "contract_origin"  // Contract matching evidence origin; score is derived at query time.

	MetaCandidateCount       = "candidate_count"        // Number of candidates actually persisted.
	MetaCandidateIDs         = "candidate_ids"          // Candidate node ID list.
	MetaCandidateSource      = "candidate_source"       // Candidate source description.
	MetaCandidateEvidence    = "candidate_evidence"     // Structured resolver candidate evidence.
	MetaCandidateStatus      = "candidate_status"       // Candidate decision status.
	MetaCandidateTotal       = "candidate_total"        // Total candidates before the candidate limit is applied.
	MetaCandidateLimit       = "candidate_limit"        // Maximum number of candidates that can be persisted.
	MetaCandidateTruncated   = "candidate_truncated"    // Whether all candidates were discarded because the limit was exceeded.
	MetaCandidate            = "candidate"              // Non-authoritative candidate node marker.
	MetaQueryCandidateBranch = "query_candidate_branch" // Transient query-only candidate projection.
	MetaConsumerCount        = "consumer_count"         // Consumer count.
	MetaProviderCount        = "provider_count"         // Provider count.
	MetaContractType         = "contract_type"          // Contract type.
	MetaProvenance           = "provenance"             // Generation source description.
	MetaSynthesizedBy        = "synthesized_by"         // Component that synthesized the value.
	MetaCanonicalKey         = "canonical_key"          // Canonicalized key.

	// Resolver scope and reason value constants.
	// ResolverReasonCrossFileOrDynamic indicates the parser cannot determine a cross-file or dynamic target.
	ResolverReasonCrossFileOrDynamic = "cross_file_or_dynamic"
	// ResolverReasonAmbiguousFallback indicates multiple candidates prevented an authoritative target.
	ResolverReasonAmbiguousFallback = "ambiguous_candidates"
	// ResolverReasonLocalMiss indicates a local-looking target could not be matched to a workspace node.
	ResolverReasonLocalMiss = "local_miss"
	// ResolverReasonUnresolvedTarget indicates that relation structure is known but its target is unresolved.
	ResolverReasonUnresolvedTarget = "unresolved_target"
	// ResolverReasonSpeculativeDispatch indicates a dynamic dispatch candidate synthesized by the resolver.
	ResolverReasonSpeculativeDispatch = "speculative_dispatch"
	// ResolverReasonCandidateLimitExceeded indicates that possible candidates exceeded the persistence limit.
	ResolverReasonCandidateLimitExceeded = "candidate_limit_exceeded"

	// CandidateStatusActive indicates a persisted non-empty call-target candidate set.
	CandidateStatusActive = "active"
	// CandidateStatusConflict indicates that new evidence was disjoint from the persisted candidates.
	CandidateStatusConflict = "conflict"
	// CandidateStatusTruncated indicates that candidates exceeded the configured persistence boundary.
	CandidateStatusTruncated = "truncated"
	// CandidateStatusUnresolved indicates that no call-target candidate was admitted.
	CandidateStatusUnresolved = "unresolved"
	// CandidateMatchMethodNameArity identifies method-name and arity candidate matching.
	CandidateMatchMethodNameArity = "method_name_arity"
	// CandidateMatchMethodNameArityArgTypes adds compatible argument-type evidence.
	CandidateMatchMethodNameArityArgTypes = "method_name_arity_arg_types"
	// CandidateMatchFunctionNameArity identifies fallback function-name and arity matching.
	CandidateMatchFunctionNameArity = "function_name_arity"
	// ResolverReasonAPIMethodNameArity identifies API candidates admitted by method name and arity.
	ResolverReasonAPIMethodNameArity = "resolve_api_method_name_arity"
	// ResolverReasonAPIMethodNameArityArgTypes adds compatible argument-type evidence.
	ResolverReasonAPIMethodNameArityArgTypes = "resolve_api_method_name_arity_arg_types"
	// ResolverReasonAPIFunctionNameArity identifies candidate-only catalog function matching.
	ResolverReasonAPIFunctionNameArity = "resolve_api_function_name_arity"
	// RelationSubtypeInterfaceImpl indicates an explicit interface implementation relation.
	RelationSubtypeInterfaceImpl = "interface_impl"
	// RelationSubtypeInferredMethodSet indicates an interface implementation inferred from a method set.
	RelationSubtypeInferredMethodSet = "inferred_method_set"
)

// CandidateEvidence describes one non-authoritative resolver candidate.
type CandidateEvidence struct {
	CandidateID  string `json:"candidate_id"`
	Rank         int    `json:"rank,omitempty"`
	MatchType    string `json:"match_type"`
	Reason       string `json:"reason"`
	ImportPath   string `json:"import_path,omitempty"`
	ImportedName string `json:"imported_name,omitempty"`
}

// Parser-extra metadata keys used by specific language extractors.
const (
	// MetaScopeClass marks the Java class scope name.
	MetaScopeClass = "scope_class"
	// MetaScopeIface marks the Java interface scope name.
	MetaScopeIface = "scope_iface"
	// MetaIsAbstract marks an abstract type or abstract member.
	MetaIsAbstract = "is_abstract"
	// MetaCrossLanguage marks a cross-language semantic edge.
	MetaCrossLanguage = "cross_language"
	// MetaTemporalNameParam marks the source of a Temporal name parameter.
	MetaTemporalNameParam = "temporal_name_param"
	// MetaController marks the framework route controller name.
	MetaController = "controller"
	// MetaAction marks the framework route action name.
	MetaAction = "action"
	// MetaWrapper marks a wrapper function or inline wrapper source.
	MetaWrapper = "wrapper"
	// MetaFilePattern marks the file path pattern source.
	MetaFilePattern = "file_pattern"
	// MetaRouteType marks the route source type.
	MetaRouteType = "route_type"
	// MetaContractNodeID marks the actual graph node ID for a contract fact.
	MetaContractNodeID = "contract_node_id"
	// MetaDerivedFrom marks the source relation used to derive a graph relation.
	MetaDerivedFrom = "derived_from"
	// MetaMapping marks the framework mapping type.
	MetaMapping = "mapping"
	// MetaInjection marks the dependency injection form.
	MetaInjection = "injection"
	// MetaDispatchMacro marks the framework dispatch macro.
	MetaDispatchMacro = "dispatch_macro"
	// MetaLaravelMiddleware marks the Laravel middleware class name.
	MetaLaravelMiddleware = "laravel_middleware"
	// MetaDynReceiver marks a dynamic access receiver.
	MetaDynReceiver = "dyn_receiver"
)
