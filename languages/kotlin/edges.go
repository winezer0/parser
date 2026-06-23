package kotlin

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// emitDeferredCalls 发射延迟收集的调用边。
func (h *KtHandler) emitDeferredCalls(em *basetypes.NodeEmitter, tenv typeEnv, aliases kotlinAliasMap, calls []kotlinDeferredCall) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, call := range calls {
		callerID := findEnclosingFunc(funcRanges, call.line)
		if callerID == "" {
			continue
		}
		if call.isConstructor {
			toNode := langutils.BuildSymbolToNode(call.name, basetypes.LanguageKotlin, basetypes.KindType)
			toNode.ArgCount = kotlinArgCountByName(result, callerID, call.name)
			edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, call.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			result.Edges = append(result.Edges, edge)
			continue
		}
		toNode := langutils.BuildMemberToNode("*", call.name, basetypes.LanguageKotlin)
		toNode.ArgCount = kotlinArgCountByName(result, callerID, call.name)
		edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, call.line)
		if !call.isMember {
			result.Edges = append(result.Edges, edge)
			continue
		}
		if recvType, ok := tenv[call.receiver]; ok {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
			result.Edges = append(result.Edges, edge)
			continue
		}
		if recvType := resolveKotlinTypeName(call.receiver, aliases); recvType != "" && kotlinLooksLikeTypeName(recvType) {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType, basetypes.MetaDispatch: "static"}
		}
		result.Edges = append(result.Edges, edge)
	}
}

// emitDeferredReads 发射延迟收集的字段读取边。
func (h *KtHandler) emitDeferredReads(em *basetypes.NodeEmitter, tenv typeEnv, aliases kotlinAliasMap, reads []kotlinDeferredRead) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, read := range reads {
		callerID := findEnclosingFunc(funcRanges, read.line)
		if callerID == "" {
			continue
		}
		if recvType, ok := tenv[read.receiver]; ok {
			edge := basetypes.MakeEdge(
				basetypes.NodeString(callerID),
				langutils.BuildMemberToNode(recvType, read.name, basetypes.LanguageKotlin),
				basetypes.EdgeReads,
				filePath,
				read.line,
			)
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
			result.Edges = append(result.Edges, edge)
			continue
		}
		recvType := resolveKotlinTypeName(read.receiver, aliases)
		if !kotlinLooksLikeTypeName(recvType) {
			continue
		}
		edge := basetypes.MakeEdge(
			basetypes.NodeString(callerID),
			langutils.BuildMemberToNode(recvType, read.name, basetypes.LanguageKotlin),
			basetypes.EdgeReads,
			filePath,
			read.line,
		)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType, basetypes.MetaDispatch: "static"}
		result.Edges = append(result.Edges, edge)
	}
}

// emitDeferredWrites 发射延迟收集的字段写入边。
func (h *KtHandler) emitDeferredWrites(em *basetypes.NodeEmitter, tenv typeEnv, aliases kotlinAliasMap, writes []kotlinDeferredWrite) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, write := range writes {
		callerID := findEnclosingFunc(funcRanges, write.line)
		if callerID == "" {
			continue
		}
		if recvType, ok := tenv[write.receiver]; ok {
			edge := basetypes.MakeEdge(
				basetypes.NodeString(callerID),
				langutils.BuildMemberToNode(recvType, write.name, basetypes.LanguageKotlin),
				basetypes.EdgeWrites,
				filePath,
				write.line,
			)
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
			result.Edges = append(result.Edges, edge)
			continue
		}
		recvType := resolveKotlinTypeName(write.receiver, aliases)
		if !kotlinLooksLikeTypeName(recvType) {
			continue
		}
		edge := basetypes.MakeEdge(
			basetypes.NodeString(callerID),
			langutils.BuildMemberToNode(recvType, write.name, basetypes.LanguageKotlin),
			basetypes.EdgeWrites,
			filePath,
			write.line,
		)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType, basetypes.MetaDispatch: "static"}
		result.Edges = append(result.Edges, edge)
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
