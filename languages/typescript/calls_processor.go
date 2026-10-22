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
	hc.receiverTypes = newTSCallTypeIndex(em.Result, em.FilePath)
	for _, c := range hc.calls {
		callerID := tsCallOwner(hc, em.Result, c.expr)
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
			shadowedImport := false
			if imported && !tsImportVisibleAtCall(c.expr, c.name, src) {
				imported = false
				shadowedImport = true
			}
			if imported {
				toNode.Name = binding.ImportedName
				toNode.PkgName = binding.ImportPath
				toNode.ImportType = basetypes.ImportTypeModule
			}
			meta := map[string]any{basetypes.MetaIsConstructor: true}
			if tsConstructorParamShadows(c.expr, c.name, src) {
				meta[basetypes.MetaReceiverEvidence] = basetypes.ReceiverEvidenceNone
			}
			if shadowedImport {
				meta[basetypes.MetaImportShadowed] = true
			}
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
			if binding, ok := tsImportBindingFor(em.Result, c.name); ok && tsImportVisibleAtCall(c.expr, c.name, src) {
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
		if importPath, ok := hc.imports[c.receiver]; ok && tsImportVisibleAtCall(c.expr, c.receiver, src) {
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
		if tsReceiverMayBeReassigned(c.expr, c.receiver, src) {
			meta[basetypes.MetaReceiverMayVary] = true
		}
		if recvType := hc.receiverTypes.receiverTypeAt(c.expr, callerID, c.receiver, src); recvType != "" {
			hc.receiverTypes.stampReceiverType(meta, em.Result, recvType, c.receiver)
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
		nodeAuto80 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindVariable, Name: v.name, StartLine: v.startLn + 1, StartCol: 0, EndLine: v.endLn + 1, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
		em.Result.AddNode(nodeAuto80)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto80.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: v.startLn + 1}))
	}
}

// tsCallOwner resolves the nearest callable syntax to an emitted graph node.
func tsCallOwner(hc *tsHandlerContext, result *basetypes.ExtractionResult, call *sitter.Node) string {
	if hc == nil || result == nil || call == nil {
		return ""
	}
	for parent := call.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "arrow_function", "function_expression":
			return hc.closureSyntaxIDs[parent.StartByte()]
		case "function_declaration", "generator_function", "generator_function_declaration", "method_definition":
			for _, node := range result.Nodes {
				if node == nil || (node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod) {
					continue
				}
				if node.StartLine == int(parent.StartPoint().Row)+1 && node.StartCol == basetypes.SourceColumnFromTreeSitterColumn(parent.StartPoint().Column) && node.EndLine == int(parent.EndPoint().Row)+1 {
					return node.ID
				}
			}
			return ""
		}
	}
	return ""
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
		if receiverType := hc.receiverTypes.receiverTypeAt(call.expr, callerID, call.receiver, src); receiverType != "" {
			if meta == nil {
				meta = make(map[string]any)
			}
			hc.receiverTypes.stampReceiverType(meta, em.Result, receiverType, call.receiver)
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
	result      *basetypes.ExtractionResult
	callerTypes map[string]string
	fieldTypes  map[string]string
	localTypes  map[string]int
}

// newTSCallTypeIndex indexes typed call receivers once per source file.
func newTSCallTypeIndex(result *basetypes.ExtractionResult, filePath string) *tsCallTypeIndex {
	index := &tsCallTypeIndex{result: result, callerTypes: make(map[string]string), fieldTypes: make(map[string]string), localTypes: make(map[string]int)}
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
		if node.Kind == basetypes.KindType && node.Meta[basetypes.MetaTypeAlias] != true && node.Name != "" && node.FilePath == filePath {
			index.localTypes[node.Name]++
		}
		if node.Kind == basetypes.KindField && node.TypeName != "" && node.Name != "" {
			fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
			index.fieldTypes[node.TypeName+"\x00"+node.Name] = normalizeTypeName(fieldType)
		}
	}
	return index
}

func (index *tsCallTypeIndex) stampReceiverType(meta map[string]any, result *basetypes.ExtractionResult, typeName, receiver string) {
	if strings.HasPrefix(receiver, "this.") || (index != nil && index.localTypes[typeName] == 1) {
		basetypes.StampReceiverTypeEvidence(meta, result, typeName, basetypes.ReceiverEvidenceTyped)
		return
	}
	meta[basetypes.MetaReceiverEvidence] = basetypes.ReceiverEvidenceNone
	if typeName == "any" || typeName == "unknown" || strings.ContainsAny(typeName, "|&(){}[]") {
		basetypes.StampReceiverTypeEvidence(meta, result, typeName, basetypes.ReceiverEvidenceNone)
	}
}

