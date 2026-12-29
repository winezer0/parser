package java

import (
	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls emits deferred call edges
// Implements CallProcessor interface, scheduled by Pipeline after ExtractNodes completes
// Handles: regular call edges, Temporal invoker calls, Temporal signal/query calls
func (h *JavaHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey)
	if !ok {
		return
	}
	methodOwners := javaMethodASTOwners(em.Root, em.Result)
	receiverCtx := javaCallReceiverContext{src: src, result: em.Result, owners: methodOwners}
	for _, c := range hc.calls {
		callerID := javaCallableOwner(c.callNode, methodOwners, hc.closureIDs)
		if callerID == "" {
			continue
		}
		if h.emitJavaReflectionTypeLookup(c, callerID, src, em, receiverCtx) {
			continue
		}
		if !h.javaSourceReflectionLookup(c, receiverCtx, em.FilePath) && h.emitJavaReflectionCall(c, callerID, src, em) {
			continue
		}
		if h.emitJavaTemporalInvoker(c, callerID, hc.valueFields, src, em) {
			continue
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.name, PkgName: "*", Language: basetypes.LanguageJava, IsResolved: false}
		toNode.Name = c.name
		toNode.ArgCount = c.argCount
		meta := map[string]any{}
		meta[basetypes.MetaArgTypes] = javaCallArgumentTypes(c.callNode, src, em.Result)
		javaStampCallLexical(meta, c, em, src)
		if expression := javaTypeExpression(c.callNode.ChildByFieldName("object"), src, em.Result, 0); expression != nil {
			stampJavaTypeContext(meta, basetypes.MetaJavaTypeExpression, expression)
		}
		if nested := javaNestedCatalogReceiver(c.callNode, receiverCtx); nested.typeName != "" {
			basetypes.StampReceiverTypeEvidence(meta, em.Result, nested.typeName, basetypes.ReceiverEvidenceExplicit)
			meta[basetypes.MetaImportPath] = nested.packagePath
		} else if c.isSelector {
			if qualified := javaQualifiedCatalogReceiver(c.callNode, c.receiver, receiverCtx); qualified.typeName != "" {
				basetypes.StampReceiverTypeEvidence(meta, em.Result, qualified.typeName, basetypes.ReceiverEvidenceExplicit)
				meta[basetypes.MetaImportPath] = qualified.packagePath
			} else if recvType, evidence := h.resolveJavaCallReceiverType(c.receiver, c.callNode, receiverCtx); recvType != "" {
				basetypes.StampReceiverTypeEvidence(meta, em.Result, recvType, evidence)
			}
		}
		if meta[basetypes.MetaReceiverType] == nil {
			for key, value := range javaReturnChainMeta(c.callNode.ChildByFieldName("object"), src, em.Result, callerID) {
				meta[key] = value
			}
		}
		if c.returnUsage != "" {
			meta[basetypes.MetaReturnUsage] = c.returnUsage
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})
		em.Result.AddEdge(edge)

		if c.tempStartWorkflow != "" {
			startToNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.tempStartWorkflow, QualName: "temporal::workflow", Language: basetypes.LanguageJava, IsResolved: false}
			startToNode.ArgCount = c.argCount

			meta := map[string]any{
				basetypes.MetaTemporalKind: "workflow",
				basetypes.MetaTemporalName: c.tempStartWorkflow,
			}
			if c.returnUsage != "" {
				meta[basetypes.MetaReturnUsage] = c.returnUsage
			}
			startEdge := em.Edge(tsemitter.EdgeSpec{
				From: callerID, To: startToNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode,
				Vias: []string{basetypes.ViaTemporalStart}, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

			em.Result.AddEdge(startEdge)
		}
		if recvType, _ := javaLexicalReceiverType(em.Result, c.callNode, c.receiver); c.tempSignalKind != "" && recvType == "WorkflowStub" {
			via := basetypes.ViaTemporalSignalSend
			if c.tempSignalKind == "query" {
				via = basetypes.ViaTemporalQueryCall
			}
			signalToNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.name, PkgName: "*", Language: basetypes.LanguageJava, IsResolved: false}
			signalToNode.Name = c.name
			signalToNode.ArgCount = c.argCount
			meta := map[string]any{basetypes.MetaTemporalKind: c.tempSignalKind, basetypes.MetaTemporalName: c.tempSignalName}
			if c.returnUsage != "" {
				meta[basetypes.MetaReturnUsage] = c.returnUsage
			}
			signalEdge := em.Edge(tsemitter.EdgeSpec{
				From: callerID, To: signalToNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode,
				Vias: []string{via}, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

			em.Result.AddEdge(signalEdge)
		}
	}
}

// javaCallableOwner returns the nearest AST method or closure enclosing a call.
func javaCallableOwner(node *sitter.Node, methods, closures map[uintptr]string) string {
	for parent := node; parent != nil; parent = parent.Parent() {
		if parent.Type() == "lambda_expression" {
			return closures[parent.Id()]
		}
		if javasyntax.IsFunctionDeclaration(parent) {
			return methods[parent.Id()]
		}
	}
	return ""
}
