package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// goTemporalNthStringLiteralArg 返回第 n 个（1-based）位置参数的字符串字面量值
// 只接受 interpreted_string_literal / raw_string_literal，不接受 identifier
func goTemporalNthStringLiteralArg(callNode *sitter.Node, n int, src []byte) string {
	if callNode == nil || callNode.Type() != "call_expression" {
		return ""
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return ""
	}
	count := 0
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		count++
		if count == n {
			if c.Type() == "interpreted_string_literal" || c.Type() == "raw_string_literal" {
				return goTemporalNameFromExpr(c, src)
			}
			return ""
		}
	}
	return ""
}

// goTemporalNthArgName 将第 n 个（1-based）位置参数归约为尾部标识符名称
// 接受 func 引用、selector、字符串类型名，通过 goTemporalNameFromExpr 归约
func goTemporalNthArgName(callNode *sitter.Node, n int, src []byte) string {
	if callNode == nil || callNode.Type() != "call_expression" {
		return ""
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return ""
	}
	count := 0
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		count++
		if count == n {
			return goTemporalNameFromExpr(c, src)
		}
	}
	return ""
}

// applyGoTemporalHandlerMeta 在调用边上标记 Temporal handler 元数据
// via=temporal.handler, temporal_kind=query/signal/update, temporal_name=handler名称
func (h *GoHandler) applyGoTemporalHandlerMeta(edge *basetypes.Edge, c goDeferredCall) {
	if edge == nil || c.tempHandlerKind == "" || c.tempName == "" {
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta[basetypes.MetaVia] = "temporal.handler"
	edge.Meta[basetypes.MetaTemporalKind] = c.tempHandlerKind
	edge.Meta[basetypes.MetaTemporalName] = c.tempName
}

// applyGoTemporalSignalQueryMeta 在调用边上标记出站信号/查询元数据
// via=temporal.signal-send 或 temporal.query-call
func (h *GoHandler) applyGoTemporalSignalQueryMeta(edge *basetypes.Edge, c goDeferredCall) {
	if edge == nil || c.tempOutKind == "" || c.tempName == "" {
		return
	}
	var via string
	switch c.tempOutKind {
	case "signal":
		via = basetypes.ViaTemporalSignalSend
	case "query":
		via = basetypes.ViaTemporalQueryCall
	default:
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta[basetypes.MetaVia] = via
	edge.Meta[basetypes.MetaTemporalKind] = c.tempOutKind
	edge.Meta[basetypes.MetaTemporalName] = c.tempName
}

// applyGoTemporalStartMeta 在调用边上标记工作流启动元数据
// via=temporal.start, temporal_kind=workflow, temporal_name=启动的工作流名称
func (h *GoHandler) applyGoTemporalStartMeta(edge *basetypes.Edge, c goDeferredCall) {
	if edge == nil || c.tempStartName == "" {
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta[basetypes.MetaVia] = basetypes.ViaTemporalStart
	edge.Meta[basetypes.MetaTemporalKind] = "workflow"
	edge.Meta[basetypes.MetaTemporalName] = c.tempStartName
}

// goTemporalCallArgNames 提取调用参数名列表，用于 wrapper-following
// 合格参数：string literal、selector、大写开头的 identifier，或调用者参数（forwarded-param）
func goTemporalCallArgNames(callNode *sitter.Node, src []byte, callerParams map[string]bool) ([]string, bool) {
	if callNode == nil || callNode.Type() != "call_expression" {
		return nil, false
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return nil, false
	}
	const maxArgs = 8
	var out []string
	qualifying := false
	count := 0
	for i := 0; i < int(args.NamedChildCount()) && count < maxArgs; i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		count++
		name := ""
		switch c.Type() {
		case "interpreted_string_literal", "raw_string_literal":
			name = goTemporalNameFromExpr(c, src)
			qualifying = true
		case "selector_expression":
			name = goTemporalNameFromExpr(c, src)
			qualifying = true
		case "identifier":
			name = c.Content(src)
			if len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z' {
				qualifying = true
			} else if callerParams[name] {
				qualifying = true
			}
		}
		out = append(out, name)
	}
	if !qualifying {
		return nil, false
	}
	return out, true
}

// attachGoTemporalCallArgNames 附加 arg_names + callee 元数据到调用边
func (h *GoHandler) attachGoTemporalCallArgNames(edge *basetypes.Edge, c goDeferredCall, callNode *sitter.Node, src []byte, callerParams map[string]bool) {
	names, ok := goTemporalCallArgNames(callNode, src, callerParams)
	if !ok {
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta["arg_names"] = names
	if c.isSelector {
		edge.Meta[basetypes.MetaCallee] = c.method
	} else if c.callName != "" {
		edge.Meta[basetypes.MetaCallee] = c.callName
	}
}
