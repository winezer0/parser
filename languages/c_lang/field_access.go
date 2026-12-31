package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cEmitFieldAccess emits canonical field read and write edges in one structural pass.
func (h *CHandler) cEmitFieldAccess(exprs []cDeferredFieldExpr, bodies *functions.FunctionBodyIndex, tenv *cDeclarationContext, em *tsemitter.NodeEmitter) {
	for _, expr := range exprs {
		callerID := cOwnerAtNode(bodies, expr.node)
		if callerID == "" {
			continue
		}
		receiverType := h.cResolveReceiver(expr.argName, callerID, expr.argNode, tenv)
		toNode := basetypes.ToNode{}
		if resolvedID := h.cResolveFieldID(receiverType, expr.name, em.Result); resolvedID != "" {
			toNode = em.Result.EndpointIdentity(resolvedID)
		} else {
			toNode = basetypes.ToNode{Name: expr.name, TypeName: receiverType, Language: basetypes.LanguageC, NodeKind: basetypes.KindField, IsResolved: false}
			if receiverType == "" {
				toNode.Name = "." + expr.name
			}
		}
		meta := map[string]any{basetypes.MetaLexicalName: expr.argName, basetypes.MetaLexicalNamespace: ""}
		if receiverType != "" {
			meta[basetypes.MetaReceiverType] = receiverType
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
func (h *CHandler) cResolveReceiver(varName, callerID string, use *sitter.Node, tenv *cDeclarationContext) string {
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
	if result == nil || receiverType == "" {
		return ""
	}
	owners := map[string]bool{}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindType && node.Name == receiverType && node.Meta[basetypes.MetaTypeAlias] != true {
			owners[node.ID] = true
		}
	}
	if len(owners) > 1 {
		return ""
	}
	nodes := result.Nodes
	if result.FileFactIndex != nil {
		nodes = result.FileFactIndex.Fields(receiverType, fieldName)
	}
	selected := ""
	for _, node := range nodes {
		if node == nil || node.Kind != basetypes.KindField || node.Name != fieldName || node.Meta[basetypes.MetaReceiver] != receiverType {
			continue
		}
		if selected != "" && selected != node.ID {
			return ""
		}
		selected = node.ID
	}
	return selected
}
