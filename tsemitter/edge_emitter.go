package tsemitter

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
	sitter "github.com/winezer0/parser/tsitter"
)

// Edge constructs an edge of any kind but does not append it to the result set.
// spec describes the edge fact, and the returned edge includes the applied parser context.
func (e *NodeEmitter) Edge(spec EdgeSpec) *basetypes.Edge {
	spec.To = e.prepareTargetIdentity(spec.To, e.Language)
	origin := basetypes.OriginASTResolved
	meta := map[string]any(nil)
	if !spec.To.IsResolved {
		origin = basetypes.OriginASTInferredFallback
		meta = map[string]any{
			basetypes.MetaSynthetic:      true,
			basetypes.MetaResolverReason: basetypes.ResolverReasonUnresolvedTarget,
		}
	}
	if len(spec.Meta) > 0 {
		if meta == nil {
			meta = make(map[string]any, len(spec.Meta))
		}
		for key, value := range spec.Meta {
			meta[key] = value
		}
	}
	sourceFile := e.FilePath
	if spec.SourceFile != "" {
		sourceFile = basetypes.NormalizePhysicalPath(spec.SourceFile)
	}
	sourceCol := spec.SourceCol
	line := spec.Line
	if spec.SourceNode != nil {
		line = int(spec.SourceNode.StartPoint().Row) + 1
		sourceCol = basetypes.SourceColumnFromTreeSitterColumn(spec.SourceNode.StartPoint().Column)
	} else if sourceCol == 0 && (spec.Kind == basetypes.EdgeDefines || spec.Kind == basetypes.EdgeContains) && spec.To.FilePath == sourceFile && spec.To.StartLine == line {
		// Definition and containment relations may use the target declaration anchor.
		// Execution, access and data-flow relations require an independent occurrence.
		sourceCol = spec.To.StartCol
	}
	edge := &basetypes.Edge{
		From:               spec.From,
		Kind:               spec.Kind,
		TargetModuleClass:  spec.Classification.ModuleClass,
		ResolutionState:    spec.Classification.State,
		TargetRelation:     spec.Classification.Relation,
		ResolutionEvidence: spec.Classification.Evidence,
		CallBoundaryKind:   spec.Classification.Boundary,
		SourceFile:         sourceFile,
		Line:               line,
		SourceCol:          sourceCol,
		ArgCount:           spec.ArgCount,
		Origin:             origin,
		CrossRepo:          spec.CrossRepo,
		Alias:              spec.Alias,
		Meta:               meta,
	}
	edge.SetTarget(spec.To)
	spec.To.ID = edge.To
	e.Result.RememberVirtualEndpoint(spec.To)
	e.Result.AttachUnresolvedSource(edge)
	if spec.Origin != "" {
		edge.Origin = spec.Origin
	}
	if edge.ArgCount == nil {
		edge.ArgCount = spec.To.ArgCount
	}
	edge.Vias = append([]string(nil), spec.Vias...)
	if edge.Kind == basetypes.EdgeCalls && callsyntax.CallResultAwaited(spec.SourceNode) {
		if edge.Meta == nil {
			edge.Meta = make(map[string]any)
		}
		edge.Meta[basetypes.MetaCallResultAwaited] = true
	}
	applyCallSourceSpan(edge, spec.SourceNode)
	basetypes.ApplyParserContextToEdge(edge, e.context)
	basetypes.EnsureCallSiteIdentity(edge)
	edge.Origin = basetypes.ReturnBindingOrigin(edge, func(id string) bool {
		return e.Result.EndpointIdentity(id).IsResolved
	})
	return edge
}

