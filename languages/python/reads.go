package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyFieldAccess 遍历属性访问（obj.attr），发射 EdgeReads / EdgeWrites 边
func emitPyFieldAccess(em *basetypes.NodeEmitter, src []byte, root *sitter.Node, tenv typeEnv) {
	filePath := em.FilePath
	result := em.Result
	if root == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(result)
	walkPyTree(root, func(node *sitter.Node) {
		if node.Type() != "attribute" {
			return
		}
		if isPyCallTarget(node) {
			return
		}
		isWrite := isPyWriteContext(node)
		receiverNode := node.ChildByFieldName("object")
		nameNode := node.ChildByFieldName("attribute")
		if receiverNode == nil || nameNode == nil {
			return
		}
		receiver := strings.TrimSpace(receiverNode.Content(src))
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			return
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, int(node.StartPoint().Row)+1)
		if callerID == "" {
			return
		}
		receiverType := resolvePyReceiverType(receiver, callerID, tenv, result)
		toTarget := string(basetypes.MakeToNodeUNRESOLVED(receiver + "." + name).ToNodeID())
		if receiverType != "" {
			toTarget = string(basetypes.MakeToNodeUNRESOLVED(receiverType + "." + name).ToNodeID())
		}
		line := int(node.StartPoint().Row) + 1
		edge := &basetypes.Edge{
			From:       basetypes.NodeString(callerID),
			To:         basetypes.NodeString(toTarget),
			Kind:       basetypes.EdgeReads,
			SourceFile: filePath,
			Line:       line,
		}
		if isWrite {
			edge.Kind = basetypes.EdgeWrites
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.Edges = append(result.Edges, edge)
	})
}

func isPyCallTarget(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	parent := node.Parent()
	if parent == nil || parent.Type() != "call" {
		return false
	}
	fn := parent.ChildByFieldName("function")
	return fn != nil && fn.Equal(node)
}

func isPyWriteContext(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return false
	}
	if parent.Type() == "assignment" {
		left := parent.ChildByFieldName("left")
		return left != nil && left.Equal(node)
	}
	if parent.Type() == "augmented_assignment" {
		left := parent.ChildByFieldName("left")
		return left != nil && left.Equal(node)
	}
	return false
}

func walkPyTree(node *sitter.Node, visit func(*sitter.Node)) {
	if node == nil {
		return
	}
	visit(node)
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkPyTree(node.NamedChild(i), visit)
	}
}

func resolvePyReceiverType(receiver string, callerID string, tenv typeEnv, result *basetypes.ExtractionResult) string {
	if receiver == "self" || receiver == "cls" {
		return pyCallerReceiverType(callerID, result)
	}
	if t, ok := tenv[receiver]; ok {
		return t
	}
	return ""
}

func pyCallerReceiverType(callerID string, result *basetypes.ExtractionResult) string {
	for _, n := range result.Nodes {
		if string(n.ID) == callerID {
			if r, ok := n.Meta[basetypes.MetaReceiver]; ok {
				if s, ok := r.(string); ok {
					return s
				}
			}
			return ""
		}
	}
	return ""
}

// emitPythonReads 遍历属性访问节点（读取上下文），发射 EdgeReads 边
func emitPythonReads(em *basetypes.NodeEmitter, src []byte, root *sitter.Node, tenv typeEnv) {
	filePath := em.FilePath
	result := em.Result
	if root == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(result)
	walkPyTree(root, func(node *sitter.Node) {
		if node.Type() != "attribute" {
			return
		}
		if isPyCallTarget(node) || isPyWriteContext(node) {
			return // 跳过调用目标和写入上下文，仅处理读取
		}
		expr := pyCapturePropExpr(node, src)
		if expr.name == "" {
			return
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			return
		}
		emitPyPropEdge(filePath, result, callerID, expr, basetypes.EdgeReads, tenv)
	})
}

// emitPythonWrites 遍历属性访问节点（写入上下文），发射 EdgeWrites 边
func emitPythonWrites(em *basetypes.NodeEmitter, src []byte, root *sitter.Node, tenv typeEnv) {
	filePath := em.FilePath
	result := em.Result
	if root == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(result)
	walkPyTree(root, func(node *sitter.Node) {
		if node.Type() != "attribute" {
			return
		}
		if isPyCallTarget(node) || !isPyWriteContext(node) {
			return // 跳过调用目标和非写入上下文，仅处理写入
		}
		expr := pyCapturePropExpr(node, src)
		if expr.name == "" {
			return
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			return
		}
		emitPyPropEdge(filePath, result, callerID, expr, basetypes.EdgeWrites, tenv)
	})
}

// pyCapturePropExpr 从属性访问节点中提取对象名和属性名
func pyCapturePropExpr(node *sitter.Node, src []byte) pythonDeferredPropExpr {
	objName := ""
	if objNode := node.ChildByFieldName("object"); objNode != nil {
		objName = strings.TrimSpace(objNode.Content(src))
	}
	name := ""
	if nameNode := node.ChildByFieldName("attribute"); nameNode != nil {
		name = strings.TrimSpace(nameNode.Content(src))
	}
	return pythonDeferredPropExpr{
		name:    name,
		objName: objName,
		line:    int(node.StartPoint().Row) + 1,
	}
}

// emitPyPropEdge 根据属性表达式和边类型发射读写边
func emitPyPropEdge(filePath string, result *basetypes.ExtractionResult, callerID string, expr pythonDeferredPropExpr, kind basetypes.EdgeKind, tenv typeEnv) {
	receiverType := resolvePyReceiverType(expr.objName, callerID, tenv, result)
	toTarget := string(basetypes.MakeToNodeUNRESOLVED(expr.objName + "." + expr.name).ToNodeID())
	if receiverType != "" {
		toTarget = string(basetypes.MakeToNodeUNRESOLVED(receiverType + "." + expr.name).ToNodeID())
	}
	edge := &basetypes.Edge{
		Kind:       kind,
		SourceFile: filePath,
		Line:       expr.line,
		From:       basetypes.NodeString(callerID),
		To:         basetypes.NodeString(toTarget),
	}
	if receiverType != "" {
		edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	}
	result.Edges = append(result.Edges, edge)
}
