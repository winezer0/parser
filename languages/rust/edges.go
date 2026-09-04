package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func (h *RustHandler) emitRustDeferredCalls(em *tsemitter.NodeEmitter, tenv typeEnv, aliases rustAliasMap, calls []rustDeferredCall, src []byte) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	methodIndex := h.buildRustMethodIndex(result)
	for _, c := range calls {
		callerID := findEnclosingRustFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if h.emitRustDynamicCall(em, c, callerID, src) {
			continue
		}
		if c.isConsole {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.name, SystemLayer: basetypes.SystemLayerStdlib, Language: basetypes.LanguageRust, IsResolved: true}
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line})
			result.AddEdge(edge)
			continue
		}
		if c.isSelector {
			recvType := tenv[c.receiver]
			if recvType == "" {
				recvType = resolveRustTypeAlias(c.receiver, aliases)
			}
			if recvType != "" {
				methodID := findRustMethodNodeID(methodIndex, recvType, c.name)
				if methodID != "" {
					toNode := basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: rustMethodArgCount(result, methodID)}
					meta := map[string]any{}
					basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceTyped)
					edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, Meta: meta})
					result.AddEdge(edge)
					continue
				}
			}
			toNode := basetypes.ToNode{TypeName: "*", Method: c.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindMethod, IsResolved: false}
			toNode.ArgCount = rustArgCountByName(result, c.name)
			meta := map[string]any{basetypes.MetaRustRecv: c.receiver}
			basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceTyped)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		target, meta := h.buildRustPathCallTarget(result, methodIndex, aliases, c)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: target, Kind: basetypes.EdgeCalls, Line: c.line, Meta: meta})
		result.AddEdge(edge)
	}
}

func (h *RustHandler) buildRustPathCallTarget(result *basetypes.ExtractionResult, methodIndex rustMethodIndex, aliases rustAliasMap, call rustDeferredCall) (basetypes.ToNode, map[string]any) {
	if call.path != "" && strings.Contains(call.path, "::") {
		receiverType, methodName := splitRustPathReceiverAndMethod(resolveRustTypeAlias(call.path, aliases))
		if receiverType != "" && methodName != "" {
			if methodID := findRustMethodNodeID(methodIndex, receiverType, methodName); methodID != "" {
				meta := map[string]any{basetypes.MetaRustPath: call.path}
				basetypes.StampReceiverTypeEvidence(meta, result, receiverType, basetypes.ReceiverEvidenceExplicit)
				return basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: rustMethodArgCount(result, methodID)}, meta
			}
		}
		toNode := basetypes.ToNode{Name: call.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: rustArgCountByName(result, call.name)}
		return toNode, map[string]any{basetypes.MetaRustPath: call.path}
	}
	toNode := basetypes.ToNode{Name: call.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: rustArgCountByName(result, call.name)}
	return toNode, nil
}

func (h *RustHandler) emitRustDeferredReads(em *tsemitter.NodeEmitter, tenv typeEnv, reads []rustDeferredRead) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	for _, r := range reads {
		callerID := findEnclosingRustFunc(funcRanges, r.line)
		if callerID == "" {
			continue
		}
		recvType := h.resolveRustRecvType(tenv, result, callerID, r.receiver)
		fieldID := h.findRustFieldNodeID(result, recvType, r.field)
		if fieldID != "" {
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{ID: fieldID, IsResolved: true}, Kind: basetypes.EdgeReads, Line: r.line, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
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
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: rustUnresolvedFieldToNode(r.field, receiver), Kind: basetypes.EdgeReads, Line: r.line, Meta: meta})
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredWrites(em *tsemitter.NodeEmitter, tenv typeEnv, writes []rustDeferredWrite) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	for _, w := range writes {
		callerID := findEnclosingRustFunc(funcRanges, w.line)
		if callerID == "" {
			continue
		}
		recvType := h.resolveRustRecvType(tenv, result, callerID, w.receiver)
		fieldID := h.findRustFieldNodeID(result, recvType, w.field)
		if fieldID != "" {
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{ID: fieldID, IsResolved: true}, Kind: basetypes.EdgeWrites, Line: w.line, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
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
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: rustUnresolvedFieldToNode(w.field, receiver), Kind: basetypes.EdgeWrites, Line: w.line, Meta: meta})
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredIndexReads(em *tsemitter.NodeEmitter, tenv typeEnv, indexReads []rustDeferredRead) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	for _, r := range indexReads {
		callerID := findEnclosingRustFunc(funcRanges, r.line)
		if callerID == "" {
			continue
		}
		if recvType, ok := tenv[r.receiver]; ok && recvType != "" {
			toTarget := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: r.field, TypeName: r.receiver + "[]", IsResolved: false}, em.Context)
			edge := &basetypes.Edge{
				From: callerID, To: toTarget,
				Kind: basetypes.EdgeReads, SourceFile: filePath, Line: r.line,
			}
			result.AddEdge(edge)
			continue
		}
		// unresolved fallback: emit reads edge even when tenv cannot resolve the type
		edge := &basetypes.Edge{
			From: callerID,
			To:   basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: r.field, TypeName: r.receiver + "[]", IsResolved: false}, em.Context),
			Kind: basetypes.EdgeReads, SourceFile: filePath, Line: r.line,
		}
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredIndexWrites(em *tsemitter.NodeEmitter, tenv typeEnv, indexWrites []rustDeferredWrite) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	for _, w := range indexWrites {
		callerID := findEnclosingRustFunc(funcRanges, w.line)
		if callerID == "" {
			continue
		}
		if recvType, ok := tenv[w.receiver]; ok && recvType != "" {
			toTarget := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: w.field, TypeName: w.receiver + "[]", IsResolved: false}, em.Context)
			edgeWrites := &basetypes.Edge{
				From: callerID, To: toTarget,
				Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: w.line,
			}
			result.AddEdge(edgeWrites)
			continue
		}
		// unresolved fallback: emit writes edge even when tenv cannot resolve the type
		edgeWrites := &basetypes.Edge{
			From: callerID,
			To:   basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: w.field, TypeName: w.receiver + "[]", IsResolved: false}, em.Context),
			Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: w.line,
		}
		result.AddEdge(edgeWrites)
	}
}

// resolveRustRecvType Resolves receiver type: prefers tenv, falls back to self resolution
func (h *RustHandler) resolveRustRecvType(tenv typeEnv, result *basetypes.ExtractionResult, callerID string, receiver string) string {
	if recvType, ok := tenv[receiver]; ok && recvType != "" {
		return recvType
	}
	if receiver != "self" {
		return ""
	}
	for _, n := range result.Nodes {
		if n.ID == callerID {
			if recv, ok := n.Meta[basetypes.MetaReceiver]; ok {
				if s, ok := recv.(string); ok {
					return s
				}
			}
		}
	}
	return ""
}

func (h *RustHandler) findRustFieldNodeID(result *basetypes.ExtractionResult, receiverType string, fieldName string) string {
	if result != nil && result.FileFactIndex != nil {
		for _, node := range result.FileFactIndex.Fields(receiverType, fieldName) {
			if node != nil && node.Kind == basetypes.KindField {
				return node.ID
			}
		}
		return ""
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField || node.Name != fieldName {
			continue
		}
		if node.Meta[basetypes.MetaReceiver] == receiverType {
			return node.ID
		}
	}
	return ""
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
