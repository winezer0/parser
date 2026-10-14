package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goWorkflowPkgPath Temporal SDK workflow package path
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

// goTemporalRegisterKind determines whether the method is a Temporal registration auxiliary function and returns the registration type and whether it is plural.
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

// goTemporalHandlerKind determines whether the method is Temporal. The handler declares an auxiliary function in the workflow.
// Matches SetQueryHandler/GetSignalChannel/SetUpdateHandler and their WithOptions variants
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

// goTemporalHandlerName extracts the name of the handler declaration - the 2nd positional parameter (the first string literal after ctx)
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

// goTemporalDispatchArg returns the second positional parameter node of the dispatch call (workflow.ExecuteActivity(ctx, X, ...) → X)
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
		if c.Type() == "unary_expression" {
			if name := goTemporalNameFromExpr(c, src); name != "" {
				return name
			}
			continue
		}
		if c.Type() == "pointer_type" || c.Type() == "type_identifier" || c.Type() == "qualified_type" || c.Type() == "identifier" {
			return c.Content(src)
		}
	}
	return ""
}

// goTemporalNameFromExpr extracts the tail identifier name from the expression node
// Process string literal, identifier, selector_expression (return field),
// unary_expression (recursively takes operand), call_expression (recursively takes function)
func goTemporalNameFromExpr(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		value, _ := goStringLiteralValue(node, src)
		return value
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

// applyGoTemporalRegisterMeta marks the Temporal registration metadata on the call side
// Derive kind from c.tempKind("register_activity" / "register_workflow")
func (h *GoHandler) applyGoTemporalRegisterMeta(spec *tsemitter.EdgeSpec, c goDeferredCall) {
	if spec == nil || c.tempKind == "" || c.tempName == "" {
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
	meta := ensureGoEdgeSpecMeta(spec)
	spec.Vias = []string{basetypes.ViaTemporalRegister}
	meta[basetypes.MetaTemporalKind] = kind
	meta[basetypes.MetaTemporalName] = c.tempName
	if c.tempRegisteredName != "" {
		meta[basetypes.MetaTemporalRegisteredName] = c.tempRegisteredName
	}
	if c.tempRegisterPlural {
		meta[basetypes.MetaTemporalRegisterPlural] = true
	}

}

func (h *GoHandler) applyGoTemporalDispatchMeta(spec *tsemitter.EdgeSpec, c goDeferredCall) {
	meta := ensureGoEdgeSpecMeta(spec)
	spec.Vias = []string{basetypes.ViaTemporalDispatch}
	if c.tempKind != "" {
		meta[basetypes.MetaTemporalKind] = c.tempKind
	}
	if c.returnUsage != "" {
		meta[basetypes.MetaTemporalReturn] = c.returnUsage
	}
	if c.tempEnvDefault {
		meta[basetypes.MetaTemporalNameOrigin] = "env_default"
		meta[basetypes.MetaTemporalEnvSource] = c.tempEnvSource
		if c.tempDefaultConst != "" {
			meta[basetypes.MetaTemporalName] = c.tempDefaultConst
		} else {
			meta[basetypes.MetaTemporalName] = c.tempName
		}
	} else if c.tempVarTrace {
		meta[basetypes.MetaTemporalName] = c.tempName
		meta[basetypes.MetaTemporalNameOrigin] = "var_trace"
	}
}

func (h *GoHandler) markGoTemporalWrapper(em *tsemitter.NodeEmitter, callerID, kind, param string) {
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

// goTemporalSignalQueryOutKind determines whether it is an outbound signal/query call
// SignalExternalWorkflow requires receiver=="workflow" (cross-workflow signal within workflow)
// SignalWorkflow/QueryWorkflow is a client method, matched by method name
// namePos corresponds to the fourth positional parameter (ctx, wfID, runID, name)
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

// goTemporalStartKind determines whether it is a workflow startup method and returns the position of the workflow name parameter (1-based)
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
