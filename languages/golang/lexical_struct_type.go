package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// goStructTypeAtDeclaration selects a struct by its exact lexical name token, never its spelling.
func goStructTypeAtDeclaration(root *sitter.Node, at basetypes.LexicalPosition) *sitter.Node {
	if root == nil || at.Line <= 0 || at.Column <= 0 {
		return nil
	}
	start, end := root.StartPoint(), root.EndPoint()
	row, col := uint32(at.Line-1), uint32(at.Column-1)
	if row < start.Row || row > end.Row || (row == start.Row && col < start.Column) || (row == end.Row && col >= end.Column) {
		return nil
	}
	if root.Type() == "type_spec" {
		name, body := root.ChildByFieldName("name"), root.ChildByFieldName("type")
		if name != nil && goLexicalPositionAt(name) == at && root.ChildByFieldName("type_parameters") == nil && body != nil && body.Type() == "struct_type" {
			return body
		}
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		if found := goStructTypeAtDeclaration(root.NamedChild(i), at); found != nil {
			return found
		}
	}
	return nil
}
