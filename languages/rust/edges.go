package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

const rustStdPackage = "std"

// rustOwnerAt resolves a source occurrence to its exact syntax body.
func rustOwnerAt(index *functions.FunctionBodyIndex, ranges *basetypes.FuncRangeIndex, line, col int) string {
	if index != nil {
		owner, width := "", uint32(^uint32(0))
		for _, id := range index.Order {
			body := index.ByID[id].Body
			if body == nil || line < int(body.StartPoint().Row)+1 || line > int(body.EndPoint().Row)+1 {
				continue
			}
			if line == int(body.StartPoint().Row)+1 && col < int(body.StartPoint().Column) {
				continue
			}
			if line == int(body.EndPoint().Row)+1 && col >= int(body.EndPoint().Column) {
				continue
			}
			if span := body.EndByte() - body.StartByte(); span < width {
				owner, width = id, span
			}
		}
		if owner != "" {
			return owner
		}
		for _, id := range index.Order {
			decl := index.ByID[id].Declaration
			if decl == nil || line < int(decl.StartPoint().Row)+1 || line > int(decl.EndPoint().Row)+1 {
				continue
			}
			if line == int(decl.StartPoint().Row)+1 && col < int(decl.StartPoint().Column) {
				continue
			}
			if line == int(decl.EndPoint().Row)+1 && col >= int(decl.EndPoint().Column) {
				continue
			}
			return id
		}
		return ""
	}
	return findEnclosingRustFunc(ranges, line)
}

// emitRustDeferredCalls shares lexical decisions with value-flow call targets.
func (h *RustHandler) emitRustDeferredCalls(em *tsemitter.NodeEmitter, hc *rustHandlerContext, src []byte) {
	ranges := h.buildRustFuncRanges(em.Result)
	for _, call := range hc.calls {
		col := 0
		if call.node != nil {
			col = int(call.node.StartPoint().Column)
		}
		owner := rustOwnerAt(hc.functionBodies, ranges, call.line, col)
		if owner == "" {
			continue
		}
		call = hc.expressions.dynamicCall(call)
		target, meta := hc.expressions.callTarget(call)
		proof := dynamicdispatch.SourceCallEvidence{TargetID: target.ID, SourceFile: em.FilePath}
		if !dynamicdispatch.PreferSourceCall(em.Result, proof) && h.emitRustDynamicCall(em, call, owner, src) {
			continue
		}
		meta = returns.MergeReturnUsageMeta(meta, call.node, src, returns.RustReturnUsageSpec)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: owner, To: target, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta}))
	}
}

func (h *RustHandler) emitRustDeferredReads(em *tsemitter.NodeEmitter, hc *rustHandlerContext) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	for _, r := range hc.reads {
		callerID := rustOwnerAt(hc.functionBodies, funcRanges, r.line, r.col)
		if callerID == "" {
			continue
		}
		recvType := hc.expressions.memberReceiver(hc.expressions.valueType(r.node), r.field, false, r.node)
		fieldID := h.findRustFieldNodeID(result, recvType, r.field)
		if fieldID != "" {
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{ID: fieldID, IsResolved: true}, Kind: basetypes.EdgeReads, Line: r.line, SourceCol: r.col, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
			result.AddEdge(edge)
			continue
		}
		receiver := r.receiver
		if recvType != "" {
			receiver = recvType
		}
		meta := map[string]any(nil)
		if recvType != "" {
			meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: rustUnresolvedFieldToNode(r.field, receiver), Kind: basetypes.EdgeReads, Line: r.line, SourceCol: r.col, Meta: meta})
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredWrites(em *tsemitter.NodeEmitter, hc *rustHandlerContext) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	for _, w := range hc.writes {
		callerID := rustOwnerAt(hc.functionBodies, funcRanges, w.line, w.col)
		if callerID == "" {
			continue
		}
		recvType := hc.expressions.memberReceiver(hc.expressions.valueType(w.node), w.field, false, w.node)
		fieldID := h.findRustFieldNodeID(result, recvType, w.field)
		if fieldID != "" {
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{ID: fieldID, IsResolved: true}, Kind: basetypes.EdgeWrites, Line: w.line, SourceCol: w.col, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
			result.AddEdge(edge)
			continue
		}
		receiver := w.receiver
		if recvType != "" {
			receiver = recvType
		}
		meta := map[string]any(nil)
		if recvType != "" {
			meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: rustUnresolvedFieldToNode(w.field, receiver), Kind: basetypes.EdgeWrites, Line: w.line, SourceCol: w.col, Meta: meta})
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredIndexReads(em *tsemitter.NodeEmitter, indexReads []rustDeferredRead) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	functionBodies := functions.BuildFunctionBodyIndex(em.Root, funcRanges, "function_item", "function_signature_item")
	for _, r := range indexReads {
		callerID := rustOwnerAt(functionBodies, funcRanges, r.line, r.col)
		if callerID == "" {
			continue
		}
		// Index access remains unresolved until an element field can be identified.
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: r.field, TypeName: r.receiver + "[]", Language: basetypes.LanguageRust, IsResolved: false},
			Kind: basetypes.EdgeReads, Line: r.line, SourceCol: r.col,
			Meta: map[string]any{basetypes.MetaReceiverEvidence: basetypes.ReceiverEvidenceNone},
		}))
	}
}

func (h *RustHandler) emitRustDeferredIndexWrites(em *tsemitter.NodeEmitter, indexWrites []rustDeferredWrite) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	functionBodies := functions.BuildFunctionBodyIndex(em.Root, funcRanges, "function_item", "function_signature_item")
	for _, w := range indexWrites {
		callerID := rustOwnerAt(functionBodies, funcRanges, w.line, w.col)
		if callerID == "" {
			continue
		}
		// Index access remains unresolved until an element field can be identified.
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: w.field, TypeName: w.receiver + "[]", Language: basetypes.LanguageRust, IsResolved: false},
			Kind: basetypes.EdgeWrites, Line: w.line, SourceCol: w.col,
			Meta: map[string]any{basetypes.MetaReceiverEvidence: basetypes.ReceiverEvidenceNone},
		}))
	}
}

// findRustFieldNodeID accepts only a unique member identity.
func (h *RustHandler) findRustFieldNodeID(result *basetypes.ExtractionResult, receiverType string, fieldName string) string {
	if result == nil || receiverType == "" {
		return ""
	}
	nodes := result.Nodes
	if result.FileFactIndex != nil {
		nodes = result.FileFactIndex.Fields(receiverType, fieldName)
	}
	selected := ""
	for _, node := range nodes {
		if node == nil || node.Kind != basetypes.KindField || node.Name != fieldName || node.Meta[basetypes.MetaReceiver] != receiverType {
			continue
		}
		if selected != "" && selected != node.ID {
			return ""
		}
		selected = node.ID
	}
	return selected
}

// rustUnresolvedFieldToNode Constructs an unresolved field target node.
func rustUnresolvedFieldToNode(fieldName string, receiver string) basetypes.ToNode {
	return basetypes.ToNode{
		NodeKind:   basetypes.KindField,
		Name:       fieldName,
		TypeName:   receiver,
		Language:   basetypes.LanguageRust,
		IsResolved: false,
	}
}
