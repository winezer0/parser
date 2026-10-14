package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const rustStdPackage = "std"

type rustLocalType struct {
	name, typeName            string
	line, col                 int
	scopeEndLine, scopeEndCol int
}

// rustBindingScopeEnd finds the lexical block that owns a local declaration.
func rustBindingScopeEnd(declaration *sitter.Node) (int, int) {
	if declaration == nil {
		return 0, 0
	}
	for node := declaration.Parent(); node != nil; node = node.Parent() {
		if node.Type() == "block" {
			return int(node.EndPoint().Row) + 1, int(node.EndPoint().Column)
		}
	}
	return int(declaration.EndPoint().Row) + 1, int(declaration.EndPoint().Column)
}

type rustReceiverSite struct {
	ownerID, receiver string
	line, col         int
}

// rustCollectParameterTypes records declared callable parameters with body scope.
func rustCollectParameterTypes(hc *rustHandlerContext, src []byte) {
	if hc == nil || hc.functionBodies == nil {
		return
	}
	var parameters []rustLocalType
	for _, owner := range hc.functionBodies.Order {
		entry := hc.functionBodies.ByID[owner]
		if entry.Declaration == nil || entry.Body == nil {
			continue
		}
		params := entry.Declaration.ChildByFieldName("parameters")
		if params == nil {
			continue
		}
		for i := 0; i < int(params.NamedChildCount()); i++ {
			param := params.NamedChild(i)
			if param == nil || param.Type() != "parameter" {
				continue
			}
			name := rustParamName(param, src)
			typeNode := param.ChildByFieldName("type")
			if name == "" || typeNode == nil {
				continue
			}
			typeName := resolveRustTypeForMembers(resolveRustTypeAlias(typeNode.Content(src), hc.aliases))
			if typeName == "" {
				continue
			}
			parameters = append(parameters, rustLocalType{
				name: name, typeName: typeName,
				line: int(param.StartPoint().Row) + 1, col: int(param.StartPoint().Column),
				scopeEndLine: int(entry.Body.EndPoint().Row) + 1, scopeEndCol: int(entry.Body.EndPoint().Column),
			})
		}
	}
	hc.localTypes = append(parameters, hc.localTypes...)
}

// rustOwnerAt resolves a source occurrence to its exact syntax body.
func rustOwnerAt(index *functions.FunctionBodyIndex, ranges *basetypes.FuncRangeIndex, line, col int) string {
	if index != nil {
		owner, width := "", uint32(^uint32(0))
		for _, id := range index.Order {
			body := index.ByID[id].Body
			if body == nil || line < int(body.StartPoint().Row)+1 || line > int(body.EndPoint().Row)+1 {
				continue
			}
			if line == int(body.StartPoint().Row)+1 && col < int(body.StartPoint().Column) {
				continue
			}
			if line == int(body.EndPoint().Row)+1 && col >= int(body.EndPoint().Column) {
				continue
			}
			if span := body.EndByte() - body.StartByte(); span < width {
				owner, width = id, span
			}
		}
		if owner != "" {
			return owner
		}
		for _, id := range index.Order {
			decl := index.ByID[id].Declaration
			if decl == nil || line < int(decl.StartPoint().Row)+1 || line > int(decl.EndPoint().Row)+1 {
				continue
			}
			if line == int(decl.StartPoint().Row)+1 && col < int(decl.StartPoint().Column) {
				continue
			}
			if line == int(decl.EndPoint().Row)+1 && col >= int(decl.EndPoint().Column) {
				continue
			}
			return id
		}
		return ""
	}
	return findEnclosingRustFunc(ranges, line)
}

// rustReceiverTypeAt selects a declaration visible at this occurrence.
func rustReceiverTypeAt(h *RustHandler, hc *rustHandlerContext, result *basetypes.ExtractionResult, ranges *basetypes.FuncRangeIndex, site rustReceiverSite) string {
	for i := len(hc.localTypes) - 1; i >= 0; i-- {
		binding := hc.localTypes[i]
		if binding.name != site.receiver || binding.line > site.line || (binding.line == site.line && binding.col > site.col) {
			continue
		}
		if binding.scopeEndLine < site.line || (binding.scopeEndLine == site.line && binding.scopeEndCol <= site.col) {
			continue
		}
		if rustOwnerAt(hc.functionBodies, ranges, binding.line, binding.col) == site.ownerID {
			return binding.typeName
		}
	}
	if site.receiver == "self" {
		return h.resolveRustRecvType(nil, result, site.ownerID, site.receiver)
	}
	return ""
}

