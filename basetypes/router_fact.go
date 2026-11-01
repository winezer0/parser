package basetypes

// Router operation constants describe single-file routing facts emitted by language parsers.
const (
	RouterOperationCreate = "create"
	RouterOperationRoute  = "route"
	RouterOperationGroup  = "group"
	RouterOperationMount  = "mount"
	RouterOperationUse    = "use"
	RouterOperationGlobal = "global"
	RouterOperationWith   = "with"
	RouterOperationExport = "export"
)

// Router resolution state constants distinguish proven facts from unresolved expressions.
const (
	RouterResolutionResolved  = "resolved"
	RouterResolutionCandidate = "candidate"
	RouterResolutionDynamic   = "dynamic"
)

// Router diagnostic constants explain why a routing fact could not become a definite contract binding.
const (
	RouterDiagnosticUnresolvedHandler  = "unresolved_handler"
	RouterDiagnosticAmbiguousHandler   = "ambiguous_handler"
	RouterDiagnosticMetadataConflict   = "route_metadata_conflict"
	RouterDiagnosticDynamicPath        = "dynamic_path"
	RouterDiagnosticUnresolvedRouter   = "unresolved_router"
	RouterDiagnosticContextCycle       = "router_context_cycle"
	RouterDiagnosticContextTruncated   = "router_context_truncated"
	RouterDiagnosticExternalMount      = "external_mount"
	RouterDiagnosticGlobalScopeUnknown = "global_registration_scope_unknown"
)

// Router fact metadata keys are shared by parsers, synthesis, and resolver stages.
const (
	MetaRouterOperation       = "router_operation"
	MetaRouterSymbol          = "router_symbol"
	MetaRouterParent          = "router_parent"
	MetaRouterScopeID         = "router_scope_id"
	MetaRouterFrameworkProof  = "router_framework_evidence"
	MetaRouterRawPath         = "router_raw_path"
	MetaRouterResolutionState = "router_resolution_state"
	MetaRouteMiddlewares      = "route_middlewares"
	MetaRouterDiagnostics     = "router_diagnostics"
	MetaRouterSourceMetadata  = "router_source_metadata"
	MetaRouterCandidateIDs    = "router_candidate_ids"
)

// RouterFact is the language-neutral single-file routing fact contract.
type RouterFact struct {
	Framework       string             `json:"framework,omitempty"`
	FrameworkProof  string             `json:"framework_evidence,omitempty"`
	RouterSymbol    string             `json:"router_symbol,omitempty"`
	ParentRouter    string             `json:"parent_router,omitempty"`
	ScopeID         string             `json:"scope_id,omitempty"`
	Operation       string             `json:"operation,omitempty"`
	Method          string             `json:"method,omitempty"`
	RawPath         string             `json:"raw_path,omitempty"`
	NormalizedPath  string             `json:"normalized_path,omitempty"`
	Handlers        []string           `json:"handler_candidates,omitempty"`
	Middlewares     []string           `json:"middleware_candidates,omitempty"`
	Participants    []RouteParticipant `json:"participants,omitempty"`
	Line            int                `json:"line,omitempty"`
	Origin          string             `json:"origin,omitempty"`
	ResolutionState string             `json:"resolution_state,omitempty"`
}

// Meta returns the canonical Node.Meta representation of a router fact.
func (f RouterFact) Meta() map[string]any {
	meta := map[string]any{
		MetaEventKind:             EventKindRouterFact,
		MetaFramework:             f.Framework,
		MetaRouterFrameworkProof:  f.FrameworkProof,
		MetaRouterSymbol:          f.RouterSymbol,
		MetaRouterParent:          f.ParentRouter,
		MetaRouterScopeID:         f.ScopeID,
		MetaRouterOperation:       f.Operation,
		MetaRouterRawPath:         f.RawPath,
		MetaPath:                  f.NormalizedPath,
		MetaHTTPMethod:            f.Method,
		MetaRouteHandlers:         f.Handlers,
		MetaRouteMiddlewares:      f.Middlewares,
		MetaRouterResolutionState: f.ResolutionState,
		MetaOrigin:                f.Origin,
	}
	if len(f.Participants) > 0 {
		meta[MetaRouteParticipants] = f.Participants
		meta[MetaRouteParticipantState] = RouteParticipantStatePartial
	}
	if f.ResolutionState == RouterResolutionDynamic {
		meta[MetaRouterDiagnostics] = []string{RouterDiagnosticDynamicPath}
	}
	return meta
}
