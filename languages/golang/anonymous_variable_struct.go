package golang

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const goAnonymousStructName = "struct@%d:%d"

// emitAnonymousVariableStruct preserves the declared owner and fields of a package variable's inline type.
func (h *GoHandler) emitAnonymousVariableStruct(variable *basetypes.Node, declaration *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	line := basetypes.SourceLineFromTreeSitterRow(declaration.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(declaration.StartPoint().Column)
	name := fmt.Sprintf(goAnonymousStructName, line, column)
	owner := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, Language: basetypes.LanguageGo,
		StartLine: line, StartCol: column, EndLine: basetypes.SourceLineFromTreeSitterRow(declaration.EndPoint().Row),
		OwnedByCurrentModule: true, DeclarationOrigin: basetypes.DeclarationInline})
	em.Result.AddNode(owner)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: owner.ID, IsResolved: true},
		Kind: basetypes.EdgeDefines, Line: line, SourceCol: column}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: variable.ID, To: basetypes.ToNode{ID: owner.ID, IsResolved: true},
		Kind: basetypes.EdgeTypedAs, Line: variable.StartLine, Origin: basetypes.OriginASTResolved}))
	h.emitGoStructFields(declaration, src, owner.ID, name, em.FileID, em)
}
