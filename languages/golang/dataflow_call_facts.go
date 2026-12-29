package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type goCallArgumentSite struct {
	callee         basetypes.ToNode
	call           *sitter.Node
	line           int
	col            int
	position       int
	classification basetypes.TargetClassification
	semantics      callSemantics
	queryKey       string
	statementCall  bool
	candidate      bool
}

// callArgumentCandidate keeps projected, expanded and alternative content distinct from scalar identity.
func (w *goFlowWalker) callArgumentCandidate(argument *sitter.Node) bool {
	return argument != nil && (argument.Type() == operationSyntaxVariadicArgument || goContainsIndexedAccess(argument) || w.hasAlternativeValues(argument))
}

// emitCallArgument emits one argument edge for a complex-flow call.
func (w *goFlowWalker) emitCallArgument(source string, site goCallArgumentSite) {
	meta := goCallArgumentMeta(site.semantics, site.queryKey, site.statementCall)
	if site.candidate {
		meta[basetypes.MetaCandidate] = true
	}
	meta[basetypes.MetaArgIndex] = basetypes.ParameterIndexFromZeroBased(site.position)
	meta[basetypes.MetaCallerCallable] = w.ownerID
	identity := w.callFactFor(site.call, site.callee)
	if identity.CallSiteID != "" {
		meta[basetypes.MetaCallSiteID] = identity.CallSiteID
	}
	if identity.OccurrenceID != "" {
		meta[basetypes.MetaOccurrenceID] = identity.OccurrenceID
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: source, To: site.callee, Kind: basetypes.EdgeArgOf, Line: site.line, SourceCol: site.col,
		Origin: basetypes.OriginASTInferred, Meta: meta, Classification: site.classification,
	})
	w.em.Result.AddEdge(edge)
}

func goCallArgumentMeta(cs callSemantics, queryKey string, statementCall bool) map[string]any {
	meta := map[string]any{}
	if cs.category == "" || !statementCall {
		return meta
	}
	meta[basetypes.MetaSemanticCategory] = cs.category
	meta[basetypes.MetaHelper] = cs.helper
	if queryKey != "" {
		meta[basetypes.MetaQueryKey] = queryKey
	}
	return meta
}