// receiverType resolves direct variables and this.field receivers from typed parser facts.
func (index *tsCallTypeIndex) receiverTypeAt(call *sitter.Node, callerID, receiver string, src []byte) string {
	if index == nil {
		return ""
	}
	if receiver != "" && !strings.Contains(receiver, ".") {
		typeName, _ := tsVisibleCallBindingType(call, receiver, src)
		if typeName != "" && tsReceiverMayBeReassigned(call, receiver, src) {
			return ""
		}
		return typeName
	}
	if tsReceiverMayBeReassigned(call, receiver, src) {
		return ""
	}
	fieldName, ok := strings.CutPrefix(strings.TrimSpace(receiver), "this.")
	if !ok || fieldName == "" || strings.Contains(fieldName, ".") {
		return ""
	}
	if tsDynamicThisAt(call) {
		return ""
	}
	if typeName, found := tsClassFieldReceiverType(call, fieldName, src, index.result); found {
		return typeName
	}
	return index.fieldTypes[index.callerTypes[callerID]+"\x00"+fieldName]
}

// tsDynamicThisAt stops class field evidence at an ordinary function boundary.
func tsDynamicThisAt(call *sitter.Node) bool {
	for parent := call.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "function_declaration", "function_expression", "generator_function", "generator_function_declaration":
			return true
		case "method_definition", "class_declaration", "class":
			return false
		}
	}
	return true
}

// tsVisibleCallBindingType resolves local declarations and parameters at the call site.
// A binding without a reliable type still blocks type evidence from outer scopes.
func tsVisibleCallBindingType(call *sitter.Node, name string, src []byte) (string, bool) {
	if call == nil || name == "" {
		return "", false
	}
	for scope := call.Parent(); scope != nil; scope = scope.Parent() {
		switch scope.Type() {
		case "statement_block", "program", "switch_body":
			if typeName, found := tsScopeCallBindingType(scope, call, name, src); found {
				return typeName, true
			}
		case "catch_clause":
			if tsBindingContains(scope.ChildByFieldName("parameter"), name, src) {
				return "", true
			}
		case "for_statement", "for_in_statement", "for_of_statement":
			if tsForScopeBinds(scope, name, src) {
				return "", true
			}
		}
		if !tsFunctionLike(scope) {
			continue
		}
		params := scope.ChildByFieldName("parameters")
		if params != nil {
			for i := 0; i < int(params.NamedChildCount()); i++ {
				param := params.NamedChild(i)
				if tsBindingContains(param.ChildByFieldName("pattern"), name, src) || tsBindingContains(param, name, src) {
					return normalizeTypeName(tsParamTypeRaw(param, src)), true
				}
			}
		}
		if tsBindingContains(scope.ChildByFieldName("parameter"), name, src) || tsFunctionBinds(scope, name, src) {
			return "", true
		}
	}
	return "", false
}

func tsScopeCallBindingType(scope, call *sitter.Node, name string, src []byte) (string, bool) {
	if scope.Type() == "switch_body" {
		return tsSwitchCallBindingType(scope, call, name, src)
	}
	for i := 0; i < int(scope.NamedChildCount()); i++ {
		statement := scope.NamedChild(i)
		if statement == nil {
			continue
		}
		if statement.Type() == "export_statement" && statement.NamedChildCount() > 0 {
			statement = statement.NamedChild(0)
		}
		if statement.Type() != "lexical_declaration" && statement.Type() != "variable_declaration" {
			continue
		}
		for j := 0; j < int(statement.NamedChildCount()); j++ {
			declaration := statement.NamedChild(j)
			if declaration == nil || declaration.Type() != "variable_declarator" || !tsBindingContains(declaration.ChildByFieldName("name"), name, src) {
				continue
			}
			if declaration.StartByte() >= call.StartByte() {
				return "", true
			}
			return tsDeclaredOrConstructedTypeName(declaration, src), true
		}
	}
	return "", false
}

func dynamicTSKey(raw string) (string, basetypes.DynamicKeyKind) {
	value := strings.TrimSpace(raw)
	if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
		return strings.TrimSpace(value[1 : len(value)-1]), basetypes.DynamicKeyLiteral
	}
	return value, basetypes.DynamicKeyUnknown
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
