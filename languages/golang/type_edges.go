package golang

import (
	"github.com/winezer0/parser/basetypes"
)

// resolveTypeToNode 构造类型引用 ToNode，优先匹配当前文件已解析节点。
// 同文件引用时尽量使用精确节点 ID（含完整文件位置），跨文件/未知类型回退到构造器。
func resolveTypeToNode(typeName, pkg, filePath string, result *basetypes.ExtractionResult) basetypes.ToNode {
	if filePath != "" {
		for _, n := range result.Nodes {
			if n.Kind == basetypes.KindType && n.Name == typeName && n.FilePath == filePath {
				return basetypes.ToNode{ID: n.ID, IsResolved: true}
			}
		}
	}
	toNode := basetypes.MakeToNodeTYPE("", typeName, "")
	if pkg != "" {
		toNode.Package = pkg
		toNode.PrefixType = basetypes.PrefixTypeExt
	}
	return toNode
}

// emitTypeRefEdge 发射类型引用边（使用 ToNode）
func emitTypeRefEdge(callerID, typeName, pkg, filePath string, line int, kind basetypes.EdgeKind, result *basetypes.ExtractionResult) {
	toNode := resolveTypeToNode(typeName, pkg, filePath, result)
	edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, kind, filePath, line)
	edge.Origin = basetypes.OriginASTInferred
	result.Edges = append(result.Edges, edge)
}

// emitInstantiatesEdge 发射实例化边（使用 ToNode）
func emitInstantiatesEdge(callerID, typeName, pkg, filePath string, line int, result *basetypes.ExtractionResult) {
	toNode := resolveTypeToNode(typeName, pkg, filePath, result)
	edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeInstantiates, filePath, line)
	result.Edges = append(result.Edges, edge)
}

// emitValueRefEdge 发射值引用边（使用 ToNode）
// meta 为空时自动根据 tenv 填充 receiver_type
func emitValueRefEdge(callerID, fieldName, filePath string, line int, kind basetypes.EdgeKind, meta map[string]any, tenv typeEnv, result *basetypes.ExtractionResult) {
	toNode := basetypes.ToNode{
		Name:       fieldName,
		NodeKind:   basetypes.KindField,
		PrefixType: basetypes.PrefixTypeLocal,
	}
	if meta == nil {
		meta = map[string]any{}
	}
	edge := basetypes.MakeEdgeWithMeta(basetypes.NodeString(callerID), toNode, kind, filePath, line, meta)
	result.Edges = append(result.Edges, edge)
}

// resolveReceiverType 从 tenv 中查找接收器类型
func resolveReceiverType(receiver string, tenv typeEnv) string {
	if tenv == nil || receiver == "" {
		return ""
	}
	if t, ok := tenv[receiver]; ok {
		return t
	}
	return ""
}

// resolveReceiverTypeWithParams 先从 paramsByFunc（方法参数/接收器）查找，
// 再从 tenv（文件级变量）查找
func resolveReceiverTypeWithParams(receiver string, tenv typeEnv, paramsByFunc map[string]typeEnv, callerID string) string {
	if receiver == "" {
		return ""
	}
	// 先查方法参数/接收器
	if callerID != "" {
		if scope, ok := paramsByFunc[callerID]; ok {
			if t, ok := scope[receiver]; ok {
				return t
			}
		}
	}
	// 再查文件级 tenv
	return resolveReceiverType(receiver, tenv)
}
