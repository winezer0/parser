package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langimports "github.com/winezer0/parser/languages/langutils/imports"
	langreactnative "github.com/winezer0/parser/languages/langutils/reactnative"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls emits deferred call edges and top-level variable nodes
// Implements the CallProcessor interface, dispatched by Pipeline after ExtractNodes completes
func (h *TSHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if !ok {
		return
	}

	rnVars := langreactnative.RNNativeModuleVars(src)
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)
	hc.receiverTypes = newTSCallTypeIndex(em.Result, hc.tenv)
	for _, c := range hc.calls {
		callerID := funcRangeIndex.FindEnclosingFunc(c.line)
		if callerID == "" {
			continue
		}
		if c.isDynamic {
			emitTSDynamicCall(callerID, c, hc, src, em)
			continue
		}
		if c.isNew {
			toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false, ArgCount: c.argCount}
			binding, imported := tsImportBindingFor(em.Result, c.name)
			if imported {
				toNode.Name = binding.ImportedName
				toNode.PkgName = binding.ImportPath
				toNode.ImportType = basetypes.ImportTypeModule
			}
			meta := map[string]any{basetypes.MetaIsConstructor: true}
			classification := basetypes.TargetClassification{}
			if imported {
				classification, meta = tsImportCallSpec(c.name, binding.ImportPath)
				meta[basetypes.MetaIsConstructor] = true
			}
			meta = returns.MergeReturnUsageMeta(meta, c.expr, src, returns.JSTSReturnUsageSpec)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Meta: meta, Classification: classification})
			em.Result.AddEdge(edge)
			continue
		}
		if !c.isMember {
			toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: c.argCount}
			classification := basetypes.TargetClassification{}
			var meta map[string]any
			if binding, ok := tsImportBindingFor(em.Result, c.name); ok {
				targetName := binding.ImportedName
				if targetName == "" || targetName == "*" {
					targetName = c.name
				}
				toNode = basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: targetName, PkgName: binding.ImportPath, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageTypeScript, IsResolved: false, ArgCount: c.argCount}
				classification, meta = tsImportCallSpec(c.name, binding.ImportPath)
			}
			meta = returns.MergeReturnUsageMeta(meta, c.expr, src, returns.JSTSReturnUsageSpec)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Classification: classification, Meta: meta})
			em.Result.AddEdge(edge)
			continue
		}
		if module := langreactnative.DetectRNNativeModule(c.receiver, rnVars); module != "" {
			toNode := basetypes.ToNode{Name: c.method, TypeName: module, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}
			meta := map[string]any{basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.method, basetypes.MetaBridge: "rn"}
			meta = returns.MergeReturnUsageMeta(meta, c.expr, src, returns.JSTSReturnUsageSpec)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Vias: []string{basetypes.ViaRNNative}, Meta: meta})
			em.Result.AddEdge(edge)
			continue
		}
		if importPath, ok := hc.imports[c.receiver]; ok {
			toNode := basetypes.ToNode{Name: c.method,
				PkgName:    importPath,
				ImportType: basetypes.ImportTypeModule,
				Language:   basetypes.LanguageTypeScript,
				NodeKind:   basetypes.KindMethod,
				IsResolved: false,
				ArgCount:   c.argCount,
			}
			classification := basetypes.TargetClassification{}
			var meta map[string]any
			if binding, ok := tsImportBindingFor(em.Result, c.receiver); ok {
				if binding.ImportedName != "" && binding.ImportedName != "*" && binding.ImportedName != "default" {
					toNode.TypeName = binding.ImportedName
				}
				classification, meta = tsImportCallSpec(c.receiver, binding.ImportPath)
			}
			meta = returns.MergeReturnUsageMeta(meta, c.expr, src, returns.JSTSReturnUsageSpec)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Classification: classification, Meta: meta})
			em.Result.AddEdge(edge)
			continue
		}
		toNode := basetypes.ToNode{TypeName: "*", Method: c.method, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false}
		toNode.ArgCount = c.argCount
		meta := map[string]any{basetypes.MetaReceiver: c.receiver}
		if recvType := hc.receiverTypes.receiverType(callerID, c.receiver); recvType != "" {
			basetypes.StampReceiverTypeEvidence(meta, em.Result, recvType, basetypes.ReceiverEvidenceTyped)
		} else {
			meta[basetypes.MetaReceiverEvidence] = basetypes.ReceiverEvidenceNone
		}
		meta = returns.MergeReturnUsageMeta(meta, c.expr, src, returns.JSTSReturnUsageSpec)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.expr, Meta: meta})
		em.Result.AddEdge(edge)
	}

	for _, v := range hc.vars {
		if hc.arrowNames[v.name] || v.defNode == nil {
			continue
		}
		parent := v.defNode.Parent()
		if parent != nil && parent.Type() == "export_statement" {
			parent = parent.Parent()
		}
		if parent == nil || parent.Type() != "program" {
			continue
		}
		if !em.TryAdd(em.DupeKey(v.name)) {
			continue
		}
		nodeAuto80 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindVariable, Name: v.name, StartLine: v.startLn + 1, StartCol: 0, EndLine: v.endLn + 1, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
		em.Result.AddNode(nodeAuto80)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto80.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: v.startLn + 1}))
	}
}

