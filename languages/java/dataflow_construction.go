package java

import (
	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

const javaConstructionSyntax = "object_creation_expression"

// recordJavaConstruction binds actual constructor arguments and the constructed local value.
func (w *javaFlowWalker) recordJavaConstruction(node *sitter.Node, target string) bool {
	if node == nil || node.Type() != javaConstructionSyntax || target == "" {
		return false
	}
	name := javasyntax.ConstructedType(node, w.src)
	if name == "" {
		return true
	}
	callee := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: name, Method: name, TypeName: name, Language: basetypes.LanguageJava}
	callee.ArgCount = javaCallArgCount(node)
	fact := basetypes.CallFact{Caller: w.ownerID, CalleeNode: callee, Callee: w.em.ToNodeID(callee),
		CallLine: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), BaseComplete: true,
		ResultFacts: []basetypes.CallResultFact{{Target: target, Position: 0}}}
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, node)
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, node)
	if args := node.ChildByFieldName("arguments"); args != nil {
		for i := 0; i < int(args.NamedChildCount()); i++ {
			for _, source := range w.javaExprSources(args.NamedChild(i)) {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: source, Position: basetypes.ParameterIndexFromZeroBased(i)})
			}
		}
	}
	endpoints.EmitConstructionCall(w.em, fact)
	if w.mode == javaFlowBase && w.facts != nil {
		w.facts.AddCall(fact)
	} else if w.facts == nil || !w.facts.Collected {
		materializeJavaCallFact(fact, w.em)
	}
	return true
}
