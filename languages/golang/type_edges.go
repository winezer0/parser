package golang

import (
	"github.com/winezer0/parser/basetypes"
)

// resolveTypeToNode 构造类型引用 ToNode，优先匹配当前文件已解析节点。
// 同文件引用时尽量使用精确节点 ID（含完整文件位置），跨文件/未知类型回退到构造器。
func (h *GoHandler) resolveTypeToNode(typeName, pkg, filePath string, em *basetypes.NodeEmitter) basetypes.ToNode {
	if filePath != "" {
		for _, n := range em.Result.Nodes {
			if n.Kind == basetypes.KindType && n.Name == typeName && n.FilePath == filePath {
				return basetypes.ToNode{ID: n.ID, IsResolved: true}
			}
		}
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageGo, IsResolved: false}
	if pkg != "" {
		toNode.PkgName = pkg
	}
	return toNode
}

// emitTypeRefEdge 发射类型引用边（使用 ToNode）
func (h *GoHandler) emitTypeRefEdge(callerID, typeName, pkg, filePath string, line int, kind basetypes.EdgeKind, em *basetypes.NodeEmitter) {
	toNode := h.resolveTypeToNode(typeName, pkg, filePath, em)
	edge := basetypes.MakeEdge(callerID, toNode, kind, filePath, line)
	edge.Source = goTypeEdgeSource(pkg, toNode)
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdgeObj(edge))
}

// emitInstantiatesEdge 发射实例化边（使用 ToNode）
func (h *GoHandler) emitInstantiatesEdge(callerID, typeName, pkg, filePath string, line int, em *basetypes.NodeEmitter) {
	toNode := h.resolveTypeToNode(typeName, pkg, filePath, em)
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeInstantiates, filePath, line)
	edge.Source = goTypeEdgeSource(pkg, toNode)
	em.Result.AddEdge(em.PrepareEdgeObj(edge))
}

// emitValueRefEdge 发射值引用边（使用 ToNode）
// meta 为空时自动根据 tenv 填充 receiver_type
func (h *GoHandler) emitValueRefEdge(callerID, fieldName, filePath string, line int, kind basetypes.EdgeKind, meta map[string]any, tenv typeEnv, em *basetypes.NodeEmitter) {
	toNode := basetypes.ToNode{
		Name:     fieldName,
		NodeKind: basetypes.KindField,
	}
	if meta == nil {
		meta = map[string]any{}
	}
	edge := basetypes.MakeEdgeWithMeta(callerID, toNode, kind, filePath, line, meta)
	edge.Source = basetypes.SourceLocal
	em.Result.AddEdge(em.PrepareEdgeObj(edge))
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

func goTypeEdgeSource(pkg string, toNode basetypes.ToNode) string {
	if toNode.IsResolved {
		return ""
	}
	if pkg != "" {
		return basetypes.SourceImport
	}
	return basetypes.SourceUnknown
}
