package kotlin

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKotlinBareFieldReads records direct member reads without an explicit this qualifier.
func (h *KtHandler) emitKotlinBareFieldReads(root *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	fields := h.buildKotlinFieldIndex(em.Result)
	ranges := buildFuncRanges(em.Result)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "property_declaration" {
			if value := kotlinLocalDeclarationInit(node); value != nil && value.Type() == "simple_identifier" {
				h.emitKotlinBareFieldRead(value, src, em, fields, ranges)
			}
		}
		if node.Type() == "jump_expression" && node.NamedChildCount() == 1 {
			if value := node.NamedChild(0); value != nil && value.Type() == "simple_identifier" {
				h.emitKotlinBareFieldRead(value, src, em, fields, ranges)
			}
		}
		if node.Type() == "value_argument" && node.NamedChildCount() == 1 {
			if value := node.NamedChild(0); value != nil && value.Type() == "simple_identifier" {
				h.emitKotlinBareFieldRead(value, src, em, fields, ranges)
			}
		}
		if node.Type() == "assignment" && node.NamedChildCount() == 2 {
			if value := node.NamedChild(1); value != nil && value.Type() == "simple_identifier" {
				h.emitKotlinBareFieldRead(value, src, em, fields, ranges)
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
}

// emitKotlinBareFieldRead retains a field fact only with lexical owner evidence.
func (h *KtHandler) emitKotlinBareFieldRead(site *sitter.Node, src []byte, em *tsemitter.NodeEmitter, fields ktFieldIndex, ranges *funcRange) {
	name := site.Content(src)
	receiver := kotlinThisReceiverType(site, src)
	field, ok := fields[receiver+"::"+name]
	if receiver == "" || !ok || kotlinLocalShadowsField(site, name, em.Result.LexicalIndex) {
		return
	}
	line := int(site.StartPoint().Row) + 1
	owner := kotlinFieldOwnerAt(site, em.Result, findEnclosingFunc(ranges, line))
	if owner == "" {
		return
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: owner, To: basetypes.ToNode{ID: field.id, IsResolved: true}, Kind: basetypes.EdgeReads,
		SourceNode: site, Line: line, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(site.StartPoint().Column),
		Meta: map[string]any{basetypes.MetaReceiverType: receiver},
	}))
}

// emitDeferredCalls emits deferred collection of call edges.
func (h *KtHandler) emitDeferredCalls(src []byte, em *tsemitter.NodeEmitter, aliases kotlinAliasMap, calls []kotlinDeferredCall) {
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, call := range calls {
		callerID := findEnclosingFunc(funcRanges, call.line)
		callerID = kotlinFieldOwnerAt(call.node, result, callerID)
		if callerID == "" {
			callerID = em.FileID
		}
		if call.isDynamic && !kotlinSourceReflectionLookup(call, src, aliases, em) {
			h.emitKotlinDynamicCall(em, call, callerID)
			continue
		}
		if target, known := kotlinCatalogConstruction(call.node, src, result); known {
			meta := map[string]any{basetypes.MetaIsConstructor: true, basetypes.MetaImportPath: target.PkgName}
			basetypes.StampReceiverTypeEvidence(meta, result, target.TypeName, basetypes.ReceiverEvidenceExplicit)
			result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: target, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta}))
			continue
		}
		if toNode, constructor := kotlinConstructorTarget(result, call.name); call.isConstructor && constructor && !kotlinCallableNameShadowed(call.node, call.name, result.LexicalIndex) {
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: map[string]any{basetypes.MetaIsConstructor: true}})
			result.AddEdge(edge)
			if callerID != em.FileID {
				result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeInstantiates, Line: call.line, SourceNode: call.node}))
			}
			continue
		}
		toNode := basetypes.ToNode{TypeName: "*", Method: call.name, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindMethod, IsResolved: false}
		toNode.ArgCount = kotlinCallArity(call.node)
		if !call.isMember {
			toNode = basetypes.ToNode{Name: call.name, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindFunction, ArgCount: toNode.ArgCount}
			meta := returns.MergeReturnUsageMeta(nil, call.node, src, returns.KotlinReturnUsageSpec)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		if call.receiverType != "" {
			meta := map[string]any{basetypes.MetaReceiver: call.receiver}
			basetypes.StampReceiverTypeEvidence(meta, result, call.receiverType, basetypes.ReceiverEvidenceTyped)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		if recvType := kotlinReceiverRootType(call.receiver, aliases); recvType != "" && kotlinLooksLikeTypeName(recvType) {
			meta := map[string]any{basetypes.MetaDispatch: basetypes.MetaDispatchStatic, basetypes.MetaReceiver: call.receiver}
			basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceExplicit)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: map[string]any{basetypes.MetaReceiver: call.receiver}})
		result.AddEdge(edge)
	}
}

