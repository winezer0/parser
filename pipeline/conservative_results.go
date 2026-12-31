package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/modelutils/graphcopy"
	"github.com/winezer0/parser/modelutils/lexical"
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
		site := conservativeResultSite{owner: fact.CallerCallable, line: edge.Line, column: edge.SourceCol}
		resolved := known[site]
		site.target = edge.From
		if resolved || known[site] {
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
	owner, target string
	line, column  int
}

// localCallResultSites excludes real local bodies from opaque result obligations.
func localCallResultSites(em *tsemitter.NodeEmitter) map[conservativeResultSite]bool {
	known := map[conservativeResultSite]bool{}
	var declarations map[string][]*basetypes.Node
	for _, edge := range em.Result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		site := conservativeResultSite{owner: edge.From, line: edge.Line, column: edge.SourceCol}
		node := em.Result.NodeByID(edge.To)
		if node != nil && node.FilePath == em.FilePath && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindClosure) {
			known[site] = true
			continue
		}
		// Structural calls may still carry a symbol until final resolution.
		query := em.Result.LexicalIndex
		target, unresolved := edge.UnresolvedTargetInfo()
		if query == nil || !unresolved || target.NodeKind != basetypes.KindFunction || target.PkgName != "" ||
			target.ImportType != "" || dynamicdispatch.IsEdge(edge) {
			continue
		}
		binding := query.Lookup(target.Name, basetypes.LexicalPosition{Line: edge.Line, Column: edge.SourceCol})
		if binding.State != basetypes.LexicalBound || binding.Binding.Kind != basetypes.LexicalFunction || !binding.Binding.Stable {
			continue
		}
		if declarations == nil {
			declarations = make(map[string][]*basetypes.Node)
			for _, declared := range em.Result.Nodes {
				if declared != nil && declared.FilePath == em.FilePath && declared.Kind == basetypes.KindFunction {
					declarations[declared.Name] = append(declarations[declared.Name], declared)
				}
			}
		}
		var candidate *basetypes.Node
		for _, declared := range declarations[target.Name] {
			if !lexical.ContainsDeclaration(declared, []basetypes.LexicalPosition{binding.Binding.Declaration}) {
				continue
			}
			if candidate != nil {
				candidate = nil
				break
			}
			candidate = declared
		}
		if candidate != nil {
			site.target = edge.To
			known[site] = true
		}
	}
	return known
}
