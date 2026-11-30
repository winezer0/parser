package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoLexicalClosureCaptures selects external storage at each real reference, preserving inner shadowing.
func emitGoLexicalClosureCaptures(owner string, literal *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	seen := map[string]bool{}
	walkGoNodes(literal.ChildByFieldName("body"), func(use *sitter.Node) bool {
		if use.Type() == operationSyntaxFunctionLiteral {
			return false
		}
		if use.Type() != goBindingIdentifier || !isGoClosureValueRef(use) {
			return true
		}
		selected := em.Result.LexicalIndex.Lookup(use.Content(src), goLexicalPositionAt(use))
		binding := selected.Binding
		if selected.Dynamic || binding.Name == "" || binding.Kind != basetypes.LexicalVariable && binding.Kind != basetypes.LexicalParameter {
			return true
		}
		start, end := goLexicalPositionAt(literal), basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(literal.EndPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(literal.EndPoint().Column)}
		if !lexical.Before(binding.Declaration, start) && lexical.Before(binding.Declaration, end) {
			return true
		}
		key := goBindingKey(binding)
		if seen[key] {
			return true
		}
		seen[key] = true
		target := goCapturedDeclaration(em, binding)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: owner, To: target, Kind: basetypes.EdgeCaptures,
			SourceFile: em.FilePath, SourceNode: use, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaName: binding.Name}}))
		return true
	})
}

// goCapturedDeclaration preserves the exact declaration when its local node is emitted by a later flow stage.
func goCapturedDeclaration(em *tsemitter.NodeEmitter, binding basetypes.LexicalBindingFact) basetypes.ToNode {
	if node := goFlowDeclarationNode(em, binding); node != nil {
		return basetypes.ToNodeFromID(node.ID)
	}
	kind := basetypes.KindLocal
	if binding.Kind == basetypes.LexicalParameter {
		kind = basetypes.KindParam
	}
	for _, scope := range em.Result.LexicalSnapshot.Scopes {
		if scope.ID == binding.ScopeID && scope.Kind == basetypes.LexicalFile {
			kind = basetypes.KindVariable
		}
	}
	return basetypes.ToNode{NodeKind: kind, Name: binding.Name, FilePath: em.FilePath,
		StartLine: binding.Declaration.Line, StartCol: binding.Declaration.Column, Language: basetypes.LanguageGo}
}
