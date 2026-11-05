package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/graphcopy"
	"github.com/winezer0/parser/tsemitter"
)

// emitConservativeValues retains missing read provenance only for callables admitted to the full stage.
func emitConservativeValues(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if em == nil || em.Result == nil || fullValueFlowExecutionCount(em.Result, ctx) == 0 {
		return
	}
	owners := map[string]bool{}
	for _, node := range em.Result.Nodes {
		if node == nil || !basetypes.IsCallableNodeKind(node.Kind) || !ctx.ShouldRunFullValueFlow(fullValueFlowCallableID(node)) {
			continue
		}
		if node.Meta == nil {
			node.Meta = map[string]any{}
		}
		node.Meta[basetypes.MetaConservativeValueFlow] = true
		owners[node.ID] = true
	}
	emitConservativeCallResults(em, owners)
	references := conservativeReferences(em)
	for _, diagnostic := range em.Result.Quality.Diagnostics {
		if diagnostic.Code != basetypes.GapValueDefinitionMissing || !owners[diagnostic.Symbol] {
			continue
		}
		emitConservativeReadWithReferences(em, diagnostic, references)
	}
}

// emitConservativeRead preserves one actual object-to-read dependency without defining its content.
func emitConservativeRead(em *tsemitter.NodeEmitter, diagnostic basetypes.StageDiagnostic) {
	emitConservativeReadWithReferences(em, diagnostic, conservativeReferences(em))
}

// emitConservativeReadWithReferences reuses actual reference and result identities for missing reads.
func emitConservativeReadWithReferences(em *tsemitter.NodeEmitter, diagnostic basetypes.StageDiagnostic, references conservativeReferenceIndex) {
	read := em.Result.NodeByID(diagnostic.NodeID)
	if read == nil || read.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessRead {
		return
	}
	object, _ := read.Meta[basetypes.MetaMemoryLocation].(string)
	meta := graphcopy.CloneMeta(read.Meta)
	meta[basetypes.MetaCandidate] = true
	meta[basetypes.MetaValueProof] = basetypes.ValueProofCandidate
	meta[basetypes.MetaValueAssumption] = basetypes.ValueAssumptionOpaqueField
	seen := map[string]bool{}
	sources := append([]string{object}, basetypes.ValuePossibleObjects(read.Meta)...)
	for _, identity := range append([]string(nil), sources...) {
		sources = append(sources, conservativeReferenceSources(read, identity, references)...)
	}
	for _, source := range sources {
		if source == "" || source == read.ID || seen[source] || em.Result.NodeByID(source) == nil {
			continue
		}
		seen[source] = true
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: source, To: basetypes.ToNodeFromID(read.ID), Kind: basetypes.EdgeValueFlow,
			SourceFile: read.FilePath, Line: read.StartLine, SourceCol: read.StartCol, Origin: basetypes.OriginASTInferred, Meta: graphcopy.CloneMeta(meta)}))
	}
}