func (h *RustHandler) emitRustDeferredCalls(em *tsemitter.NodeEmitter, hc *rustHandlerContext, src []byte) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	methodIndex := h.buildRustMethodIndex(result)
	for _, c := range hc.calls {
		col := 0
		if c.node != nil {
			col = int(c.node.StartPoint().Column)
		}
		callerID := rustOwnerAt(hc.functionBodies, funcRanges, c.line, col)
		if callerID == "" {
			continue
		}
		if h.emitRustDynamicCall(em, c, callerID, src) {
			continue
		}
		if c.isConsole {
			toNode := basetypes.ToNode{
				NodeKind: basetypes.KindFunction, Name: c.name,
				PkgName: rustStdPackage, QualName: rustStdPackage + "::" + c.name,
				SystemLayer: basetypes.SystemLayerStdlib, Language: basetypes.LanguageRust,
			}
			meta := returns.MergeReturnUsageMeta(nil, c.node, src, returns.RustReturnUsageSpec)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		if c.isSelector {
			recvType := rustReceiverTypeAt(h, hc, result, funcRanges, rustReceiverSite{callerID, c.receiver, c.line, col})
			if recvType == "" {
				recvType = hc.aliases[c.receiver]
			}
			if recvType != "" {
				methodID := findRustMethodNodeID(methodIndex, recvType, c.name)
				if methodID != "" {
					toNode := basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: rustMethodArgCount(result, methodID)}
					meta := map[string]any{}
					basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceTyped)
					meta = returns.MergeReturnUsageMeta(meta, c.node, src, returns.RustReturnUsageSpec)
					edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Meta: meta})
					result.AddEdge(edge)
					continue
				}
			}
			toNode := basetypes.ToNode{TypeName: "*", Method: c.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindMethod, IsResolved: false}
			toNode.ArgCount = rustArgCountByName(result, c.name)
			meta := map[string]any{basetypes.MetaRustRecv: c.receiver}
			basetypes.StampReceiverTypeEvidence(meta, result, recvType, basetypes.ReceiverEvidenceTyped)
			meta = returns.MergeReturnUsageMeta(meta, c.node, src, returns.RustReturnUsageSpec)
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Meta: meta})
			result.AddEdge(edge)
			continue
		}
		target, meta := h.buildRustPathCallTarget(result, methodIndex, hc.aliases, c)
		meta = returns.MergeReturnUsageMeta(meta, c.node, src, returns.RustReturnUsageSpec)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: target, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Meta: meta})
		result.AddEdge(edge)
	}
}

func (h *RustHandler) buildRustPathCallTarget(result *basetypes.ExtractionResult, methodIndex rustMethodIndex, aliases rustAliasMap, call rustDeferredCall) (basetypes.ToNode, map[string]any) {
	if call.path != "" && strings.Contains(call.path, "::") {
		receiverType, methodName := splitRustPathReceiverAndMethod(resolveRustTypeAlias(call.path, aliases))
		if receiverType != "" && methodName != "" {
			if methodID := findRustMethodNodeID(methodIndex, receiverType, methodName); methodID != "" {
				meta := map[string]any{basetypes.MetaRustPath: call.path}
				basetypes.StampReceiverTypeEvidence(meta, result, receiverType, basetypes.ReceiverEvidenceExplicit)
				return basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: rustMethodArgCount(result, methodID)}, meta
			}
		}
		toNode := basetypes.ToNode{Name: call.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: rustArgCountByName(result, call.name)}
		return toNode, map[string]any{basetypes.MetaRustPath: call.path}
	}
	toNode := basetypes.ToNode{Name: call.name, Language: basetypes.LanguageRust, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: rustArgCountByName(result, call.name)}
	return toNode, nil
}

