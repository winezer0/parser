package python

import (
	"strings"
	"unicode"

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
	for current := node; current != nil; {
		parent := current.Parent()
		if parent == nil {
			return false
		}
		if parent.Type() == "assignment" || parent.Type() == "augmented_assignment" || parent.Type() == "for_statement" {
			left := parent.ChildByFieldName("left")
			return left != nil && left.Equal(current)
		}
		// Only destructuring wrappers carry a write target upward. An attribute
		// inside another attribute remains a receiver read.
		switch parent.Type() {
		case "tuple", "list", "parenthesized_expression", "pattern_list", "tuple_pattern", "list_pattern", "starred_expression":
			current = parent
		default:
			return false
		}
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

// pyInsideLambda reports whether the nearest callable syntax owner is a lambda.
func pyInsideLambda(node *sitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "generator_expression":
			if !pyInsideFirstGeneratorIterable(node, parent) {
				return false
			}
		case "lambda":
			body := parent.ChildByFieldName("body")
			if body != nil && node.StartByte() >= body.StartByte() && node.EndByte() <= body.EndByte() {
				return true
			}
		case "function_definition":
			return false
		}
	}
	return false
}

func resolvePyReceiverType(expr pythonDeferredPropExpr, callerID string, tenv typeEnv, result *basetypes.ExtractionResult) string {
	receiver := expr.objName

	if receiver == "self" || receiver == "cls" {

		return pyCallerReceiverType(callerID, result)

	}

	if typeName, scoped := pyLocalReceiverTypeAt(expr.objNode, expr.src, receiver, result.LexicalIndex); scoped {
		return typeName
	}
	if t, ok := tenv[receiver]; ok {

		return t

	}

	return ""

}

// pyLocalReceiverTypeAt recovers only assignments preceding the access in its callable.
func pyLocalReceiverTypeAt(node *sitter.Node, src []byte, name string, queries ...basetypes.LexicalQuery) (string, bool) {
	if node == nil || node.Type() != "identifier" {
		return "", false
	}
	var query basetypes.LexicalQuery
	if len(queries) > 0 {
		query = queries[0]
	} else {
		query = pySyntaxQuery(node, src, nil)
	}
	selected := pyLexicalAt(node, name, query)
	if selected.State == basetypes.LexicalAbsent {
		return "", false
	}
	if selected.State != basetypes.LexicalBound && !(selected.State == basetypes.LexicalUnknown && selected.Deferred && !selected.Dynamic) {
		return "", true
	}
	root := node
	for root.Parent() != nil {
		root = root.Parent()
	}
	declaration := pyDeclarationNode(root, selected.Binding.Declaration)
	for current := declaration; current != nil; current = current.Parent() {
		switch current.Type() {
		case "assignment":
			if selected.State == basetypes.LexicalUnknown && current.ChildByFieldName("type") == nil {
				return "", true
			}
			return pyAssignmentReceiverType(current, src), true
		case "typed_parameter", "typed_default_parameter":
			if typ := current.ChildByFieldName("type"); typ != nil {
				return normalizePyTypeName(typ.Content(src)), true
			}
		case "function_definition", "lambda", "class_definition", "module":
			return "", true
		}
	}
	return "", true
}

// pyAssignmentReceiverType extracts a declared or direct constructor type from one binding.
func pyAssignmentReceiverType(assignment *sitter.Node, src []byte) string {
	if declared := assignment.ChildByFieldName("type"); declared != nil {
		return normalizePyTypeName(declared.Content(src))
	}
	value := assignment.ChildByFieldName("right")
	if value == nil || value.Type() != "call" {
		return ""
	}
	callee := value.ChildByFieldName("function")
	if callee == nil || callee.Type() != "identifier" {
		return ""
	}
	name := strings.TrimSpace(callee.Content(src))
	if name != "" && unicode.IsUpper(rune(name[0])) {
		return name
	}
	return ""
}

func pyCallerReceiverType(callerID string, result *basetypes.ExtractionResult) string {
	if result == nil {
		return ""
	}
	if result.FileFactIndex != nil {
		if receiver := result.FileFactIndex.Receiver(callerID); receiver != "" {
			return receiver
		}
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

		if node.Type() != "attribute" || pyInsideLambda(node) {

			return

		}

		if isPyCallTarget(node) || (isPyWriteContext(node) && node.Parent().Type() != "augmented_assignment") {

			return // Plain assignment targets and call targets are not property reads.

		}

		expr := pyCapturePropExpr(node, src)

		if expr.name == "" {

			return

		}

		callerID := funcRangeIndex.FindEnclosingFunc(expr.line)
		if closureID := pyLambdaBodyOwner(node, result); closureID != "" {
			callerID = closureID
		}

		if callerID == "" {

			return

		}

		h.emitPyPropEdge(filePath, result, callerID, expr, basetypes.EdgeReads, tenv, em)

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

		if node.Type() != "attribute" || pyInsideLambda(node) {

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

		h.emitPyPropEdge(filePath, result, callerID, expr, basetypes.EdgeWrites, tenv, em)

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
		objNode: node.ChildByFieldName("object"),
		src:     src,

		line: int(node.StartPoint().Row) + 1,
		col:  basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
	}

}

// emitPyPropEdge emits read-write edges based on property expression and edge type
func (h *PyHandler) emitPyPropEdge(filePath string, result *basetypes.ExtractionResult, callerID string, expr pythonDeferredPropExpr, kind basetypes.EdgeKind, tenv typeEnv, em *tsemitter.NodeEmitter) {

	receiverType := resolvePyReceiverType(expr, callerID, tenv, result)

	recv := expr.objName

	if receiverType != "" {

		recv = receiverType

	}

	meta := map[string]any(nil)
	if receiverType != "" {
		meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	}
	result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: callerID, To: basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, IsResolved: false},
		Kind: kind, SourceFile: filePath, Line: expr.line, SourceCol: expr.col, Meta: meta,
	}))

}
