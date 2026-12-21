package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

// refineJavaCallReceiver preserves lexical receivers on exact method call occurrences.
func (w *javaFlowWalker) refineJavaCallReceiver(call *sitter.Node) {
	if w.mode != javaFlowFull || call == nil {
		return
	}
	name := javaCallMethodName(call, w.src)
	if name == "" {
		return
	}
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageJava}
	callee.ArgCount = javaCallArgCount(call)
	site := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(callee), CalleeNode: callee,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}
	site.CallSiteID, site.OccurrenceID = w.em.InvocationIdentity(site.Caller, site.CalleeNode, call)
	endpoints.RefineCallReceiverValues(w.em.Result, site, w.javaExprSources(call.ChildByFieldName(sourceAccessObject)))
}
