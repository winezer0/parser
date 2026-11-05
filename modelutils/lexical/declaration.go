package lexical

import (
	"github.com/winezer0/parser/basetypes"
)

// ContainsDeclaration matches persisted token identity or a declaration's source range.
// Callers must independently establish file, name, namespace and project identity.
func ContainsDeclaration(node *basetypes.Node, positions []basetypes.LexicalPosition) bool {
	if node == nil {
		return false
	}
	if identity, ok := node.Meta[basetypes.MetaLexicalDeclaration].(string); ok {
		for _, at := range positions {
			if at.Line > 0 && at.Column > 0 && identity == at.Identity() {
				return true
			}
		}
		return false
	}
	for _, at := range positions {
		if at.Line > 0 && at.Column > 0 && node.StartLine == at.Line && node.StartCol == at.Column {
			return true
		}
		if at.Line > 0 && at.Column > 0 && node.StartLine == at.Line && node.StartCol <= at.Column &&
			(node.EndLine == 0 || node.EndLine > at.Line || node.EndCol >= at.Column) {
			return true
		}
	}
	return false
}
