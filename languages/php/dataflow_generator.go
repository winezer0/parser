package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const phpYieldExpression = "yield_expression"
const phpObjectCreationExpression = "object_creation_expression"

// phpCreationArguments selects the constructor's direct argument list, which has no grammar field.
func phpCreationArguments(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == operationArgumentsField {
			return child
		}
		if node.Type() == phpObjectCreationExpression && child.Type() == "anonymous_class" {
			return phpCreationArguments(child)
		}
	}
	return nil
}

// stampPhpCallReceiver preserves actual sequential receiver values on structural lifecycle calls.
func (w *phpFlowWalker) stampPhpCallReceiver(node *tsitter.Node) {
	values := w.exprSources(node.ChildByFieldName(sourceAccessObject))
	if len(values) == 0 {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	endpoints.RefineCallReceiverValues(w.em.Result, basetypes.CallFact{Caller: w.ownerID, CallLine: line, CallCol: column}, values)
}

// handlePhpYield records actual yielded payloads without claiming a scheduler order.
func (w *phpFlowWalker) handlePhpYield(node *tsitter.Node) {
	if w.mode != phpFlowFull {
		return
	}
	for _, source := range w.exprSources(node) {
		if w.asyncBindings >= w.em.AsyncBindingLimit {
			quality := &w.em.Result.Quality
			quality.Truncated = true
			quality.SetOverallStatus(basetypes.StageStatusPartial)
			quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget, FilePath: w.filePath,
				Symbol: w.ownerID, Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Count: 1})
			return
		}
		w.asyncBindings++
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: source, To: w.em.Result.EndpointIdentity(w.ownerID),
			Kind: basetypes.EdgeValueFlow, SourceNode: node, Meta: map[string]any{
				basetypes.MetaReturnPosition: 0, basetypes.MetaValueProof: basetypes.ValueProofCandidate,
				basetypes.MetaCandidate: true, basetypes.MetaValueAssumption: basetypes.ValueAssumptionAsync}}))
	}
}
