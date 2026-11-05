package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type goMutableArgument struct {
	node     *sitter.Node
	object   goObjectBinding
	position int
	receiver bool
	captured bool
}

type goCallSpan struct{ start, end uint32 }

// goCallIdentity distinguishes nested calls sharing the same opening source position.
func goCallIdentity(call *sitter.Node) goCallSpan {
	return goCallSpan{start: call.StartByte(), end: call.EndByte()}
}

// recordOpaqueEffects retains possible mutations as post-call location versions, never declaration writes.
func (w *goFlowWalker) recordOpaqueEffects(call *sitter.Node) {
	if w.mode != goFlowFull || call == nil {
		return
	}
	target := w.calleeRef(call)
	closure := w.boundCallableID(call.ChildByFieldName(operationSyntaxFunctionField))
	_, localFunction := w.topLevelFuncs[target.Name]
	if !validCalleeTarget(target) || target.PkgName == "" && target.NodeKind != basetypes.KindMethod && !localFunction && closure == "" {
		return
	}
	if w.effectsSeen == nil {
		w.effectsSeen = map[goCallSpan]bool{}
	}
	position := goCallIdentity(call)
	if w.effectsSeen[position] {
		return
	}
	w.effectsSeen[position] = true
	var outputs []goMutableArgument
	var inputs []string
	if closure != "" {
		outputs, inputs = w.capturedCallEffects(call, closure)
	}
	if receiver := w.opaqueCallReceiver(call); receiver != nil {
		inputs = append(inputs, w.exprSources(receiver)...)
		if object, ok := w.objectBinding(receiver); ok {
			access := w.contentAccess(receiver, object)
			if len(w.memory.Read(access.Location)) > 0 {
				read := w.locationValues.Read(access)
				inputs = append(inputs, read)
				values := append(w.exprSources(receiver), read)
				endpoints.RefineCallReceiverValues(w.em.Result, basetypes.CallFact{Caller: w.ownerID,
					CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
					CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, values)
			}
			outputs = append(outputs, goMutableArgument{node: receiver, object: object, receiver: true})
		}
	}
	for position, argument := range w.callArguments(call) {
		inputs = append(inputs, w.exprSources(argument)...)
		object, ok := w.objectBinding(argument)
		if !ok || !object.reference {
			continue
		}
		access := w.contentAccess(argument, object)
		if len(w.memory.Read(access.Location)) > 0 {
			read := w.locationValues.Read(access)
			inputs = append(inputs, read)
			w.emitCallArgument(read, goCallArgumentSite{callee: target, line: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
				col: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), position: position, classification: w.calleeRefClassification(call), candidate: true})
		}
		outputs = append(outputs, goMutableArgument{node: argument, object: object, position: position})
	}
	for _, output := range outputs {
		w.writeOpaqueOutput(call, output, inputs)
	}
}

// contentAccess identifies mutable object content independently of its variable declaration and fields.
func (w *goFlowWalker) contentAccess(node *sitter.Node, object goObjectBinding) tsemitter.LocationAccess {
	w.memoryState()
	return tsemitter.LocationAccess{Node: node, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
		Location:   valueflow.Location{ObjectID: object.id, OwnerID: w.ownerID, Field: basetypes.ContentStorageField, AliasGroup: object.aliasGroup},
		Assumption: basetypes.ValueAssumptionOpaqueOutput}
}

// writeOpaqueOutput captures one actual mutable argument and its bounded candidate content after a call.
func (w *goFlowWalker) writeOpaqueOutput(call *sitter.Node, output goMutableArgument, inputs []string) {
	access := w.contentAccess(output.node, output.object)
	id := w.locationValues.Write(access, inputs, true)
	node := w.em.Result.NodeByID(id)
	if output.receiver {
		node.Meta[basetypes.MetaOutputReceiver] = true
	} else if !output.captured {
		node.Meta[basetypes.MetaOutputArgument] = basetypes.ParameterIndexFromZeroBased(output.position)
	}
	if w.loopDepth > 0 {
		node.Meta[basetypes.MetaLoopDepth] = w.loopDepth
	}
	node.Meta[basetypes.MetaCallLine] = basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	site := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: w.calleeRef(call), Kind: basetypes.EdgeCalls, SourceNode: call})
	node.Meta[basetypes.MetaCallSiteID] = site.Meta[basetypes.MetaCallSiteID]
	node.Meta[basetypes.MetaOccurrenceID] = site.Meta[basetypes.MetaOccurrenceID]
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow, FilePath: w.filePath,
		Symbol: w.ownerID, NodeID: id, Line: node.StartLine, Column: node.StartCol, Count: 1})
}

// opaqueCallReceiver selects a real lexical receiver and excludes imported package selectors.
func (w *goFlowWalker) opaqueCallReceiver(call *sitter.Node) *sitter.Node {
	function := call.ChildByFieldName(operationSyntaxFunctionField)
	if function == nil || function.Type() != operationSyntaxSelectorExpression {
		return nil
	}
	receiver := function.ChildByFieldName(operationSyntaxOperandField)
	if receiver == nil || w.importPathFor(receiver.Content(w.src)) != "" {
		return nil
	}
	return receiver
}

// emitOpaqueContentToRead binds a later observed member/index read to previous possible external writes.
func (w *goFlowWalker) emitOpaqueContentToRead(node *sitter.Node, location valueflow.Location, result string) {
	content := location
	content.Field, content.Key = basetypes.ContentStorageField, basetypes.ValueKey{}
	for _, value := range w.memory.Read(content) {
		if w.strongContentOverwrite(location, value.ID) {
			continue
		}
		binding := basetypes.ValueBinding{ObjectID: location.ObjectID, OwnerID: w.ownerID, Field: location.Field, Key: location.Key,
			Access: basetypes.ValueAccessRead, Candidate: true, Assumption: basetypes.ValueAssumptionOpaqueOutput}
		w.emitAccessValue(value.ID, result, node, binding)
	}
}

// strongContentOverwrite kills only an older opaque version dominated by a unique exact unconditional write.
func (w *goFlowWalker) strongContentOverwrite(location valueflow.Location, previous string) bool {
	if location.AliasGroup != "" || len(w.memory.PossibleObjects(w.ownerID, location.ObjectID)) > 1 {
		return false
	}
	definitions := w.memory.Read(location)
	if len(definitions) != 1 || definitions[0].Candidate {
		return false
	}
	write, old := w.em.Result.NodeByID(definitions[0].ID), w.em.Result.NodeByID(previous)
	if write == nil || old == nil || write.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessWrite {
		return false
	}
	return write.StartLine > old.StartLine || write.StartLine == old.StartLine && write.StartCol > old.StartCol
}
