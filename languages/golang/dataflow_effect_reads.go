package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
)

// opaqueContentReaches keeps prior exact definitions uncertain after a possible external overwrite.
func (w *goFlowWalker) opaqueContentReaches(location valueflow.Location) bool {
	content := location
	content.Field, content.Key = basetypes.ContentStorageField, basetypes.ValueKey{}
	for _, value := range w.memory.Read(content) {
		if !w.strongContentOverwrite(location, value.ID) {
			return true
		}
	}
	return false
}

// opaqueIdentifierRead observes only content versions already written before this actual identifier read.
func (w *goFlowWalker) opaqueIdentifierRead(node *sitter.Node) []string {
	if w.mode != goFlowFull || w.memory == nil || node == nil || node.Type() != "identifier" && node.Type() != basetypes.GoNilLiteral {
		return nil
	}
	object, ok := w.objectBinding(node)
	if !ok {
		return nil
	}
	access := w.contentAccess(node, object)
	if len(w.memory.Read(access.Location)) == 0 {
		return nil
	}
	return []string{w.locationValues.Read(access)}
}

// emitExistingContentArguments preserves complex post-call values even when base facts already cover a declaration argument.
func (w *goFlowWalker) emitExistingContentArguments(call *sitter.Node, target basetypes.ToNode, arguments []*sitter.Node) {
	if w.mode != goFlowFull {
		return
	}
	w.refineContentReceiver(call, target)
	for position, argument := range arguments {
		for _, source := range w.opaqueIdentifierRead(argument) {
			w.emitCallArgument(source, goCallArgumentSite{callee: target, line: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
				col: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), position: position, classification: w.calleeRefClassification(call), candidate: true})
		}
	}
}

// refineContentReceiver selects actual lexical receiver values, including already observed post-call versions.
func (w *goFlowWalker) refineContentReceiver(call *sitter.Node, target basetypes.ToNode) {
	if w.effectsSeen[goCallIdentity(call)] {
		return
	}
	receiver := w.opaqueCallReceiver(call)
	if receiver == nil {
		return
	}
	values := w.exprSources(receiver)
	if len(values) == 0 {
		return
	}
	endpoints.RefineCallReceiverValues(w.em.Result, basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target),
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, values)
}