// kotlinConstructorTarget shares constructor identity between structure and value-flow stages.
func kotlinConstructorTarget(result *basetypes.ExtractionResult, name string) (basetypes.ToNode, bool) {
	if !kotlinLooksLikeTypeName(name) {
		return basetypes.ToNode{}, false
	}
	target := basetypes.ToNode{Name: name, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindType}
	for _, node := range result.Nodes {
		if (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) && node.Name == name {
			return basetypes.ToNode{}, false
		}
		if node.Kind == basetypes.KindType && node.Name == name {
			target = basetypes.ToNodeFromID(node.ID)
		}
	}
	return target, true
}

// emitDeferredReads emits deferred collection of field read edges.
func (h *KtHandler) emitDeferredReads(em *tsemitter.NodeEmitter, aliases kotlinAliasMap, reads []kotlinDeferredRead) {
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, read := range reads {
		if isKotlinCallTargetNavigationNode(read.node) {
			continue
		}
		callerID := findEnclosingFunc(funcRanges, read.line)
		callerID = kotlinFieldOwnerAt(read.node, result, callerID)
		if callerID == "" {
			continue
		}
		recvType := read.receiverType
		if recvType != "" {
			toNode := h.kotlinFieldTarget(result, recvType, read.receiver, read.name)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, Line: read.line, SourceCol: read.col, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
			result.AddEdge(edge)
			continue
		}
		recvType = kotlinStaticFieldReceiver(read.receiver, aliases)
		toNode := h.kotlinFieldTarget(result, recvType, read.receiver, read.name)
		var meta map[string]any
		if recvType != "" && kotlinLooksLikeTypeName(recvType) {
			meta = map[string]any{basetypes.MetaReceiverType: recvType, basetypes.MetaDispatch: basetypes.MetaDispatchStatic}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, Line: read.line, SourceCol: read.col, Meta: meta})
		result.AddEdge(edge)
	}
}

// emitDeferredWrites emits deferred collection of field write edges.
func (h *KtHandler) emitDeferredWrites(em *tsemitter.NodeEmitter, aliases kotlinAliasMap, writes []kotlinDeferredWrite) {
	result := em.Result
	funcRanges := buildFuncRanges(result)
	for _, write := range writes {
		callerID := findEnclosingFunc(funcRanges, write.line)
		callerID = kotlinFieldOwnerAt(write.node, result, callerID)
		if callerID == "" {
			continue
		}
		recvType := write.receiverType
		if recvType != "" {
			toNode := h.kotlinFieldTarget(result, recvType, write.receiver, write.name)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeWrites, Line: write.line, SourceCol: write.col, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
			result.AddEdge(edge)
			continue
		}
		recvType = kotlinStaticFieldReceiver(write.receiver, aliases)
		toNode := h.kotlinFieldTarget(result, recvType, write.receiver, write.name)
		var meta map[string]any
		if recvType != "" && kotlinLooksLikeTypeName(recvType) {
			meta = map[string]any{basetypes.MetaReceiverType: recvType, basetypes.MetaDispatch: basetypes.MetaDispatchStatic}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeWrites, Line: write.line, SourceCol: write.col, Meta: meta})
		result.AddEdge(edge)
	}
}

// kotlinStaticFieldReceiver accepts explicit type qualifiers, not variable names.
func kotlinStaticFieldReceiver(receiver string, aliases kotlinAliasMap) string {
	typeName := resolveKotlinTypeName(receiver, aliases)
	if kotlinLooksLikeTypeName(typeName) {
		return typeName
	}
	return ""
}

// kotlinFieldTarget keeps property access targets in the field namespace. The
// resolver may later bind an unresolved target by receiver and name, while the
// parser can resolve fields already declared in the same file immediately.
func (h *KtHandler) kotlinFieldTarget(result *basetypes.ExtractionResult, receiverType, receiver, fieldName string) basetypes.ToNode {
	if result != nil && receiverType != "" {
		for _, node := range result.Nodes {
			if node == nil || node.Kind != basetypes.KindField || node.Name != fieldName {
				continue
			}
			owner, _ := node.Meta[basetypes.MetaReceiver].(string)
			if owner == receiverType {
				return basetypes.ToNode{ID: node.ID, IsResolved: true}
			}
		}
	}
	name := fieldName
	if receiverType == "" {
		name = receiver + "." + fieldName
	}
	return basetypes.ToNode{
		Name:       name,
		TypeName:   receiverType,
		Language:   basetypes.LanguageKotlin,
		NodeKind:   basetypes.KindField,
		IsResolved: false,
	}
}

func kotlinLooksLikeTypeName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	runes := []rune(name)
	return unicode.IsUpper(runes[0])
}
