package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

func goReceiverFieldCallType(receiver string, ctx goAdvancedCallCtx) string {
	recvName := ctx.recvNameByID[ctx.callerID]
	fieldName, ok := ownReceiverField(receiver, recvName)
	if !ok || strings.Contains(fieldName, ".") {
		return ""
	}
	ownerType := goCallerReceiverType(ctx.callerID, ctx.em.Result)
	if ownerType == "" {
		return ""
	}
	var fields []*basetypes.Node
	if ctx.em.Result.FileFactIndex != nil {
		fields = ctx.em.Result.FileFactIndex.Fields(strings.TrimPrefix(ownerType, "*"), fieldName)
	}
	if len(fields) == 0 {
		for _, node := range ctx.em.Result.Nodes {
			if node != nil && node.Kind == basetypes.KindField && node.Name == fieldName &&
				strings.TrimPrefix(node.TypeName, "*") == strings.TrimPrefix(ownerType, "*") {
				fields = append(fields, node)
			}
		}
	}
	if len(fields) != 1 || fields[0].Meta == nil {
		return ""
	}
	fieldType, _ := fields[0].Meta[basetypes.MetaFieldType].(string)
	return normalizeGoTypeName(fieldType)
}

func goCallerReceiverType(callerID string, result *basetypes.ExtractionResult) string {
	if result == nil {
		return ""
	}
	var caller *basetypes.Node
	if result.FileFactIndex != nil {
		caller = result.FileFactIndex.Node(callerID)
	}
	if caller == nil {
		for _, node := range result.Nodes {
			if node != nil && node.ID == callerID {
				caller = node
				break
			}
		}
	}
	if caller == nil {
		return ""
	}
	if receiver, _ := caller.Meta[basetypes.MetaReceiver].(string); receiver != "" {
		return normalizeGoTypeName(receiver)
	}
	return normalizeGoTypeName(caller.TypeName)
}
