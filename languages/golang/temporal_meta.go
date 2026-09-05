package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goTemporalNthStringLiteralArg returns the string literal value of the nth (1-based) positional argument
// Only interpreted_string_literal / raw_string_literal is accepted, identifier is not accepted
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

// goTemporalNthArgName reduces the nth (1-based) positional argument to the trailing identifier name
// Accept func reference, selector, string type name, reduce by goTemporalNameFromExpr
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

// applyGoTemporalHandlerMeta marks the Temporal handler metadata on the call side
// via=temporal.handler, temporal_kind=query/signal/update, temporal_name=handler name
func (h *GoHandler) applyGoTemporalHandlerMeta(spec *tsemitter.EdgeSpec, c goDeferredCall) {
	if spec == nil || c.tempHandlerKind == "" || c.tempName == "" {
		return
	}
	meta := ensureGoEdgeSpecMeta(spec)
	spec.Vias = []string{basetypes.ViaTemporalHandler}
	meta[basetypes.MetaTemporalKind] = c.tempHandlerKind
	meta[basetypes.MetaTemporalName] = c.tempName
}

// applyGoTemporalSignalQueryMeta marks outbound signal/query metadata on the call side
// via=temporal.signal-send or temporal.query-call
func (h *GoHandler) applyGoTemporalSignalQueryMeta(spec *tsemitter.EdgeSpec, c goDeferredCall) {
	if spec == nil || c.tempOutKind == "" || c.tempName == "" {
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
	meta := ensureGoEdgeSpecMeta(spec)
	spec.Vias = []string{via}
	meta[basetypes.MetaTemporalKind] = c.tempOutKind
	meta[basetypes.MetaTemporalName] = c.tempName
}

// applyGoTemporalStartMeta marks the workflow start metadata on the call side
// via=temporal.start, temporal_kind=workflow, temporal_name=Started workflow name
func (h *GoHandler) applyGoTemporalStartMeta(spec *tsemitter.EdgeSpec, c goDeferredCall) {
	if spec == nil || c.tempStartName == "" {
		return
	}
	meta := ensureGoEdgeSpecMeta(spec)
	spec.Vias = []string{basetypes.ViaTemporalStart}
	meta[basetypes.MetaTemporalKind] = "workflow"
	meta[basetypes.MetaTemporalName] = c.tempStartName
}

// goTemporalCallArgNames extracts the call parameter name list for wrapper-following
// Qualified parameters: string literal, selector, identifier starting with uppercase, or caller parameter (forwarded-param)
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

// attachGoTemporalCallArgNames attaches arg_names + callee metadata to the call side
func (h *GoHandler) attachGoTemporalCallArgNames(spec *tsemitter.EdgeSpec, c goDeferredCall, callNode *sitter.Node, src []byte, callerParams map[string]bool) {
	names, ok := goTemporalCallArgNames(callNode, src, callerParams)
	if !ok {
		return
	}
	meta := ensureGoEdgeSpecMeta(spec)
	meta[basetypes.MetaArgNames] = names
	if c.isSelector {
		meta[basetypes.MetaCallee] = c.method
	} else if c.callName != "" {
		meta[basetypes.MetaCallee] = c.callName
	}
}
