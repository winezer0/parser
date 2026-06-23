package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

func emitRustDeferredCalls(em *basetypes.NodeEmitter, tenv typeEnv, aliases rustAliasMap, calls []rustDeferredCall) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildRustFuncRanges(result)
	methodIndex := buildRustMethodIndex(result)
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
					edge := basetypes.MakeEdge(
						basetypes.NodeString(callerID),
						basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: rustMethodArgCount(result, methodID)},
						basetypes.EdgeCalls,
						filePath,
						c.line,
					)
					edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
					result.Edges = append(result.Edges, edge)
					continue
				}
			}
			toNode := langutils.BuildMemberToNode("*", c.name, basetypes.LanguageRust)
			toNode.ArgCount = rustArgCountByName(result, c.name)
			edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, c.line)
			if recvType != "" {
				edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
			}
			result.Edges = append(result.Edges, edge)
			continue
		}
		target, meta := buildRustPathCallTarget(result, methodIndex, aliases, c)
		edge := basetypes.MakeEdge(
			basetypes.NodeString(callerID),
			target,
			basetypes.EdgeCalls,
			filePath,
			c.line,
		)
		if len(meta) > 0 {
			edge.Meta = meta
		}
		result.Edges = append(result.Edges, edge)
	}
}

func buildRustPathCallTarget(result *basetypes.ExtractionResult, methodIndex rustMethodIndex, aliases rustAliasMap, call rustDeferredCall) (basetypes.ToNode, map[string]any) {
	if call.path != "" && strings.Contains(call.path, "::") {
		receiverType, methodName := splitRustPathReceiverAndMethod(resolveRustTypeAlias(call.path, aliases))
		if receiverType != "" && methodName != "" {
			if methodID := findRustMethodNodeID(methodIndex, receiverType, methodName); methodID != "" {
				return basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: rustMethodArgCount(result, methodID)}, map[string]any{basetypes.MetaReceiverType: receiverType}
			}
		}
		toNode := langutils.BuildSymbolToNode(call.name, basetypes.LanguageRust, basetypes.KindFunction)
		toNode.ArgCount = rustArgCountByName(result, call.name)
		return toNode, map[string]any{basetypes.MetaRustPath: call.path}
	}
	toNode := langutils.BuildSymbolToNode(call.name, basetypes.LanguageRust, basetypes.KindFunction)
	toNode.ArgCount = rustArgCountByName(result, call.name)
	return toNode, nil
}

func emitRustDeferredReads(em *basetypes.NodeEmitter, tenv typeEnv, reads []rustDeferredRead) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildRustFuncRanges(result)
	for _, r := range reads {
		callerID := findEnclosingRustFunc(funcRanges, r.line)
		if callerID == "" {
			continue
		}
		recvType := resolveRustRecvType(tenv, result, callerID, r.receiver)
		fieldID := findRustFieldNodeID(result, recvType, r.field)
		if fieldID != "" {
			result.Edges = append(result.Edges, &basetypes.Edge{
				From:       basetypes.NodeString(callerID),
				To:         fieldID,
				Kind:       basetypes.EdgeReads,
				SourceFile: filePath,
				Line:       r.line,
				Meta:       map[string]any{basetypes.MetaReceiverType: recvType},
			})
			continue
		}
		targetName := r.receiver + "." + r.field
		if recvType != "" {
			targetName = recvType + "." + r.field
		}
		edge := &basetypes.Edge{
			From:       basetypes.NodeString(callerID),
			To:         basetypes.MakeToNodeUNRESOLVED(targetName).ToNodeID(),
			Kind:       basetypes.EdgeReads,
			SourceFile: filePath,
			Line:       r.line,
		}
		if recvType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		result.Edges = append(result.Edges, edge)
	}
}

func emitRustDeferredWrites(em *basetypes.NodeEmitter, tenv typeEnv, writes []rustDeferredWrite) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildRustFuncRanges(result)
	for _, w := range writes {
		callerID := findEnclosingRustFunc(funcRanges, w.line)
		if callerID == "" {
			continue
		}
		recvType := resolveRustRecvType(tenv, result, callerID, w.receiver)
		fieldID := findRustFieldNodeID(result, recvType, w.field)
		if fieldID != "" {
			result.Edges = append(result.Edges, &basetypes.Edge{
				From:       basetypes.NodeString(callerID),
				To:         fieldID,
				Kind:       basetypes.EdgeWrites,
				SourceFile: filePath,
				Line:       w.line,
				Meta:       map[string]any{basetypes.MetaReceiverType: recvType},
			})
			continue
		}
		targetName := w.receiver + "." + w.field
		if recvType != "" {
			targetName = recvType + "." + w.field
		}
		edge := &basetypes.Edge{
			From:       basetypes.NodeString(callerID),
			To:         basetypes.MakeToNodeUNRESOLVED(targetName).ToNodeID(),
			Kind:       basetypes.EdgeWrites,
			SourceFile: filePath,
			Line:       w.line,
		}
		if recvType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		result.Edges = append(result.Edges, edge)
	}
}

func emitRustDeferredIndexReads(em *basetypes.NodeEmitter, tenv typeEnv, indexReads []rustDeferredRead) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildRustFuncRanges(result)
	for _, r := range indexReads {
		callerID := findEnclosingRustFunc(funcRanges, r.line)
		if callerID == "" {
			continue
		}
		recvType, ok := tenv[r.receiver]
		if !ok || recvType == "" {
			continue
		}
		toTarget := string(basetypes.MakeToNodeUNRESOLVED(recvType + "[]").ToNodeID())
		edge := &basetypes.Edge{
			From: basetypes.NodeString(callerID), To: basetypes.NodeString(toTarget),
			Kind: basetypes.EdgeReads, SourceFile: filePath, Line: r.line,
		}
		result.Edges = append(result.Edges, edge)
	}
}

func emitRustDeferredIndexWrites(em *basetypes.NodeEmitter, tenv typeEnv, indexWrites []rustDeferredWrite) {
	filePath := em.FilePath
	result := em.Result
	funcRanges := buildRustFuncRanges(result)
	for _, w := range indexWrites {
		callerID := findEnclosingRustFunc(funcRanges, w.line)
		if callerID == "" {
			continue
		}
		recvType, ok := tenv[w.receiver]
		if !ok || recvType == "" {
			continue
		}
		toTarget := string(basetypes.MakeToNodeUNRESOLVED(recvType + "[]").ToNodeID())
		edge := &basetypes.Edge{
			From: basetypes.NodeString(callerID), To: basetypes.NodeString(toTarget),
			Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: w.line,
		}
		result.Edges = append(result.Edges, edge)
	}
}

// resolveRustRecvType 解析接收者类型：优先 tenv，其次 self 解析
func resolveRustRecvType(tenv typeEnv, result *basetypes.ExtractionResult, callerID string, receiver string) string {
	if recvType, ok := tenv[receiver]; ok && recvType != "" {
		return recvType
	}
	if receiver != "self" {
		return ""
	}
	for _, n := range result.Nodes {
		if string(n.ID) == callerID {
			if recv, ok := n.Meta[basetypes.MetaReceiver]; ok {
				if s, ok := recv.(string); ok {
					return s
				}
			}
		}
	}
	return ""
}

func findRustFieldNodeID(result *basetypes.ExtractionResult, receiverType string, fieldName string) basetypes.NodeString {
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
