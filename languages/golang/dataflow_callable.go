package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// literalCallableID resolves the actual closure declaration by its source anchor.
func (w *goFlowWalker) literalCallableID(node *sitter.Node) string {
	if w.em == nil || w.em.Result == nil {
		return ""
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	for _, candidate := range w.em.Result.Nodes {
		if candidate.Kind == basetypes.KindClosure && candidate.StartLine == line && candidate.StartCol == col && candidate.FilePath == w.filePath {
			return candidate.ID
		}
	}
	return ""
}

// boundCallableID resolves only a literal or a lexical function-value binding.
func (w *goFlowWalker) boundCallableID(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	if node.Type() == operationSyntaxFunctionLiteral {
		return w.literalCallableID(node)
	}
	if w.scope == nil {
		return ""
	}
	if object, ok := w.objectBinding(node); ok {
		return object.callableID
	}
	return ""
}

// boundClosureLiteral finds an actual closure declaration through a lexical function-value binding.
func (w *goFlowWalker) boundClosureLiteral(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == operationSyntaxFunctionLiteral {
		return node
	}
	id := w.boundCallableID(node)
	declaration := w.em.Result.NodeByID(id)
	if declaration == nil || declaration.Kind != basetypes.KindClosure {
		return nil
	}
	var selected *sitter.Node
	walkGoNodes(w.em.Root, func(candidate *sitter.Node) bool {
		if candidate.Type() == operationSyntaxFunctionLiteral && basetypes.SourceLineFromTreeSitterRow(candidate.StartPoint().Row) == declaration.StartLine && basetypes.SourceColumnFromTreeSitterColumn(candidate.StartPoint().Column) == declaration.StartCol {
			selected = candidate
			return false
		}
		return true
	})
	return selected
}