func emitTSDynamicCall(callerID string, call deferredCall, hc *tsHandlerContext, src []byte, em *tsemitter.NodeEmitter) {
	key, keyKind := dynamicTSKey(call.key)
	toNode := basetypes.ToNode{Method: key, NodeKind: basetypes.KindMethod, Language: basetypes.LanguageTypeScript, IsResolved: false, ArgCount: call.argCount}
	if key == "" {
		toNode.Method = "*"
	}
	binding, importedReceiver := tsImportBindingFor(em.Result, call.receiver)
	if importedReceiver && !tsImportVisibleAtCall(call.expr, call.receiver, src) {
		importedReceiver = false
	}
	if importedReceiver {
		toNode.PkgName = binding.ImportPath
		toNode.ImportType = basetypes.ImportTypeModule
		if binding.ImportedName != "" && binding.ImportedName != "*" && binding.ImportedName != "default" {
			toNode.TypeName = binding.ImportedName
		}
	}
	classification := basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}
	var meta map[string]any
	if importedReceiver {
		classification, meta = tsImportCallSpec(call.receiver, binding.ImportPath)
	}
	if _, imported := tsImportBindingFor(em.Result, call.receiver); imported && !importedReceiver {
		if meta == nil {
			meta = make(map[string]any)
		}
		meta[basetypes.MetaImportShadowed] = true
	}
	if hc != nil {
		if receiverType := hc.receiverTypes.receiverType(callerID, call.receiver); receiverType != "" {
			if meta == nil {
				meta = make(map[string]any)
			}
			basetypes.StampReceiverTypeEvidence(meta, em.Result, receiverType, basetypes.ReceiverEvidenceTyped)
		}
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.expr, Classification: classification, Meta: meta})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism:  basetypes.DynamicMechanismDynamicProperty,
		Expression: boundedTSExpression(call.expr, src), Key: key, KeyKind: keyKind,
		Receiver: call.receiver, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
}

type tsCallTypeIndex struct {
	directTypes typeEnv
	callerTypes map[string]string
	fieldTypes  map[string]string
}

// newTSCallTypeIndex indexes typed call receivers once per source file.
func newTSCallTypeIndex(result *basetypes.ExtractionResult, directTypes typeEnv) *tsCallTypeIndex {
	index := &tsCallTypeIndex{directTypes: directTypes, callerTypes: make(map[string]string), fieldTypes: make(map[string]string)}
	if result == nil {
		return index
	}
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindClosure {
			index.callerTypes[node.ID] = node.TypeName
		}
		if node.Kind == basetypes.KindField && node.TypeName != "" && node.Name != "" {
			fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
			index.fieldTypes[node.TypeName+"\x00"+node.Name] = normalizeTypeName(fieldType)
		}
	}
	return index
}

// receiverType resolves direct variables and this.field receivers from typed parser facts.
func (index *tsCallTypeIndex) receiverType(callerID, receiver string) string {
	if index == nil {
		return ""
	}
	if receiverType := index.directTypes[receiver]; receiverType != "" {
		return receiverType
	}
	fieldName, ok := strings.CutPrefix(strings.TrimSpace(receiver), "this.")
	if !ok || fieldName == "" || strings.Contains(fieldName, ".") {
		return ""
	}
	return index.fieldTypes[index.callerTypes[callerID]+"\x00"+fieldName]
}

func dynamicTSKey(raw string) (string, basetypes.DynamicKeyKind) {
	value := strings.TrimSpace(raw)
	if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
		return strings.TrimSpace(value[1 : len(value)-1]), basetypes.DynamicKeyLiteral
	}
	if isDynamicIdentifier(value) {
		return value, basetypes.DynamicKeyConstant
	}
	return value, basetypes.DynamicKeyUnknown
}

func isDynamicIdentifier(value string) bool {
	if value == "" || (value[0] < 'A' || value[0] > 'Z') && (value[0] < 'a' || value[0] > 'z') && value[0] != '_' {
		return false
	}
	for i := 1; i < len(value); i++ {
		ch := value[i]
		if (ch < 'A' || ch > 'Z') && (ch < 'a' || ch > 'z') && (ch < '0' || ch > '9') && ch != '_' {
			return false
		}
	}
	return true
}

func boundedTSExpression(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	value := node.Content(src)
	if len(value) > 512 {
		return value[:512]
	}
	return value
}

func tsImportBindingFor(result *basetypes.ExtractionResult, localName string) (basetypes.ImportBindingFact, bool) {
	if result == nil {
		return basetypes.ImportBindingFact{}, false
	}
	return langimports.UniqueImportBindingForLocalName(result.ImportBindingFacts, localName)
}

func tsImportCallSpec(localName, importPath string) (basetypes.TargetClassification, map[string]any) {
	return basetypes.ImportTargetClassification(tsImportSource(importPath)), map[string]any{
		basetypes.MetaImportPath: importPath, basetypes.MetaImportLocalName: localName,
		basetypes.MetaBindingOrigin: basetypes.OriginASTResolved,
	}
}
