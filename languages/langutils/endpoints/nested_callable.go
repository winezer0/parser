package endpoints

import "github.com/winezer0/parser/basetypes"

// NestedLocalBinding identifies a lexical binding owned by a nested callable.
type NestedLocalBinding struct {
	ID   string
	Line int
	Col  int
}

// NestedCallableRewrite contains the endpoint facts needed for a nested callable.
type NestedCallableRewrite struct {
	OwnerID  string
	Callable *basetypes.Node
	Locals   map[string][]NestedLocalBinding
}

// RewriteNestedCallableEdges assigns nested relations and lexical reads to their actual owner.
func RewriteNestedCallableEdges(request NestedCallableRewrite, result *basetypes.ExtractionResult) {
	if request.Callable == nil || result == nil {
		return
	}
	for _, edge := range result.Edges {
		if !isNestedCallableEdge(edge, request) {
			continue
		}
		edge.From = request.Callable.ID
		resolveNestedLocalRead(edge, request.Locals)
	}
}

func isNestedCallableEdge(edge *basetypes.Edge, request NestedCallableRewrite) bool {
	if edge == nil || edge.From != request.OwnerID || edge.Line < request.Callable.StartLine || edge.Line > request.Callable.EndLine {
		return false
	}
	if edge.SourceCol > 0 && edge.Line == request.Callable.StartLine && edge.SourceCol < request.Callable.StartCol {
		return false
	}
	if edge.SourceCol > 0 && request.Callable.EndCol > 0 && edge.Line == request.Callable.EndLine && edge.SourceCol >= request.Callable.EndCol {
		return false
	}
	switch edge.Kind {
	case basetypes.EdgeCalls, basetypes.EdgeReads, basetypes.EdgeWrites, basetypes.EdgeInstantiates, basetypes.EdgeReferences:
		return true
	default:
		return false
	}
}

func resolveNestedLocalRead(edge *basetypes.Edge, locals map[string][]NestedLocalBinding) {
	if edge.Kind != basetypes.EdgeReads {
		return
	}
	target, unresolved := edge.UnresolvedTargetInfo()
	if !unresolved {
		return
	}
	local := latestNestedLocal(locals[target.Name], edge.Line)
	if local == "" {
		return
	}
	edge.SetTargetID(local)
	edge.TargetModuleClass = basetypes.ModuleLocalProject
	edge.ResolutionState = basetypes.ResolutionResolved
	edge.TargetRelation = basetypes.RelationSameProject
	edge.ResolutionEvidence |= basetypes.EvidenceLexicalScope
	edge.Origin = basetypes.OriginASTResolved
}

func latestNestedLocal(locals []NestedLocalBinding, line int) string {
	selected := ""
	selectedLine, selectedCol := -1, -1
	for _, local := range locals {
		if local.Line > line || local.Line < selectedLine || local.Line == selectedLine && local.Col <= selectedCol {
			continue
		}
		selected, selectedLine, selectedCol = local.ID, local.Line, local.Col
	}
	return selected
}
