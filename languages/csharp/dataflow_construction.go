package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

const csConstructionSyntax = "object_creation_expression"

// recordCSConstruction binds constructor inputs to the actual constructed value.
func (w *csFlowWalker) recordCSConstruction(node *sitter.Node, target string) bool {
	if node == nil || node.Type() != csConstructionSyntax || target == "" {
		return false
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return true
	}
	name := normalizeCSharpTypeName(typeNode.Content(w.src))
	callee := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: name, Method: name, TypeName: name, Language: basetypes.LanguageCSharp}
	fact := basetypes.CallFact{Caller: w.ownerID, CalleeNode: callee, Callee: w.em.ToNodeID(callee),
		CallLine: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), BaseComplete: true,
		ResultFacts: []basetypes.CallResultFact{{Target: target, Position: 0}}}
	if args := node.ChildByFieldName("arguments"); args != nil {
		for i := 0; i < int(args.NamedChildCount()); i++ {
			for _, source := range w.exprSources(csArgumentExpression(args.NamedChild(i))) {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: source, Position: basetypes.ParameterIndexFromZeroBased(i)})
			}
		}
	}
	endpoints.EmitConstructionCall(w.em, fact)
	if w.mode == csFlowBase && w.facts != nil {
		w.facts.AddCall(fact)
	} else if w.facts == nil || !w.facts.Collected {
		materializeCSCallFact(fact, w.em)
	}
	return true
}
