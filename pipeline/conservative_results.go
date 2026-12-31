package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/graphcopy"
	"github.com/winezer0/parser/tsemitter"
)

// emitConservativeCallResults retains actual unknown call results without discarding their original source endpoints.
func emitConservativeCallResults(em *tsemitter.NodeEmitter, owners map[string]bool) {
	known := localCallResultSites(em)
	for _, edge := range append([]*basetypes.Edge(nil), em.Result.Edges...) {
		if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		source, unresolved := edge.UnresolvedSourceInfo()
		if !unresolved || source.NodeKind != basetypes.KindMethod && source.NodeKind != basetypes.KindFunction {
			continue
		}
		fact := basetypes.DataflowFactFromEdge(edge)
		if known[conservativeResultSite{fact.CallerCallable, edge.Line, edge.SourceCol}] {
			continue
		}
		if !owners[fact.CallerCallable] || !fact.ReturnsToCall || !fact.HasReturnIndex || edge.To == fact.CallerCallable || em.Result.NodeByID(edge.To) == nil {
			continue
		}
		meta := graphcopy.CloneMeta(edge.Meta)
		delete(meta, basetypes.MetaCallReceiverValues)
		meta[basetypes.MetaValueProof], meta[basetypes.MetaCandidate] = basetypes.ValueProofCandidate, true
		meta[basetypes.MetaValueAssumption] = basetypes.ValueAssumptionOpaqueCall
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.CallerCallable, To: em.Result.EdgeTargetIdentity(edge), Kind: basetypes.EdgeReturnsTo,
			SourceFile: edge.SourceFile, Line: edge.Line, SourceCol: edge.SourceCol, Origin: basetypes.OriginASTInferred, Meta: meta}))
	}
}

type conservativeResultSite struct {
	owner        string
	line, column int
}

// localCallResultSites excludes real local bodies from opaque result obligations.
func localCallResultSites(em *tsemitter.NodeEmitter) map[conservativeResultSite]bool {
	known := map[conservativeResultSite]bool{}
	for _, edge := range em.Result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		node := em.Result.NodeByID(edge.To)
		if node != nil && node.FilePath == em.FilePath && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindClosure) {
			known[conservativeResultSite{edge.From, edge.Line, edge.SourceCol}] = true
		}
	}
	return known
}
