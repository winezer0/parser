package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// goLexicalIdentifierTarget distinguishes local name references from package-level storage accesses.
func goLexicalIdentifierTarget(value goDeferredValueIdent, em *tsemitter.NodeEmitter) (basetypes.ToNode, bool) {
	if value.node == nil || em.Result.LexicalIndex == nil || em.Result.LexicalSnapshot == nil {
		return basetypes.ToNode{}, false
	}
	at := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(value.node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(value.node.StartPoint().Column)}
	selected := em.Result.LexicalIndex.Lookup(value.name, at)
	if !basetypes.HasLexicalStorageBinding(selected) {
		return basetypes.ToNode{}, false
	}
	for _, scope := range em.Result.LexicalSnapshot.Scopes {
		if scope.ID == selected.Binding.ScopeID && scope.Kind == basetypes.LexicalFile {
			return basetypes.ToNode{}, false
		}
	}
	kind := basetypes.KindLocal
	if selected.Binding.Kind == basetypes.LexicalParameter {
		kind = basetypes.KindParam
	}
	position := selected.Binding.Declaration
	for _, node := range em.Result.Nodes {
		if node.Kind == kind && node.Name == value.name && node.StartLine == position.Line && node.StartCol == position.Column {
			return basetypes.ToNodeFromID(node.ID), true
		}
	}
	return basetypes.ToNode{NodeKind: kind, Name: value.name, StartLine: position.Line, StartCol: position.Column, FilePath: em.FilePath, Language: basetypes.LanguageGo, IsResolved: false}, true
}
