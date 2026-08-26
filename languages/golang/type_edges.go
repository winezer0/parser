package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// resolveTypeToNode constructs a type reference ToNode, giving priority to matching the resolved node of the current file.
// When referring to the same file, try to use the exact node ID (including the complete file location), and fall back to the constructor for cross-file/unknown types.
func (h *GoHandler) resolveTypeToNode(typeName, pkg, filePath string, em *tsemitter.NodeEmitter) basetypes.ToNode {
	if filePath != "" {
		nodes := em.Result.Nodes
		if em.Result.FileFactIndex != nil {
			nodes = em.Result.FileFactIndex.TypesNamed(typeName)
		}
		for _, n := range nodes {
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

// emitTypeRefEdge emit type reference edge (using ToNode)
func (h *GoHandler) emitTypeRefEdge(callerID, typeName, pkg, filePath string, line int, kind basetypes.EdgeKind, em *tsemitter.NodeEmitter) {
	toNode := h.resolveTypeToNode(typeName, pkg, filePath, em)
	edge := basetypes.MakeEdge(callerID, toNode, kind, filePath, line)
	goTypeEdgeClassification(pkg, toNode).ApplyToEdge(edge)
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// emitInstantiatesEdge emits instantiated edges (using ToNode)
func (h *GoHandler) emitInstantiatesEdge(callerID, typeName, pkg, filePath string, line int, em *tsemitter.NodeEmitter) {
	toNode := h.resolveTypeToNode(typeName, pkg, filePath, em)
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeInstantiates, filePath, line)
	goTypeEdgeClassification(pkg, toNode).ApplyToEdge(edge)
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// emitValueRefEdge emit value reference edge (using ToNode)
// Automatically fill in receiver_type based on tenv when meta is empty
func (h *GoHandler) emitValueRefEdge(callerID, fieldName, filePath string, line int, kind basetypes.EdgeKind, meta map[string]any, tenv typeEnv, em *tsemitter.NodeEmitter) {
	toNode := basetypes.ToNode{
		Name:     fieldName,
		NodeKind: basetypes.KindField,
	}
	if meta == nil {
		meta = map[string]any{}
	}
	edge := basetypes.MakeEdgeWithMeta(callerID, toNode, kind, filePath, line, meta)
	edge.TargetModuleClass = basetypes.ModuleLocalProject
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// resolveReceiverType Find receiver type from tenv
func resolveReceiverType(receiver string, tenv typeEnv) string {
	if tenv == nil || receiver == "" {
		return ""
	}
	if t, ok := tenv[receiver]; ok {
		return t
	}
	return ""
}

// resolveReceiverTypeWithParams first searches from paramsByFunc (method parameters/receiver),
// Then search from tenv (file-level variable)
func resolveReceiverTypeWithParams(receiver string, tenv typeEnv, paramsByFunc map[string]typeEnv, callerID string) string {
	if receiver == "" {
		return ""
	}
	// Check method parameters/receiver first
	if callerID != "" {
		if scope, ok := paramsByFunc[callerID]; ok {
			if t, ok := scope[receiver]; ok {
				return t
			}
		}
	}
	// Check file-level tenv again
	return resolveReceiverType(receiver, tenv)
}

func goTypeEdgeClassification(pkg string, toNode basetypes.ToNode) basetypes.TargetClassification {
	if toNode.IsResolved {
		return basetypes.TargetClassification{State: basetypes.ResolutionResolved}
	}
	if pkg != "" {
		return basetypes.ImportTargetClassification(basetypes.ModuleUnknown)
	}
	return basetypes.UnresolvedTargetClassification()
}
