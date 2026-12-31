package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

// refineJavaCallReceiver preserves lexical receivers on exact method call occurrences.
func (w *javaFlowWalker) refineJavaCallReceiver(call *sitter.Node) {
	if w.mode != javaFlowFull || call == nil {
		return
	}
	name := javaCallMethodName(call, w.src)
	if name == "" {
		return
	}
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageJava}
	callee.ArgCount = javaCallArgCount(call)
	site := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(callee), CalleeNode: callee,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}
	site.CallSiteID, site.OccurrenceID = w.em.InvocationIdentity(site.Caller, site.CalleeNode, call)
	site.ReceiverContentValues = append([]string{}, w.javaCallReceiverSources(call)...)
	endpoints.RefineCallReceiverValues(w.em.Result, site, w.javaCallReceiverIdentity(call))
}

// javaCallReceiverSources freezes pre-call content so later result bindings cannot read this call's own write.
func (w *javaFlowWalker) javaCallReceiverSources(call *sitter.Node) []string {
	if call == nil {
		return nil
	}
	if w.mode != javaFlowFull {
		return w.javaExprSources(call.ChildByFieldName(sourceAccessObject))
	}
	if values, ok := w.receiverValues[call.Id()]; ok {
		return values
	}
	if w.receiverValues == nil {
		w.receiverValues = map[uintptr][]string{}
	}
	values := w.javaExprSources(call.ChildByFieldName(sourceAccessObject))
	w.receiverValues[call.Id()] = values
	return values
}

// javaCallReceiverIdentity keeps receiver identity separate from its opaque content inputs.
func (w *javaFlowWalker) javaCallReceiverIdentity(call *sitter.Node) []string {
	values := w.javaCallReceiverSources(call)
	receiver := call.ChildByFieldName(sourceAccessObject)
	if receiver == nil || receiver.Type() != sourceAccessIdentifier {
		return values
	}
	var identities []string
	for _, value := range values {
		node := w.em.Result.NodeByID(value)
		if node != nil && node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead && node.Meta[basetypes.MetaFieldPath] == basetypes.ContentStorageField {
			continue
		}
		identities = append(identities, value)
	}
	return identities
}

// javaCallReceiverMetadata keeps the base contract and publishes frozen content in full mode.
func (w *javaFlowWalker) javaCallReceiverMetadata(call *sitter.Node) map[string]any {
	meta := map[string]any{basetypes.MetaCallReceiverValues: w.javaCallReceiverIdentity(call)}
	if w.mode == javaFlowFull && call.ChildByFieldName(sourceAccessObject) != nil {
		meta[basetypes.MetaCallReceiverContentValues] = append([]string{}, w.javaCallReceiverSources(call)...)
	}
	return meta
}
