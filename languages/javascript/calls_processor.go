package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langimports "github.com/winezer0/parser/languages/langutils/imports"
	"github.com/winezer0/parser/languages/langutils/jsts"
	langreactnative "github.com/winezer0/parser/languages/langutils/reactnative"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls emits the calling edge: member call, new expression, RN Native call, ordinary function call
func (h *JSHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey)
	if !ok {
		return
	}
	for _, c := range hc.calls {
		callerID, _ := jsCallableBodyOwner(hc.functionBodies, c.expr)
		callerID = jsClosureOwnerID(ctx, callerID)
		if callerID == "" {
			if c.isNew || !jsFileLevelCall(c.expr) {
				continue
			}
			callerID = em.FileID
		}
		if c.isDynamic {
			emitJSDynamicCall(callerID, c, src, em)
			continue
		}
		if c.isMember {
			if module := langreactnative.DetectRNNativeModule(c.receiver, hc.rnVars); module != "" {
				toNode := basetypes.ToNode{Name: c.name, TypeName: module, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}
				edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Vias: []string{basetypes.ViaRNNative}, Meta: map[string]any{basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.name, basetypes.MetaBridge: "rn"}})
				em.Result.AddEdge(edge)
				continue
			}
		}

		if c.isMember {
			if binding, ok := jsImportBindingAt(em.Result, c.receiver, c.expr); ok {
				toNode := basetypes.ToNode{TypeName: jsImportedReceiverType(binding), Method: c.name, PkgName: binding.ImportPath, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}
				classification, meta := jsImportCallSpec(c.receiver, binding.ImportPath)
				edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Classification: classification, Meta: meta})
				em.Result.AddEdge(edge)
				continue
			}
			toNode := basetypes.ToNode{TypeName: "*", Method: c.name, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindMethod, IsResolved: false}
			toNode.ArgCount = c.argCount
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Meta: map[string]any{basetypes.MetaReceiver: c.receiver}})
			em.Result.AddEdge(edge)
			continue
		}

		if c.isNew {
			// A constructor expression is an instantiation fact, not a method
			// call. Keep the type unresolved here; the codeindex resolver owns
			// import and inheritance binding after all files are indexed.
			toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindType, IsResolved: false}
			toNode.ArgCount = c.argCount
			binding, imported := jsImportBindingAt(em.Result, c.name, c.expr)
			if imported {
				toNode.Name = binding.ImportedName
				toNode.PkgName = binding.ImportPath
				toNode.ImportType = basetypes.ImportTypeModule
			}
			meta := map[string]any{basetypes.MetaIsConstructor: true}
			classification := basetypes.TargetClassification{}
			if imported {
				classification, meta = jsImportCallSpec(c.name, binding.ImportPath)
				meta[basetypes.MetaIsConstructor] = true
			}
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeInstantiates, Line: c.line, SourceNode: c.expr, Meta: meta, Classification: classification})
			em.Result.AddEdge(edge)
			continue
		}

		toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: c.argCount}
		classification := basetypes.TargetClassification{}
		var meta map[string]any
		if binding, ok := jsImportBindingAt(em.Result, c.name, c.expr); ok {
			targetName := binding.ImportedName
			if targetName == "" || targetName == "*" {
				targetName = c.name
			}
			toNode = basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: targetName, PkgName: binding.ImportPath, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageJavaScript, IsResolved: false, ArgCount: c.argCount}
			classification, meta = jsImportCallSpec(c.name, binding.ImportPath)
		}
		meta = returns.MergeReturnUsageMeta(meta, c.expr, src, returns.JSTSReturnUsageSpec)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Classification: classification, Meta: meta})
		em.Result.AddEdge(edge)
	}
}

// jsFileLevelCall excludes unindexed callable bodies from the file caller.
func jsFileLevelCall(call *sitter.Node) bool {
	for parent := call.Parent(); parent != nil; parent = parent.Parent() {
		if jsts.CallableOwnsEvaluation(parent, call) {
			return false
		}
	}
	return true
}

type jsCallSite struct {
	line, col int
}

// jsRemoveRouteRegistrationCalls keeps route facts distinct from business calls.
func jsRemoveRouteRegistrationCalls(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	sites := make(map[jsCallSite]bool)
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.StartCol > 0 &&
			node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			sites[jsCallSite{line: node.StartLine, col: node.StartCol}] = true
		}
	}
	if len(sites) == 0 {
		return
	}
	kept := make([]*basetypes.Edge, 0, len(result.Edges))
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls && sites[jsCallSite{line: edge.Line, col: edge.SourceCol}] {
			continue
		}
		kept = append(kept, edge)
	}
	if len(kept) != len(result.Edges) {
		result.ReplaceEdges(kept)
	}
}

func emitJSDynamicCall(callerID string, call jsDeferredCall, src []byte, em *tsemitter.NodeEmitter) {
	key, keyKind := dynamicJSKey(call.key)
	toNode := basetypes.ToNode{Method: key, NodeKind: basetypes.KindMethod, Language: basetypes.LanguageJavaScript, IsResolved: false, ArgCount: call.argCount}
	if key == "" {
		toNode.Method = "*"
	}
	binding, importedReceiver := jsImportBindingAt(em.Result, call.receiver, call.expr)
	if importedReceiver {
		toNode.PkgName = binding.ImportPath
		toNode.ImportType = basetypes.ImportTypeModule
		toNode.TypeName = jsImportedReceiverType(binding)
	}
	classification := basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}
	var meta map[string]any
	if importedReceiver {
		classification, meta = jsImportCallSpec(call.receiver, binding.ImportPath)
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.expr, Classification: classification, Meta: meta})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism:  basetypes.DynamicMechanismDynamicProperty,
		Expression: boundedJSExpression(call.expr, src), Key: key, KeyKind: keyKind,
		Receiver: call.receiver, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
}

func dynamicJSKey(raw string) (string, basetypes.DynamicKeyKind) {
	value := strings.TrimSpace(raw)
	if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
		return value[1 : len(value)-1], basetypes.DynamicKeyLiteral
	}
	return value, basetypes.DynamicKeyUnknown
}

func boundedJSExpression(node *sitter.Node, src []byte) string {
	value := node.Content(src)
	if len(value) > 512 {
		return value[:512]
	}
	return value
}

// jsImportBindingAt admits an import only when the shared query selects its runtime slot.
func jsImportBindingAt(result *basetypes.ExtractionResult, name string, call *sitter.Node) (basetypes.ImportBindingFact, bool) {
	if !jsts.LexicalImportVisible(result.LexicalIndex, call, name) {
		return basetypes.ImportBindingFact{}, false
	}
	return jsImportBindingFor(result, name)
}

func jsImportBindingFor(result *basetypes.ExtractionResult, localName string) (basetypes.ImportBindingFact, bool) {
	return langimports.UniqueImportBindingForLocalName(result.ImportBindingFacts, localName)
}

func jsImportedReceiverType(binding basetypes.ImportBindingFact) string {
	if binding.ImportedName == "" || binding.ImportedName == "*" || binding.ImportedName == "default" {
		return "*"
	}
	return binding.ImportedName
}

func jsImportCallSpec(localName, importPath string) (basetypes.TargetClassification, map[string]any) {
	return basetypes.ImportTargetClassification(jsImportSource(importPath)), map[string]any{
		basetypes.MetaImportPath: importPath, basetypes.MetaImportLocalName: localName,
		basetypes.MetaBindingOrigin: basetypes.OriginASTResolved,
	}
}
