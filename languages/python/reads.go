package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"

	sitter "github.com/winezer0/parser/tsitter"
)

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
	if parent.Type() == "assignment" || parent.Type() == "augmented_assignment" {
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
	if result == nil {
		return ""
	}
	if result.FileAnalysisIndex != nil {
		return result.FileAnalysisIndex.Receiver(callerID)
	}

	for _, n := range result.Nodes {
		if n == nil {
			continue
		}

		if n.ID == callerID {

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

// emitPythonReads traverses attribute access nodes (read context), emits EdgeReads edges
func (h *PyHandler) emitPythonReads(em *tsemitter.NodeEmitter, src []byte, tenv typeEnv) {

	filePath := em.FilePath

	result := em.Result

	root := em.Root

	if root == nil {

		return

	}

	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)

	walkPyTree(root, func(node *sitter.Node) {

		if node.Type() != "attribute" {

			return

		}

		if isPyCallTarget(node) || isPyWriteContext(node) {

			return // Skip call targets and write contexts; only handle reads here.

		}

		expr := pyCapturePropExpr(node, src)

		if expr.name == "" {

			return

		}

		callerID := funcRangeIndex.FindEnclosingFunc(expr.line)

		if callerID == "" {

			return

		}

		h.emitPyPropEdge(filePath, result, callerID, expr, basetypes.EdgeReads, tenv, em.Context)

	})

}

// emitPythonWrites traverses attribute access nodes (write context), emits EdgeWrites edges
func (h *PyHandler) emitPythonWrites(em *tsemitter.NodeEmitter, src []byte, tenv typeEnv) {

	filePath := em.FilePath

	result := em.Result

	root := em.Root

	if root == nil {

		return

	}

	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)

	walkPyTree(root, func(node *sitter.Node) {

		if node.Type() != "attribute" {

			return

		}

		if isPyCallTarget(node) || !isPyWriteContext(node) {

			return // skip call targets and non-write contexts, only handle write operations
		}

		expr := pyCapturePropExpr(node, src)

		if expr.name == "" {

			return

		}

		callerID := funcRangeIndex.FindEnclosingFunc(expr.line)

		if callerID == "" {

			return

		}

		h.emitPyPropEdge(filePath, result, callerID, expr, basetypes.EdgeWrites, tenv, em.Context)

	})

}

// pyCapturePropExpr extracts the object name and attribute name from an attribute access node.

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

		name: name,

		objName: objName,

		line: int(node.StartPoint().Row) + 1,
	}

}

// emitPyPropEdge emits read-write edges based on property expression and edge type
func (h *PyHandler) emitPyPropEdge(filePath string, result *basetypes.ExtractionResult, callerID string, expr pythonDeferredPropExpr, kind basetypes.EdgeKind, tenv typeEnv, pc *basetypes.ParserContext) {

	receiverType := resolvePyReceiverType(expr.objName, callerID, tenv, result)

	recv := expr.objName

	if receiverType != "" {

		recv = receiverType

	}

	toTarget := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, IsResolved: false}, pc)

	edge := &basetypes.Edge{

		Kind: kind,

		SourceFile: filePath,

		Line: expr.line,

		From: callerID,

		To: toTarget,
	}

	if receiverType != "" {

		edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}

	}

	result.AddEdge(edge)

}
