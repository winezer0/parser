package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const phpOutputStorageName = "$php_output_buffer"

// phpOutputCapture recognizes a possible output-buffer read without asserting builtin resolution.
func phpOutputCapture(node *tsitter.Node, src []byte) bool {
	if node == nil || node.Type() != "function_call_expression" {
		return false
	}
	name := node.ChildByFieldName("function")
	if name == nil {
		return false
	}
	switch strings.ToLower(strings.TrimPrefix(strings.TrimSpace(name.Content(src)), "\\")) {
	case "ob_get_clean", "ob_get_contents", "ob_get_flush":
		return true
	}
	return false
}

// phpHasOutputCapture bounds output tracking to the actual callable containing a read.
func phpHasOutputCapture(node *tsitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	if phpOutputCapture(node, src) {
		return true
	}
	if node.Type() == "anonymous_class" {
		return phpHasOutputCapture(phpCreationArguments(node), src)
	}
	if phpNestedDataflowScope(node) {
		return false
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if phpHasOutputCapture(node.NamedChild(i), src) {
			return true
		}
	}
	return false
}

// phpOutputLocation gives each callable an isolated possible output storage object.
func (w *phpFlowWalker) phpOutputLocation(node *tsitter.Node) tsemitter.LocationAccess {
	if w.outputStorage == "" {
		storage := w.em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: phpOutputStorageName,
			QualName: w.ownerID + "." + phpOutputStorageName, OwnedByCurrentModule: true,
			StartLine: w.ownerStartLine, Meta: map[string]any{basetypes.MetaCallerCallable: w.ownerID}})
		w.em.Result.AddNode(storage)
		w.outputStorage = storage.ID
	}
	return tsemitter.LocationAccess{Node: node, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
		Assumption: basetypes.ValueAssumptionOpaqueOutput,
		Location:   valueflow.Location{OwnerID: w.ownerID, ObjectID: w.outputStorage, Field: basetypes.ContentStorageField}}
}

// recordPhpCallOutput retains inputs that an unknown call might emit into an active buffer.
func (w *phpFlowWalker) recordPhpCallOutput(call *tsitter.Node) {
	if (!w.outputCapture && w.outputPorts[w.ownerID] == "") || w.mode != phpFlowFull || phpOutputCapture(call, w.src) || w.phpCurlContentMode(call) == basetypes.CallContentModeReturn {
		return
	}
	var inputs []string
	for _, owner := range w.outputCandidateCalls[phpOutputSite(call)] {
		if port := w.outputPorts[owner]; port != "" {
			inputs = append(inputs, port)
		}
	}
	if target, ok := w.phpCallTargetNode(call); ok && target.IsResolved {
		if port := w.outputPorts[target.ID]; port != "" {
			inputs = append(inputs, port)
		}
	} else {
		w.reportPhpUnknownOutput(call)
		w.phpRememberUnknownOutputCall(call)
	}
	inputs = append(inputs, w.exprSources(call.ChildByFieldName(sourceAccessObject))...)
	args := call.ChildByFieldName("arguments")
	if args == nil && call.Type() == phpObjectCreationExpression {
		args = phpCreationArguments(call)
	}
	for i := 0; args != nil && i < int(args.NamedChildCount()); i++ {
		inputs = append(inputs, w.exprSources(args.NamedChild(i))...)
	}
	w.recordPhpPossibleOutput(call, inputs)
}

// reportPhpUnknownOutput locates output effects that lack a callable body or identity.
func (w *phpFlowWalker) reportPhpUnknownOutput(call *tsitter.Node) {
	w.em.Result.Quality.SetOverallStatus(basetypes.StageStatusPartial)
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow,
		FilePath: w.filePath, Symbol: w.ownerID,
		Line:   basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), Count: 1})
}

// recordPhpPossibleOutput preserves prior output through a weak candidate summary.
func (w *phpFlowWalker) recordPhpPossibleOutput(node *tsitter.Node, inputs []string) {
	if w.mode != phpFlowFull || node == nil || len(inputs) == 0 {
		return
	}
	w.phpRecordOutputPort(node, inputs)
	if !w.outputCapture {
		return
	}
	access := w.phpOutputLocation(node)
	values := w.locationValues()
	var prior string
	if len(values.State.Read(access.Location)) > 0 {
		prior = values.Read(access)
	}
	inputs = dedupePhpStrings(inputs)
	limit := valueflow.DefaultLimits().MaxStates
	if prior != "" {
		limit--
	}
	if len(inputs) > limit {
		inputs = inputs[:limit]
		w.reportPhpOutputBudget(node)
	}
	if prior != "" {
		inputs = append(inputs, prior)
	}
	id := values.Write(access, inputs, true)
	if prior != "" {
		values.State.SummarizeCandidate(access.Location, id)
	}
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow,
		FilePath: w.filePath, Symbol: w.ownerID, NodeID: id,
		Line:   basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), Count: 1})
}

func (w *phpFlowWalker) reportPhpOutputBudget(node *tsitter.Node) {
	if w.outputBudgetReported {
		return
	}
	w.outputBudgetReported = true
	quality := &w.em.Result.Quality
	quality.Truncated = true
	quality.SetOverallStatus(basetypes.StageStatusPartial)
	quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget,
		FilePath: w.filePath, Symbol: w.ownerID,
		Line:   basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), Count: 1})
}

// phpCapturedOutputRead keeps the output read at its actual call occurrence.
func (w *phpFlowWalker) phpCapturedOutputRead(node *tsitter.Node) []string {
	if !w.outputCapture || w.mode != phpFlowFull || !phpOutputCapture(node, w.src) {
		return nil
	}
	sources := []string{w.locationValues().Read(w.phpOutputLocation(node))}
	if pending := w.phpPendingOutputRead(node); pending != "" {
		sources = append(sources, pending)
	}
	return sources
}

// bindPhpCapturedOutput connects the candidate buffer read to an actual call result or return.
func (w *phpFlowWalker) bindPhpCapturedOutput(node *tsitter.Node, result string) {
	node = phpUnderlyingCall(node)
	if w.phpCurlContentMode(node) != "" {
		return
	}
	for _, source := range w.phpCapturedOutputRead(node) {
		meta := map[string]any{basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaCandidate: true,
			basetypes.MetaValueProof: basetypes.ValueProofCandidate, basetypes.MetaValueAssumption: basetypes.ValueAssumptionOpaqueOutput}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: source, To: w.em.Result.EndpointIdentity(result), Kind: basetypes.EdgeValueFlow,
			SourceFile: w.filePath, SourceNode: node, Meta: meta, Origin: basetypes.OriginASTInferred}))
		w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow,
			FilePath: w.filePath, Symbol: w.ownerID, NodeID: result,
			Line:   basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row),
			Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), Count: 1})
	}
}
