package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

func (h *RustHandler) emitRustDeferredCalls(em *basetypes.NodeEmitter, tenv typeEnv, aliases rustAliasMap, calls []rustDeferredCall) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	methodIndex := h.buildRustMethodIndex(result)
	for _, c := range calls {
		callerID := findEnclosingRustFunc(funcRanges, c.line)
		if callerID == "" {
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
					edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
					edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
					result.AddEdge(edge)
					continue
				}
			}
			toNode := basetypes.ToNode{TypeName: "*", Method: c.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindMethod, IsResolved: false}
			toNode.ArgCount = rustArgCountByName(result, c.name)
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType, basetypes.MetaRustRecv: c.receiver}
			result.AddEdge(edge)
			continue
		}
		target, meta := h.buildRustPathCallTarget(result, methodIndex, aliases, c)
		edge := basetypes.MakeEdge(callerID, target, basetypes.EdgeCalls, filePath, c.line)
		if len(meta) > 0 {
			edge.Meta = meta
		}
		result.AddEdge(edge)
	}
}

func (h *RustHandler) buildRustPathCallTarget(result *basetypes.ExtractionResult, methodIndex rustMethodIndex, aliases rustAliasMap, call rustDeferredCall) (basetypes.ToNode, map[string]any) {
	if call.path != "" && strings.Contains(call.path, "::") {
		receiverType, methodName := splitRustPathReceiverAndMethod(resolveRustTypeAlias(call.path, aliases))
		if receiverType != "" && methodName != "" {
			if methodID := findRustMethodNodeID(methodIndex, receiverType, methodName); methodID != "" {
				return basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: rustMethodArgCount(result, methodID)}, map[string]any{basetypes.MetaReceiverType: receiverType, basetypes.MetaRustPath: call.path}
			}
		}
		toNode := basetypes.ToNode{Name: call.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: rustArgCountByName(result, call.name)}
		return toNode, map[string]any{basetypes.MetaRustPath: call.path}
	}
	toNode := basetypes.ToNode{Name: call.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: rustArgCountByName(result, call.name)}
	return toNode, nil
}

func (h *RustHandler) emitRustDeferredReads(em *basetypes.NodeEmitter, tenv typeEnv, reads []rustDeferredRead) {
	filePath := em.FilePath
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
			edge := &basetypes.Edge{
				From:       callerID,
				To:         fieldID,
				Kind:       basetypes.EdgeReads,
				SourceFile: filePath,
				Line:       r.line,
				Meta:       map[string]any{basetypes.MetaReceiverType: recvType},
			}
			result.AddEdge(edge)
			continue
		}
		receiver := r.receiver
		if recvType != "" {
			receiver = recvType
		}
		edge := &basetypes.Edge{
			From:       callerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: r.field, TypeName: receiver, IsResolved: false}, em.Context),
			Kind:       basetypes.EdgeReads,
			SourceFile: filePath,
			Line:       r.line,
		}
		if recvType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredWrites(em *basetypes.NodeEmitter, tenv typeEnv, writes []rustDeferredWrite) {
	filePath := em.FilePath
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
			edge := &basetypes.Edge{
				From:       callerID,
				To:         fieldID,
				Kind:       basetypes.EdgeWrites,
				SourceFile: filePath,
				Line:       w.line,
				Meta:       map[string]any{basetypes.MetaReceiverType: recvType},
			}
			result.AddEdge(edge)
			continue
		}
		receiver := w.receiver
		if recvType != "" {
			receiver = recvType
		}
		edge := &basetypes.Edge{
			From:       callerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: w.field, TypeName: receiver, IsResolved: false}, em.Context),
			Kind:       basetypes.EdgeWrites,
			SourceFile: filePath,
			Line:       w.line,
		}
		if recvType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredIndexReads(em *basetypes.NodeEmitter, tenv typeEnv, indexReads []rustDeferredRead) {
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
		// unresolved 兜底：tenv 无法解析类型时仍生成读取边
		edge := &basetypes.Edge{
			From: callerID,
			To:   basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: r.field, TypeName: r.receiver + "[]", IsResolved: false}, em.Context),
			Kind: basetypes.EdgeReads, SourceFile: filePath, Line: r.line,
		}
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredIndexWrites(em *basetypes.NodeEmitter, tenv typeEnv, indexWrites []rustDeferredWrite) {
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
		// unresolved 兜底：tenv 无法解析类型时仍生成写入边
		edgeWrites := &basetypes.Edge{
			From: callerID,
			To:   basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: w.field, TypeName: w.receiver + "[]", IsResolved: false}, em.Context),
			Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: w.line,
		}
		result.AddEdge(edgeWrites)
	}
}

// resolveRustRecvType 解析接收者类型：优先 tenv，其次 self 解析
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
