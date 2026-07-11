package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// goWorkflowPkgPath Temporal SDK workflow 包路径
const goWorkflowPkgPath = "go.temporal.io/sdk/workflow"

func goTemporalDispatchKind(receiver, method string) (kind string, local bool, ok bool) {
	if receiver != "workflow" {
		return "", false, false
	}
	switch method {
	case "ExecuteActivity", "ExecuteLocalActivity":
		return "activity", method == "ExecuteLocalActivity", true
	case "ExecuteChildWorkflow":
		return "child_workflow", false, true
	case "NewTimer":
		return "timer", false, true
	case "Sleep":
		return "sleep", false, true
	case "Go":
		return "go", true, true
	case "NewSelector":
		return "selector", false, true
	case "NewChannel":
		return "channel", false, true
	case "NewBufferedChannel":
		return "channel", false, true
	}
	return "", false, false
}

// goTemporalRegisterKind 判断方法是否为 Temporal 注册辅助函数，返回注册类型和是否复数
func goTemporalRegisterKind(method string) (kind string, plural bool, ok bool) {
	switch method {
	case "RegisterActivity", "RegisterActivityWithOptions":
		return "activity", false, true
	case "RegisterWorkflow", "RegisterWorkflowWithOptions":
		return "workflow", false, true
	case "RegisterActivities":
		return "activity", true, true
	}
	return "", false, false
}

// goTemporalHandlerKind 判断方法是否为 Temporal 工作流内 handler 声明辅助函数
// 匹配 SetQueryHandler/GetSignalChannel/SetUpdateHandler 及其 WithOptions 变体
func goTemporalHandlerKind(receiver, method string) (kind string, ok bool) {
	if receiver != "workflow" {
		return "", false
	}
	switch method {
	case "SetQueryHandler", "SetQueryHandlerWithOptions":
		return "query", true
	case "GetSignalChannel", "GetSignalChannelWithOptions":
		return "signal", true
	case "SetUpdateHandler", "SetUpdateHandlerWithOptions":
		return "update", true
	}
	return "", false
}

// goTemporalHandlerName 提取 handler 声明的名称 — 第 2 个位置参数（ctx 之后的第一个字符串字面量）
func goTemporalHandlerName(callNode *sitter.Node, src []byte) string {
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
		if count == 2 {
			if c.Type() == "interpreted_string_literal" || c.Type() == "raw_string_literal" {
				return goTemporalNameFromExpr(c, src)
			}
			return ""
		}
	}
	return ""
}

// goTemporalDispatchArg 返回调度调用的第 2 个位置参数节点（workflow.ExecuteActivity(ctx, X, ...) → X）
func goTemporalDispatchArg(callNode *sitter.Node) *sitter.Node {
	if callNode == nil || callNode.Type() != "call_expression" {
		return nil
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return nil
	}
	count := 0
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		count++
		if count == 2 {
			return c
		}
	}
	return nil
}

func goTemporalRegisterName(callNode *sitter.Node, src []byte) string {
	if callNode == nil || callNode.Type() != "call_expression" {
		return ""
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return ""
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "pointer_type" || c.Type() == "type_identifier" || c.Type() == "qualified_type" || c.Type() == "identifier" {
			return c.Content(src)
		}
	}
	return ""
}

// goTemporalNameFromExpr 从表达式节点提取尾部标识符名称
// 处理 string literal、identifier、selector_expression（返回 field）、
// unary_expression（递归取 operand）、call_expression（递归取 function）
func goTemporalNameFromExpr(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		text := node.Content(src)
		if len(text) >= 2 && (text[0] == '"' || text[0] == '`') {
			return text[1 : len(text)-1]
		}
		return text
	case "identifier":
		return node.Content(src)
	case "selector_expression":
		if field := node.ChildByFieldName("field"); field != nil {
			return field.Content(src)
		}
	case "unary_expression":
		if op := node.ChildByFieldName("operand"); op != nil {
			return goTemporalNameFromExpr(op, src)
		}
	case "call_expression":
		if fn := node.ChildByFieldName("function"); fn != nil {
			return goTemporalNameFromExpr(fn, src)
		}
	}
	return ""
}

// applyGoTemporalRegisterMeta 在调用边上标记 Temporal 注册元数据
// 从 c.tempKind（"register_activity" / "register_workflow"）派生 kind
func (h *GoHandler) applyGoTemporalRegisterMeta(edge *basetypes.Edge, c goDeferredCall) {
	if edge == nil || c.tempKind == "" || c.tempName == "" {
		return
	}
	var kind string
	switch c.tempKind {
	case "register_activity":
		kind = "activity"
	case "register_workflow":
		kind = "workflow"
	default:
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta[basetypes.MetaVia] = basetypes.ViaTemporalRegister
	edge.Meta[basetypes.MetaTemporalKind] = kind
	edge.Meta[basetypes.MetaTemporalName] = c.tempName
	if c.tempRegisteredName != "" {
		edge.Meta[basetypes.MetaTemporalRegisteredName] = c.tempRegisteredName
	}
	if c.tempRegisterPlural {
		edge.Meta[basetypes.MetaTemporalRegisterPlural] = true
	}

}

func (h *GoHandler) applyGoTemporalDispatchMeta(edge *basetypes.Edge, c goDeferredCall) {
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta[basetypes.MetaVia] = "temporal.dispatch"
	if c.tempKind != "" {
		edge.Meta[basetypes.MetaTemporalKind] = c.tempKind
	}
	if c.returnUsage != "" {
		edge.Meta[basetypes.MetaTemporalReturn] = c.returnUsage
	}
}

func (h *GoHandler) markGoTemporalWrapper(em *basetypes.NodeEmitter, callerID, kind, param string) {
	for _, n := range em.Result.Nodes {
		if n.ID != callerID {
			continue
		}
		if n.Meta == nil {
			n.Meta = map[string]any{}
		}
		n.Meta[basetypes.MetaTemporalWrapper] = map[string]string{basetypes.MetaKind: kind, "param": param}
		return
	}
}

// goTemporalSignalQueryOutKind 判断是否为出站信号/查询调用
// SignalExternalWorkflow 需要 receiver=="workflow"（工作流内跨工作流信号）
// SignalWorkflow/QueryWorkflow 是 client 方法，按方法名匹配
// namePos 对应第 4 个位置参数（ctx, wfID, runID, name）
func goTemporalSignalQueryOutKind(receiver, method string) (kind string, namePos int, ok bool) {
	switch method {
	case "SignalExternalWorkflow":
		if receiver == "workflow" {
			return "signal", 4, true
		}
	case "SignalWorkflow":
		return "signal", 4, true
	case "QueryWorkflow":
		return "query", 4, true
	}
	return "", 0, false
}

// goTemporalStartKind 判断是否为工作流启动方法，返回工作流名称参数的位置（1-based）
// client.ExecuteWorkflow(ctx, opts, workflow, args...) → workflow @ 3
// client.SignalWithStartWorkflow(ctx, wfID, sig, arg, opts, workflow, args...) → workflow @ 6
func goTemporalStartKind(method string) (wfPos int, ok bool) {
	switch method {
	case "ExecuteWorkflow":
		return 3, true
	case "SignalWithStartWorkflow":
		return 6, true
	}
	return 0, false
}
