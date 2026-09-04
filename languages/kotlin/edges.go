package kotlin

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// emitDeferredCalls emits deferred collection of call edges.
func (h *KtHandler) emitDeferredCalls(em *tsemitter.NodeEmitter, tenv typeEnv, aliases kotlinAliasMap, calls []kotlinDeferredCall) {
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, call := range calls {
		callerID := findEnclosingFunc(funcRanges, call.line)
		if callerID == "" {
			continue
		}
		if call.isDynamic {
			h.emitKotlinDynamicCall(em, call, callerID)
			continue
		}
		if call.isConstructor {
			toNode := basetypes.ToNode{Name: call.name, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindType, IsResolved: false, ArgCount: kotlinArgCountByName(result, callerID, call.name)}
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: map[string]any{basetypes.MetaIsConstructor: true}})
			result.AddEdge(edge)
			continue
		}
		toNode := basetypes.ToNode{TypeName: "*", Method: call.name, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindMethod, IsResolved: false}
		toNode.ArgCount = kotlinArgCountByName(result, callerID, call.name)
		if !call.isMember {
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node})
			result.AddEdge(edge)
			continue
		}
		if call.receiverType != "" {
			meta := map[string]any{}
			basetypes.StampReceiverTypeEvidence(meta, result, call.receiverType, basetypes.ReceiverEvidenceTyped)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		if recvType, ok := tenv[call.receiver]; ok {
			meta := map[string]any{}
			basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceTyped)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		if recvType := kotlinReceiverRootType(call.receiver, aliases); recvType != "" && kotlinLooksLikeTypeName(recvType) {
			meta := map[string]any{basetypes.MetaDispatch: basetypes.MetaDispatchStatic}
			basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceExplicit)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node})
		result.AddEdge(edge)
	}
}

// emitDeferredReads emits deferred collection of field read edges.
func (h *KtHandler) emitDeferredReads(em *tsemitter.NodeEmitter, tenv typeEnv, aliases kotlinAliasMap, reads []kotlinDeferredRead, calls []kotlinDeferredCall) {
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, read := range reads {
		isCallTarget := false
		for _, call := range calls {
			if call.isMember && call.line == read.line && call.name == read.name {
				isCallTarget = true
				break
			}
		}
		if isCallTarget {
			continue
		}
		callerID := findEnclosingFunc(funcRanges, read.line)
		if callerID == "" {
			continue
		}
		if recvType, ok := tenv[read.receiver]; ok {
			toNode := h.kotlinFieldTarget(result, recvType, read.receiver, read.name)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, Line: read.line, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
			result.AddEdge(edge)
			continue
		}
		recvType := resolveKotlinTypeName(read.receiver, aliases)
		toNode := h.kotlinFieldTarget(result, recvType, read.receiver, read.name)
		meta := map[string]any{basetypes.MetaReceiverType: recvType}
		if recvType != "" && kotlinLooksLikeTypeName(recvType) {
			meta[basetypes.MetaDispatch] = basetypes.MetaDispatchStatic
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, Line: read.line, Meta: meta})
		result.AddEdge(edge)
	}
}

// emitDeferredWrites emits deferred collection of field write edges.
func (h *KtHandler) emitDeferredWrites(em *tsemitter.NodeEmitter, tenv typeEnv, aliases kotlinAliasMap, writes []kotlinDeferredWrite) {
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, write := range writes {
		callerID := findEnclosingFunc(funcRanges, write.line)
		if callerID == "" {
			continue
		}
		if recvType, ok := tenv[write.receiver]; ok {
			toNode := h.kotlinFieldTarget(result, recvType, write.receiver, write.name)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeWrites, Line: write.line, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
			result.AddEdge(edge)
			continue
		}
		recvType := resolveKotlinTypeName(write.receiver, aliases)
		toNode := h.kotlinFieldTarget(result, recvType, write.receiver, write.name)
		meta := map[string]any{basetypes.MetaReceiverType: recvType}
		if recvType != "" && kotlinLooksLikeTypeName(recvType) {
			meta[basetypes.MetaDispatch] = basetypes.MetaDispatchStatic
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeWrites, Line: write.line, Meta: meta})
		result.AddEdge(edge)
	}
}

// kotlinFieldTarget keeps property access targets in the field namespace. The
// resolver may later bind an unresolved target by receiver and name, while the
// parser can resolve fields already declared in the same file immediately.
func (h *KtHandler) kotlinFieldTarget(result *basetypes.ExtractionResult, receiverType, receiver, fieldName string) basetypes.ToNode {
	if result != nil && receiverType != "" {
		for _, node := range result.Nodes {
			if node == nil || node.Kind != basetypes.KindField || node.Name != fieldName {
				continue
			}
			owner, _ := node.Meta[basetypes.MetaReceiver].(string)
			if owner == receiverType {
				return basetypes.ToNode{ID: node.ID, IsResolved: true}
			}
		}
	}
	name := fieldName
	if receiverType == "" {
		name = receiver + "." + fieldName
	}
	return basetypes.ToNode{
		Name:       name,
		TypeName:   receiverType,
		Language:   basetypes.LanguageKotlin,
		NodeKind:   basetypes.KindField,
		IsResolved: false,
	}
}

func kotlinLooksLikeTypeName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	runes := []rune(name)
	if len(runes) == 0 {
		return false
	}
	return unicode.IsUpper(runes[0])
}