// InvocationIdentity returns the same callsite and exact occurrence identity
// used by an emitted call edge. Call facts use it before materialization so
// argument and return bindings retain identity even when same-name calls share
// a source start position.
func (e *NodeEmitter) InvocationIdentity(caller string, callee basetypes.ToNode, callNode *sitter.Node) (string, string) {
	if e == nil || callNode == nil {
		return "", ""
	}
	line := basetypes.SourceLineFromTreeSitterRow(callNode.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(callNode.StartPoint().Column)
	call := e.Edge(EdgeSpec{From: caller, To: callee, Kind: basetypes.EdgeCalls, SourceNode: callNode, Line: line, SourceCol: column})
	if call == nil || call.Meta == nil {
		return "", ""
	}
	siteID, _ := call.Meta[basetypes.MetaCallSiteID].(string)
	occurrenceID, _ := call.Meta[basetypes.MetaOccurrenceID].(string)
	return siteID, occurrenceID
}

// NormalizeInvocationBindingOccurrences aligns argument and return bindings with
// exact call occurrences after all parser stages have emitted their call edges.
// Bindings can be emitted before their calls, so matching only in Edge misses
// valid identities; this pass repairs only unambiguous target matches.
func (e *NodeEmitter) NormalizeInvocationBindingOccurrences() {
	if e == nil || e.Result == nil {
		return
	}
	callsBySite := make(map[invocationBindingSite][]*basetypes.Edge)
	for _, call := range e.Result.Edges {
		if call == nil || call.Kind != basetypes.EdgeCalls {
			continue
		}
		siteID, _ := call.Meta[basetypes.MetaCallSiteID].(string)
		if siteID == "" {
			continue
		}
		key := invocationBindingSite{caller: call.From, sourceFile: call.SourceFile, line: call.Line, sourceCol: call.SourceCol, siteID: siteID}
		callsBySite[key] = append(callsBySite[key], call)
	}

	for _, edge := range e.Result.Edges {
		if edge == nil || (edge.Kind != basetypes.EdgeArgOf && edge.Kind != basetypes.EdgeReturnsTo) {
			continue
		}
		siteID, _ := edge.Meta[basetypes.MetaCallSiteID].(string)
		caller, _ := edge.Meta[basetypes.MetaCallerCallable].(string)
		occurrence, _ := edge.Meta[basetypes.MetaOccurrenceID].(string)
		if siteID == "" || caller == "" || occurrence != siteID+"\x00occurrence:0" {
			continue
		}
		key := invocationBindingSite{caller: caller, sourceFile: edge.SourceFile, line: edge.Line, sourceCol: edge.SourceCol, siteID: siteID}
		targets := invocationBindingTargets(edge, caller)
		selected, ordinal := "", 0
		for _, call := range callsBySite[key] {
			if !e.callMatchesBindingTarget(call, targets) {
				continue
			}
			candidate, _ := call.Meta[basetypes.MetaOccurrenceID].(string)
			if candidate == "" || candidate == siteID+"\x00occurrence:0" {
				continue
			}
			if selected != "" && selected != candidate {
				selected = ""
				break
			}
			selected = candidate
			ordinal, _ = call.Meta[basetypes.MetaOccurrenceOrdinal].(int)
		}
		if selected != "" {
			edge.Meta[basetypes.MetaOccurrenceID] = selected
			edge.Meta[basetypes.MetaOccurrenceOrdinal] = ordinal
		}
	}
}

type invocationBindingSite struct {
	caller     string
	sourceFile string
	line       int
	sourceCol  int
	siteID     string
}

// invocationBindingTargets retains both explicit callee metadata and the
// callable endpoint; some extractors encode those identities at different precision.
func invocationBindingTargets(edge *basetypes.Edge, caller string) []string {
	if edge == nil {
		return nil
	}
	targets := make([]string, 0, 2)
	if target, _ := edge.Meta[basetypes.MetaCalleeTarget].(string); target != "" {
		targets = append(targets, target)
	}
	if edge.Kind == basetypes.EdgeArgOf && edge.To != "" {
		targets = append(targets, edge.To)
	}
	if edge.Kind == basetypes.EdgeReturnsTo && edge.From != "" && edge.From != caller {
		targets = append(targets, edge.From)
	}
	return targets
}

// callMatchesBindingTarget selects a call only when its identity or its structured target agrees.
func (e *NodeEmitter) callMatchesBindingTarget(call *basetypes.Edge, targets []string) bool {
	for _, id := range targets {
		if id == call.To {
			return true
		}
	}
	callTarget := e.Result.EdgeTargetIdentity(call)
	for _, id := range targets {
		target := e.Result.EndpointIdentity(id)
		if target.MatchesResolvedCallTarget(callTarget) || callTarget.MatchesResolvedCallTarget(target) ||
			sameUnresolvedInvocationTarget(target, callTarget) {
			return true
		}
	}
	return false
}

// sameUnresolvedInvocationTarget correlates two parser placeholders for the
// same callable at one already-matched callsite. It is intentionally limited
// to identities with the same kind and symbol and no conflicting known scope.
func sameUnresolvedInvocationTarget(left, right basetypes.ToNode) bool {
	if left.ID == "" || left.IsResolved {
		return false
	}
	if left.NodeKind == "" || !compatibleInvocationCallableKind(left.NodeKind, right.NodeKind) || left.SymbolName() == "" || left.SymbolName() != right.SymbolName() {
		return false
	}
	return compatibleInvocationField(left.PkgName, right.PkgName) &&
		compatibleInvocationField(left.Language, right.Language) &&
		compatibleInvocationField(left.TypeName, right.TypeName) &&
		compatibleInvocationField(left.ScopeID, right.ScopeID)
}

func compatibleInvocationCallableKind(left, right basetypes.NodeKind) bool {
	if left == right {
		return true
	}
	return left == basetypes.KindFunction && right == basetypes.KindMethod ||
		left == basetypes.KindMethod && right == basetypes.KindFunction
}

func compatibleInvocationField(left, right string) bool {
	return left == "" || right == "" || left == "*" || right == "*" || left == right
}

// applyCallSourceSpan preserves the exact original AST occurrence without changing call identity.
func applyCallSourceSpan(edge *basetypes.Edge, node *sitter.Node) {
	if (edge.Kind != basetypes.EdgeCalls && edge.Kind != basetypes.EdgeSpawns) || node == nil {
		return
	}
	span := basetypes.SyntaxFact{
		Type: node.Type(), StartByte: node.StartByte(), EndByte: node.EndByte(),
		StartLine: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row),
		StartCol:  basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		EndLine:   basetypes.SourceLineFromTreeSitterRow(node.EndPoint().Row),
		EndCol:    basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column),
	}
	if metadata, ok := basetypes.CallSourceSpanMetadata(span); ok {
		if edge.Meta == nil {
			edge.Meta = make(map[string]any)
		}
		edge.Meta[basetypes.MetaCallSourceSpan] = metadata
	}
}