func (h *RustHandler) emitRustDeferredReads(em *tsemitter.NodeEmitter, hc *rustHandlerContext) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	for _, r := range hc.reads {
		callerID := rustOwnerAt(hc.functionBodies, funcRanges, r.line, r.col)
		if callerID == "" {
			continue
		}
		recvType := rustReceiverTypeAt(h, hc, result, funcRanges, rustReceiverSite{callerID, r.receiver, r.line, r.col})
		fieldID := h.findRustFieldNodeID(result, recvType, r.field)
		if fieldID != "" {
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{ID: fieldID, IsResolved: true}, Kind: basetypes.EdgeReads, Line: r.line, SourceCol: r.col, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
			result.AddEdge(edge)
			continue
		}
		receiver := r.receiver
		if recvType != "" {
			receiver = recvType
		}
		meta := map[string]any(nil)
		if recvType != "" {
			meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: rustUnresolvedFieldToNode(r.field, receiver), Kind: basetypes.EdgeReads, Line: r.line, SourceCol: r.col, Meta: meta})
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredWrites(em *tsemitter.NodeEmitter, hc *rustHandlerContext) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	for _, w := range hc.writes {
		callerID := rustOwnerAt(hc.functionBodies, funcRanges, w.line, w.col)
		if callerID == "" {
			continue
		}
		recvType := rustReceiverTypeAt(h, hc, result, funcRanges, rustReceiverSite{callerID, w.receiver, w.line, w.col})
		fieldID := h.findRustFieldNodeID(result, recvType, w.field)
		if fieldID != "" {
			edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{ID: fieldID, IsResolved: true}, Kind: basetypes.EdgeWrites, Line: w.line, SourceCol: w.col, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
			result.AddEdge(edge)
			continue
		}
		receiver := w.receiver
		if recvType != "" {
			receiver = recvType
		}
		meta := map[string]any(nil)
		if recvType != "" {
			meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: rustUnresolvedFieldToNode(w.field, receiver), Kind: basetypes.EdgeWrites, Line: w.line, SourceCol: w.col, Meta: meta})
		result.AddEdge(edge)
	}
}

func (h *RustHandler) emitRustDeferredIndexReads(em *tsemitter.NodeEmitter, indexReads []rustDeferredRead) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	functionBodies := functions.BuildFunctionBodyIndex(em.Root, funcRanges, "function_item", "function_signature_item")
	for _, r := range indexReads {
		callerID := rustOwnerAt(functionBodies, funcRanges, r.line, r.col)
		if callerID == "" {
			continue
		}
		// Index access remains unresolved until an element field can be identified.
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: r.field, TypeName: r.receiver + "[]", Language: basetypes.LanguageRust, IsResolved: false},
			Kind: basetypes.EdgeReads, Line: r.line, SourceCol: r.col,
		}))
	}
}

func (h *RustHandler) emitRustDeferredIndexWrites(em *tsemitter.NodeEmitter, indexWrites []rustDeferredWrite) {
	result := em.Result
	funcRanges := h.buildRustFuncRanges(result)
	functionBodies := functions.BuildFunctionBodyIndex(em.Root, funcRanges, "function_item", "function_signature_item")
	for _, w := range indexWrites {
		callerID := rustOwnerAt(functionBodies, funcRanges, w.line, w.col)
		if callerID == "" {
			continue
		}
		// Index access remains unresolved until an element field can be identified.
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID,
			To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: w.field, TypeName: w.receiver + "[]", Language: basetypes.LanguageRust, IsResolved: false},
			Kind: basetypes.EdgeWrites, Line: w.line, SourceCol: w.col,
		}))
	}
}

// resolveRustRecvType Resolves receiver type: prefers tenv, falls back to self resolution
func (h *RustHandler) resolveRustRecvType(tenv typeEnv, result *basetypes.ExtractionResult, callerID string, receiver string) string {
	if recvType, ok := tenv[receiver]; ok && recvType != "" {
		return recvType
	}
	if receiver != "self" {
		return ""
	}
	for _, n := range result.Nodes {
		if n.ID == callerID {
			if recv, ok := n.Meta[basetypes.MetaReceiver]; ok {
				if s, ok := recv.(string); ok {
					return s
				}
			}
		}
	}
	return ""
}

func (h *RustHandler) findRustFieldNodeID(result *basetypes.ExtractionResult, receiverType string, fieldName string) string {
	if result != nil && result.FileFactIndex != nil {
		for _, node := range result.FileFactIndex.Fields(receiverType, fieldName) {
			if node != nil && node.Kind == basetypes.KindField {
				return node.ID
			}
		}
		return ""
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField || node.Name != fieldName {
			continue
		}
		if node.Meta[basetypes.MetaReceiver] == receiverType {
			return node.ID
		}
	}
	return ""
}

// rustUnresolvedFieldToNode Constructs an unresolved field target node.
func rustUnresolvedFieldToNode(fieldName string, receiver string) basetypes.ToNode {
	return basetypes.ToNode{
		NodeKind:   basetypes.KindField,
		Name:       fieldName,
		TypeName:   receiver,
		Language:   basetypes.LanguageRust,
		IsResolved: false,
	}
}
