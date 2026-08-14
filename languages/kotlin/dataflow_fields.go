package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKotlinMemberRead emits a resolved or unresolved Kotlin field read.
func (w *ktFlowWalker) emitKotlinMemberRead(node *sitter.Node, line int) {
	field, receiverType := w.resolveKotlinFieldAccess(node)
	if field.id != "" && receiverType != "" {
		edge := basetypes.MakeEdge(w.ownerID, basetypes.ToNode{ID: field.id, IsResolved: true}, basetypes.EdgeReads, w.filePath, line)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		return
	}
	receiverNode := kotlinNavigationReceiver(node)
	fieldName := kotlinNavigationFieldName(node, w.src)
	if receiverNode == nil || fieldName == "" {
		return
	}
	receiverText := receiverNode.Content(w.src)
	if receiverText == "" {
		return
	}
	refName := receiverText + "." + fieldName
	if receiverType != "" {
		refName = receiverType + "." + fieldName
	}
	edge := basetypes.MakeEdge(w.ownerID, basetypes.ToNode{NodeKind: basetypes.KindField, Name: refName, Language: basetypes.LanguageKotlin, IsResolved: false}, basetypes.EdgeReads, w.filePath, line)
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

// emitKotlinMemberWrite emits a resolved or unresolved Kotlin field write.
func (w *ktFlowWalker) emitKotlinMemberWrite(receiver *sitter.Node, fieldName string, line int) {
	receiverType := w.resolveKotlinExprType(receiver)
	if receiverType != "" {
		if field, ok := w.fieldIndex[receiverType+"::"+fieldName]; ok && field.id != "" {
			edge := basetypes.MakeEdge(w.ownerID, basetypes.ToNode{ID: field.id, IsResolved: true}, basetypes.EdgeWrites, w.filePath, line)
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
			return
		}
	}
	receiverText := ""
	if receiver != nil {
		receiverText = receiver.Content(w.src)
	}
	if receiverText == "" || fieldName == "" {
		return
	}
	refName := receiverText + "." + fieldName
	if receiverType != "" {
		refName = receiverType + "." + fieldName
	}
	edge := basetypes.MakeEdge(w.ownerID, basetypes.ToNode{NodeKind: basetypes.KindField, Name: refName, Language: basetypes.LanguageKotlin, IsResolved: false}, basetypes.EdgeWrites, w.filePath, line)
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}
