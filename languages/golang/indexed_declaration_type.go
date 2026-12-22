package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// bindIndexedDeclarationType preserves static element types independently of uncertain value propagation.
func (w *goFlowWalker) bindIndexedDeclarationType(target string, expression *sitter.Node, line int) {
	if expression == nil || expression.Type() != "index_expression" || w.em.Result.LexicalIndex == nil {
		return
	}
	operand := expression.ChildByFieldName("operand")
	container := w.declaredContainerType(operand)
	element := goRangeResultType(container, 1)
	if element != "" {
		w.handler.emitGoTypedAsEdge(target, element, w.filePath, line, w.imports, w.em)
	}
}

// declaredContainerType reads only an exact lexical declaration and its same-file field annotation.
func (w *goFlowWalker) declaredContainerType(operand *sitter.Node) string {
	if operand == nil {
		return ""
	}
	root := operand
	if operand.Type() == "selector_expression" {
		root = operand.ChildByFieldName("operand")
	}
	if root == nil || root.Type() != "identifier" {
		return ""
	}
	selected := w.em.Result.LexicalIndex.Lookup(root.Content(w.src), goLexicalPositionAt(root))
	if selected.State != basetypes.LexicalBound || selected.Dynamic {
		return ""
	}
	declared := strings.TrimLeft(strings.TrimSpace(selected.Binding.TypeName), "*")
	if operand.Type() == "identifier" {
		return declared
	}
	field := operand.ChildByFieldName("field")
	if field == nil || declared == "" || strings.Contains(declared, ".") || w.em.Result.FileFactIndex == nil {
		return ""
	}
	fields := w.em.Result.FileFactIndex.Fields(declared, field.Content(w.src))
	if len(fields) != 1 {
		return ""
	}
	typeName, _ := fields[0].Meta[basetypes.MetaFieldType].(string)
	return typeName
}
