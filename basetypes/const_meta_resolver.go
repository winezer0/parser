package basetypes

// Resolver, candidate, cross-repository, and parser-extra metadata keys.
const (
	MetaResolverScope   = "resolver_scope"   // Scope where unresolved-target resolution should occur.
	MetaResolverReason  = "resolver_reason"  // Reason why unresolved-target resolution is needed.
	MetaRelationSubtype = "relation_subtype" // Relation subtype; example: interface_impl/inferred_method_set.
	MetaArgNames        = "arg_names"        // Argument name list.
	MetaContractMeta    = "contract_meta"    // Supplemental contract metadata.

	MetaCrossRepo       = "cross_repo"       // Cross-repository marker.
	MetaCandidateCount  = "candidate_count"  // Candidate count.
	MetaCandidateIDs    = "candidate_ids"    // Candidate node ID list.
	MetaCandidateSource = "candidate_source" // Candidate source description.
	MetaConsumerCount   = "consumer_count"   // Consumer count.
	MetaProviderCount   = "provider_count"   // Provider count.
	MetaContractType    = "contract_type"    // Contract type.
	MetaProvenance      = "provenance"       // Generation source description.
	MetaSynthesizedBy   = "synthesized_by"   // Component that synthesized the value.
	MetaRepos           = "repos"            // Related repository list.
	MetaCanonicalKey    = "canonical_key"    // Canonicalized key.

	// Resolver scope and reason value constants.
	// ResolverScopeCodeIndex indicates unresolved targets are handled by codeindex/resolver.
	ResolverScopeCodeIndex = "codeindex"
	// ResolverScopeBuiltin indicates the endpoint is already recognized by the parser as a built-in or standard-library entity and should not enter the cross-file resolver.
	ResolverScopeBuiltin = "builtin"
	// ResolverReasonCrossFileOrDynamic indicates the parser cannot determine a cross-file or dynamic target.
	ResolverReasonCrossFileOrDynamic = "cross_file_or_dynamic"
	// ResolverReasonAmbiguousFallback indicates the resolver selected a fallback target from multiple downgraded candidates.
	ResolverReasonAmbiguousFallback = "ambiguous_fallback"
	// ResolverReasonLocalMiss indicates a local-looking target could not be matched to a workspace node.
	ResolverReasonLocalMiss = "local_miss"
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
