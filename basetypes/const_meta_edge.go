package basetypes

// Edge and relation semantics metadata keys.
// These describe how an edge was produced, its confidence, execution mode, and behavioral context.
const (
	MetaSemanticSource  = "semantic_source"  // Canonical provider identifier for semantic provenance; it is not a confidence signal.
	MetaSemanticSources = "semantic_sources" // Sorted provider identifiers when multiple providers support one logical edge.
	// Allowed constants for MetaRefContext are defined in basetypes/const_edge_ref_context.go.
	MetaRefContext = "ref_context" // Manually assigned reference context with higher priority than auto inference; example: parameter_type.
	// Allowed constants for MetaReturnUsage are defined in basetypes/const_return_usage.go.
	MetaReturnUsage = "return_usage" // Stores the usage scenario of a function return value; example: discarded/assigned.
	MetaOrigin      = "origin"       // Source marker.
	MetaDispatch    = "dispatch"     // Dispatch type such as static or subclass.
	MetaBinding     = "binding"      // Dependency injection binding type such as gorm, annotation, or decorator.

	// Execution mode and call behavior.
	MetaMode              = "mode"               // Async or sync execution mode of the relation; values: sync/async/goroutine.
	MetaIsStaticAccess    = "is_static_access"   // Whether the edge targets static member access.
	MetaReceiverType      = "receiver_type"      // Receiver type name matched by the edge.
	MetaReceiverEvidence  = "receiver_evidence"  // Canonical receiver evidence: explicit/typed/none.
	MetaReceiverMayVary   = "receiver_may_vary"  // Prior writes prevent a unique receiver type at this call site.
	MetaCallReceiverMode  = "call_receiver_mode" // Proven convention for the receiver at one invocation.
	CallReceiverBound     = "bound_receiver"
	CallReceiverExplicit  = "explicit_receiver"
	CallReceiverNone      = "no_receiver"
	CallReceiverClass     = "class_receiver"
	MetaReceiverBinding   = "receiver_binding"    // Declaration descriptor convention, separate from invocation syntax.
	MetaReceiverPath      = "receiver_path"       // Full receiver selector expression before the called member.
	MetaReceiverCallSite  = "receiver_call_site"  // Exact invocation supplying a chained receiver.
	MetaReceiverFieldPath = "receiver_field_path" // Field members between the invocation result and access.
	MetaDynamicMechanism  = "dyn_mechanism"       // Dynamic dispatch mechanism.
	MetaDynamicExpression = "dyn_expression"      // Bounded source expression for the dynamic call.
	MetaDynamicKeyKind    = "dyn_key_kind"        // Literal, constant, or unknown dynamic key.
	MetaCalleeTarget      = "callee_target"       // Symbol name or path of the callee target, used for data-flow tracing.
	MetaCallerCallable    = "caller_callable"     // Canonical callable that owns the invocation occurrence.
	MetaCallSiteID        = "call_site_id"        // Canonical identity shared by call, argument, and result facts for one invocation.
	MetaOccurrenceID      = "occurrence_id"       // Canonical AST occurrence identity for the invocation.
	MetaOccurrenceOrdinal = "occurrence_ordinal"  // Zero-based ordinal when a source span contains repeated equivalent occurrences.
	MetaReturnPosition    = "return_position"     // Positional index of a return value in the call result (int).
	MetaChainType         = "chain_type"          // Type propagation path for chained calls.
	MetaExternalCall      = "external_call"       // External call marker.
	MetaReturnsToCall     = "returns_to_call"     // Marker that a return value flows to a call result.
	MetaSynthetic         = "synthetic"           // Synthetic node or edge marker.
	MetaSemanticType      = "semantic_type"       // Semantic type string.

	// Position and provenance.
	MetaLine             = "line"              // Source line number metadata.
	MetaCallLine         = "call_line"         // Source line number of the call site.
	MetaSide             = "side"              // Relation side marker.
	MetaFactOrigin       = "fact_origin"       // Query evidence origin: base_facts or enriched_facts.
	MetaAnalysisRevision = "analysis_revision" // Query analysis revision attached to enriched evidence.
	MetaMemoryLocation   = "memory_location"   // Stable allocation or storage identity for bound reads/writes.
	MetaFieldPath        = "field_path"        // Stable field identity for bound member access.
	MetaContainerKey     = "container_key"     // Stable key/index identity for bound container access.
)

// Canonical receiver evidence values. Only explicit and typed enable exact matching.
const (
	ReceiverEvidenceExplicit = "explicit"
	ReceiverTypeWildcard     = "*"
	ReceiverEvidenceTyped    = "typed"
	ReceiverEvidenceNone     = "none"
)

// Edge mode and dispatch value constants.
const (
	// MetaModeGoroutine indicates that the relation executes asynchronously as a goroutine.
	MetaModeGoroutine = "goroutine"
	MetaModeSync      = "sync"
	// MetaDispatchStatic indicates static dispatch.
	MetaDispatchStatic = "static"
)
