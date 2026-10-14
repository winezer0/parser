package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cEmitFieldAccess emits canonical field read and write edges in one structural pass.
func (h *CHandler) cEmitFieldAccess(exprs []cDeferredFieldExpr, bodies *functions.FunctionBodyIndex, tenv *cTypeEnv, em *tsemitter.NodeEmitter) {
	for _, expr := range exprs {
		callerID := cOwnerAtNode(bodies, expr.node)
		if callerID == "" {
			continue
		}
		receiverType := h.cResolveReceiver(expr.argName, callerID, expr.argNode, tenv)
		toNode := basetypes.ToNode{}
		if resolvedID := h.cResolveFieldID(receiverType, expr.name, em.Result); resolvedID != "" {
			toNode = basetypes.ToNodeFromID(resolvedID)
		} else {
			toNode = basetypes.ToNode{Name: receiverType + "." + expr.name, Language: basetypes.LanguageC, NodeKind: basetypes.KindField, IsResolved: false}
		}
		meta := map[string]any(nil)
		if receiverType != "" {
			meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		kind := basetypes.EdgeReads
		if expr.isWrite {
			kind = basetypes.EdgeWrites
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: kind, SourceFile: em.FilePath, SourceNode: expr.node, Line: expr.line, Meta: meta}))
	}
}

// cIsFieldExprWrite detects a field expression on an assignment's left side.
func cIsFieldExprWrite(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	parent := node.Parent()
	if parent == nil || parent.Type() != "assignment_expression" {
		return false
	}
	left := parent.ChildByFieldName("left")
	if left == nil {
		return false
	}
	return node.Equal(left)
}

// cResolveReceiver infers the receiver's base type from named locals and parameters.
func (h *CHandler) cResolveReceiver(varName, callerID string, use *sitter.Node, tenv *cTypeEnv) string {
	if use == nil || use.Type() != "identifier" {
		return ""
	}
	if binding := tenv.resolve(callerID, varName, use); binding != nil {
		return binding.typeName
	}
	return ""
}

// cResolveFieldID looks up a field by receiver type and field name.
func (h *CHandler) cResolveFieldID(receiverType, fieldName string, result *basetypes.ExtractionResult) string {
	if result == nil {
		return ""
	}
	if result.FileFactIndex != nil {
		for _, node := range result.FileFactIndex.Fields(receiverType, fieldName) {
			if node != nil && node.Kind == basetypes.KindField {
				return node.ID
			}
		}
		return ""
	}
	for _, n := range result.Nodes {
		if n == nil || n.Kind != basetypes.KindField || n.Name != fieldName {
			continue
		}
		if n.Meta[basetypes.MetaReceiver] == receiverType {
			return n.ID
		}
	}
	return ""
}
