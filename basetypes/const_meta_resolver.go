package basetypes

// MetaBuiltinShadowed records a resolver-proven lexical binding that hides a builtin.
const MetaBuiltinShadowed = "builtin_shadowed"

// Resolver, candidate, cross-repository, and parser-extra metadata keys.
const (
	// DefaultPersistedCandidateLimit is the shared complete-set persistence and projection boundary.
	DefaultPersistedCandidateLimit = 10

	MetaResolverReason           = "resolver_reason"       // Reason why unresolved-target resolution is needed.
	MetaRelationSubtype          = "relation_subtype"      // Relation subtype; example: interface_impl/inferred_method_set.
	MetaArgNames                 = "arg_names"             // Argument name list.
	MetaArgumentName             = "argument_name"         // Explicit keyword name on one argument edge.
	MetaParameterKind            = "parameter_kind"        // Declaration argument binding category.
	MetaParameterSourceName      = "parameter_source_name" // Exact declaration token used in source expressions.
	ParameterReceiver            = "receiver"
	ParameterPositionalOnly      = "positional_only"
	ParameterPositionalOrKeyword = "positional_or_keyword"
	ParameterKeywordOnly         = "keyword_only"
	ParameterVarPositional       = "var_positional"
	ParameterVarKeyword          = "var_keyword"
	ParameterByReference         = "by_reference"
	MetaContractMeta             = "contract_meta"   // Supplemental contract metadata.
	MetaContractOrigin           = "contract_origin" // Contract matching evidence origin; score is derived at query time.

	MetaCandidateCount                     = "candidate_count"                       // Number of candidates actually persisted.
	MetaCandidateSource                    = "candidate_source"                      // Candidate source description.
	MetaCandidateID                        = "candidate_id"                          // Graph node reference inside structured candidate evidence.
	MetaCandidateEvidence                  = "candidate_evidence"                    // Structured resolver candidate evidence.
	MetaResolutionSupports                 = "resolution_supports"                   // Structured evidence retained for a confirmed target.
	MetaCandidateExclusions                = "candidate_exclusions"                  // Explicit candidate conflicts observed during filtering.
	MetaCandidateStatus                    = "candidate_status"                      // Candidate decision status.
	MetaCandidateTotal                     = "candidate_total"                       // Total candidates before the candidate limit is applied.
	MetaCandidateLimit                     = "candidate_limit"                       // Maximum number of candidates that can be persisted.
	MetaCandidateTruncated                 = "candidate_truncated"                   // Whether all candidates were discarded because the limit was exceeded.
	MetaCallablePolicyRejectedReasons      = "callable_policy_rejected_reasons"      // Callable-policy rejection reasons observed during filtering.
	MetaCallablePolicyIndeterminateReasons = "callable_policy_indeterminate_reasons" // Callable-policy uncertainty reasons observed during filtering.
	MetaCallablePolicyRejectedCount        = "callable_policy_rejected_count"        // Number of candidates rejected during filtering.
	MetaCallablePolicyIndeterminateCount   = "callable_policy_indeterminate_count"   // Number of candidates retained with uncertain policy facts.
	MetaCandidate                          = "candidate"                             // Non-authoritative candidate node marker.
	MetaQueryCandidateBranch               = "query_candidate_branch"                // Transient query-only candidate projection.
	MetaQueryCallbackContext               = "query_callback_context"                // Transient callback slot/return binding proof.
	MetaConsumerCount                      = "consumer_count"                        // Consumer count.
	MetaProviderCount                      = "provider_count"                        // Provider count.
	MetaContractType                       = "contract_type"                         // Contract type.
	MetaProvenance                         = "provenance"                            // Generation source description.
	MetaSynthesizedBy                      = "synthesized_by"                        // Component that synthesized the value.
	MetaCanonicalKey                       = "canonical_key"                         // Canonicalized key.
	MetaCallableFallback                   = "callable_fallback"                     // Exact-package callable fallback resolution marker.
	EdgeResolutionSourceExactCatalog       = "exact_catalog"                         // Exact standard-library catalog match.
	EdgeResolutionSourceCallableFallback   = "callable_fallback"                     // Exact-package callable fallback match.
	EdgeResolutionSourceOther              = "other"                                 // Edge not resolved by either catalog mechanism.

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
	// ResolverReasonArgOfCallsite identifies a callsite derived from an argument relation.
	ResolverReasonArgOfCallsite = "arg_of_callsite"
	// ResolverReasonMaterializedTarget identifies a parser-materialized target.
	ResolverReasonMaterializedTarget = "materialized_target"
	// ResolverReasonStructuralTarget identifies a structurally resolved target.
	ResolverReasonStructuralTarget = "structural_target"
	// CandidateSourceSyntheticUnresolved identifies a synthetic unresolved candidate source.
	CandidateSourceSyntheticUnresolved = "synthetic_unresolved"

	// CandidateStatusActive indicates a persisted non-empty call-target candidate set.
	CandidateStatusActive = "active"
	// CandidateStatusConflict indicates that new evidence was disjoint from the persisted candidates.
	CandidateStatusConflict = "conflict"
	// CandidateStatusTruncated indicates that candidates exceeded the configured persistence boundary.
	CandidateStatusTruncated = "truncated"
	// CandidateStatusUnresolved indicates that no call-target candidate was admitted.
	CandidateStatusUnresolved = "unresolved"
	// CandidateExclusionArityConflict identifies an explicit call/declaration arity mismatch.
	CandidateExclusionArityConflict         = "arity_conflict"
	CandidateExclusionPackagePathConflict   = "package_path_conflict"
	CandidateExclusionUnitIdentityConflict  = "unit_identity_conflict"
	CandidateExclusionReceiverTypeConflict  = "receiver_type_conflict"
	CandidateExclusionNameConflict          = "name_conflict"
	CandidateExclusionArgumentTypeConflict  = "argument_type_conflict"
	CandidateExclusionScopeConflict         = "scope_conflict"
	CandidateExclusionVisibilityConflict    = "visibility_conflict"
	CandidateExclusionBuildIdentityConflict = "build_identity_conflict"
	CandidateExclusionAccessScopeConflict   = "access_scope_conflict"
	CandidateExclusionLanguageConflict      = "language_conflict"
	CandidateExclusionRelationKindConflict  = "relation_kind_conflict"
	// CandidateMatchMethodNameArity identifies method-name and arity candidate matching.
	CandidateMatchMethodNameArity = "method_name_arity"
	// CandidateMatchMethodNameArityArgTypes adds compatible argument-type evidence.
	CandidateMatchMethodNameArityArgTypes = "method_name_arity_arg_types"
	// CandidateMatchFunctionNameArity identifies fallback function-name and arity matching.
	CandidateMatchFunctionNameArity = "function_name_arity"
	// CandidateMatchCodeUnit identifies candidates found in the caller's code unit.
	CandidateMatchCodeUnit = "code_unit"
	// CandidateMatchName identifies candidates found by global name lookup.
	CandidateMatchName = "name"
	// CandidateMatchImportPath identifies an exact import-path match.
	CandidateMatchImportPath = "import_path"
	// CandidateMatchImportPathOrBasename identifies import-path or basename evidence.
	CandidateMatchImportPathOrBasename = "import_path_or_basename"
	// CandidateMatchReachablePath identifies a reachable import-path match.
	CandidateMatchReachablePath = "reachable_path"
	// CandidateMatchRepository identifies a same-repository match.
	CandidateMatchRepository = "repository"
	// CandidateMatchWorkspace identifies a same-workspace match.
	CandidateMatchWorkspace = "workspace"
	// CandidateMatchNameOrPath identifies combined name-or-path evidence.
	CandidateMatchNameOrPath = "name_or_path"
	// CandidateMatchReceiverType identifies exact receiver-type evidence.
	CandidateMatchReceiverType = "receiver_type"
	// CandidateMatchDynamicDispatch identifies dynamic-dispatch evidence.
	CandidateMatchDynamicDispatch = "dynamic_dispatch"
	// CandidateMatchModuleIdentity identifies exact module identity candidates.
	CandidateMatchModuleIdentity = "module_identity"
	// CandidateMatchMethodSet identifies candidates admitted by receiver method-set facts.
	CandidateMatchMethodSet = "method_set"
	// CandidateMatchFinalGuard identifies final target validation evidence.
	CandidateMatchFinalGuard = "final_guard"
	// ResolverReasonAPIMethodNameArity identifies API candidates admitted by method name and arity.
	ResolverReasonAPIMethodNameArity = "resolve_api_method_name_arity"
	// ResolverReasonAPIMethodNameArityArgTypes adds compatible argument-type evidence.
	ResolverReasonAPIMethodNameArityArgTypes = "resolve_api_method_name_arity_arg_types"
	// ResolverReasonAPIFunctionNameArity identifies candidate-only catalog function matching.
	ResolverReasonAPIFunctionNameArity = "resolve_api_function_name_arity"
	// ResolverReasonByNameCodeUnitAmbiguous indicates that code-unit lookup found multiple candidates.
	ResolverReasonByNameCodeUnitAmbiguous = "resolve_by_name_code_unit_ambiguous"
	// ResolverReasonByNameRequiresCodeUnit indicates that global name evidence lacks a code-unit match.
	ResolverReasonByNameRequiresCodeUnit = "resolve_by_name_requires_code_unit"
	// ResolverReasonImportAliasWeakPath indicates weak import-path alias evidence.
	ResolverReasonImportAliasWeakPath = "resolve_import_alias_weak_path"
	// ResolverReasonImportedExternalUnresolved indicates an unresolved external import target.
	ResolverReasonImportedExternalUnresolved = "resolve_imported_external_unresolved"
	// ResolverReasonImportedCallReachablePath indicates reachable-path import resolution.
	ResolverReasonImportedCallReachablePath = "resolve_imported_call_reachable_path"
	// ResolverReasonImportedCallRepoFallback indicates same-repository fallback resolution.
	ResolverReasonImportedCallRepoFallback = "resolve_imported_call_repo_fallback"
	// ResolverReasonImportedCallWorkspace indicates same-workspace resolution.
	ResolverReasonImportedCallWorkspace = "resolve_imported_call_workspace"
	// ResolverReasonImportedCallWorkspaceFallback indicates workspace fallback resolution.
	ResolverReasonImportedCallWorkspaceFallback = "resolve_imported_call_workspace_fallback"
	// ResolverReasonImportedCallFallback indicates non-authoritative imported-call fallback.
	ResolverReasonImportedCallFallback = "resolve_imported_call_fallback"
	// ResolverReasonInterfaceReceiver indicates interface receiver evidence.
	ResolverReasonInterfaceReceiver = "interface_receiver"
	// ResolverReasonTypedReceiver indicates explicitly typed receiver evidence.
	ResolverReasonTypedReceiver = "typed_receiver"
	// ResolverReasonImplicitReceiver indicates implicit receiver evidence.
	ResolverReasonImplicitReceiver = "implicit_receiver"
	// ResolverReasonTypeRelation indicates type-relation evidence.
	ResolverReasonTypeRelation = "type_relation"
	// ResolverReasonImportAlias indicates import-alias resolution.
	ResolverReasonImportAlias = "import_alias"
	// ResolverReasonResolvedTarget indicates validation of an already resolved target.
	ResolverReasonResolvedTarget = "resolved_target"
	// ResolverReasonCandidateTargetRejected indicates final candidate rejection.
	ResolverReasonCandidateTargetRejected = "candidate_target_rejected"
	// RelationSubtypeInterfaceImpl indicates an explicit interface implementation relation.
	RelationSubtypeInterfaceImpl = "interface_impl"
	// RelationSubtypeInferredMethodSet indicates an interface implementation inferred from a method set.
	RelationSubtypeInferredMethodSet = "inferred_method_set"
)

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
