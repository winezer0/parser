package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
)

// goQueryState 保存查询遍历期间收集的所有延迟数据
type goQueryState struct {
	calls               []goDeferredCall
	instantiates        []goDeferredTypeRef
	typeRefs            []goDeferredTypeRef
	valueSels           []goDeferredValueSel
	valueIdents         []goDeferredValueIdent
	writes              []goDeferredValueSel
	sqlEvents           []goSQLEvent
	configEvents        []goConfigEvent
	observabilityEvents []goObservabilityEvent
	pubsubEvents        []pubsubEvent
	flagEvents          []goFlagEvent
	stringEvents        []goStringEvent
	ginEvents           []goGinEvent
	wsEvents            []goGinEvent
	grpcStubVars        map[string]string
}

// goSelectorCallMatch 保存选择器调用匹配结果的结构化字段
type goSelectorCallMatch struct {
	expr     *prequery.CapturedNode
	method   string
	receiver string
}

// walkQuery 遍历 tree-sitter 查询结果，分发到对应的发射器
func (h *GoHandler) walkGoQuery(q *prequery.PreparedQuery, src []byte, em *basetypes.NodeEmitter, seenTypeName map[string]bool, paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool, imports map[string]string, tenv typeEnv, wfAlias string, state *goQueryState) {
	ctx := &goQueryWalkCtx{
		src:              src,
		em:               em,
		seenTypeName:     seenTypeName,
		paramsByFunc:     paramsByFunc,
		paramNamesByFunc: paramNamesByFunc,
		imports:          imports,
		tenv:             tenv,
		wfAlias:          wfAlias,
		state:            state,
	}
	prequery.EachMatch(q, em.Root, src, func(m prequery.QueryResult) {
		h.handleGoQueryMatch(m, ctx)
	})
}

// emitGoPlainCall 处理普通函数调用查询结果
func (h *GoHandler) emitGoPlainCall(
	m prequery.QueryResult, filePath string, src []byte, state *goQueryState,
) {
	expr := m.Captures["call.expr"]
	callName := m.Captures["call.name"].Text
	state.calls = append(state.calls, goDeferredCall{
		callName: callName,
		line:     expr.StartLine + 1,
		spawn:    isGoroutineSpawn(expr.Node),
		callNode: expr.Node,
	})
	if path, ok := detectGoWebSocket(expr.Node, "", callName, src); ok {
		state.wsEvents = append(state.wsEvents, goGinEvent{
			method: callName, path: path, line: expr.StartLine + 1,
		})
	}
}

// emitGoSelectorCall 处理选择器方法调用查询结果
func (h *GoHandler) emitGoSelectorCall(
	m prequery.QueryResult, filePath string, src []byte,
	imports map[string]string, wfAlias string, tenv typeEnv,
	state *goQueryState,
) {
	sel := goSelectorCallFromMatch(m)
	dc := h.goDeferredSelectorCall(sel, src, wfAlias)
	state.calls = append(state.calls, dc)
	appendGoSelectorFrameworkEvents(sel, src, imports, state)
}

// goSelectorCallFromMatch 从查询匹配结果中提取选择器调用字段
func goSelectorCallFromMatch(m prequery.QueryResult) goSelectorCallMatch {
	return goSelectorCallMatch{
		expr:     m.Captures["callm.expr"],
		method:   m.Captures["callm.method"].Text,
		receiver: m.Captures["callm.receiver"].Text,
	}
}

// goDeferredSelectorCall 构造选择器调用延迟边，并补充 gRPC/Temporal 元数据
func (h *GoHandler) goDeferredSelectorCall(sel goSelectorCallMatch, src []byte, wfAlias string) goDeferredCall {
	dc := goDeferredCall{
		method:     sel.method,
		receiver:   sel.receiver,
		line:       sel.expr.StartLine + 1,
		isSelector: true,
		spawn:      isGoroutineSpawn(sel.expr.Node),
		callNode:   sel.expr.Node,
	}
	if svc, argNode, ok := grpcRegisterArgNode(sel.expr.Node, sel.method); ok {
		dc.grpcRegService = svc
		dc.grpcRegArgNode = argNode
	}
	return h.enrichGoSelectorTemporal(dc, sel, src, wfAlias)
}

// enrichGoSelectorTemporal 识别选择器调用中的 Temporal 语义
func (h *GoHandler) enrichGoSelectorTemporal(dc goDeferredCall, sel goSelectorCallMatch, src []byte, wfAlias string) goDeferredCall {
	canonRecv := goCanonicalWorkflowReceiver(sel.receiver, wfAlias)
	if kind, _, ok := goTemporalDispatchKind(canonRecv, sel.method); ok {
		return h.enrichGoTemporalDispatch(dc, sel, src, kind)
	}
	if kind, plural, ok := goTemporalRegisterKind(sel.method); ok {
		return enrichGoTemporalRegister(dc, sel, src, kind, plural)
	}
	if hkind, ok := goTemporalHandlerKind(canonRecv, sel.method); ok {
		return enrichGoTemporalHandler(dc, sel, src, hkind)
	}
	if okind, namePos, ok := goTemporalSignalQueryOutKind(canonRecv, sel.method); ok {
		return enrichGoTemporalSignalQuery(dc, sel, src, okind, namePos)
	}
	if wfPos, ok := goTemporalStartKind(sel.method); ok {
		return enrichGoTemporalStart(dc, sel, src, wfPos)
	}
	return dc
}

// enrichGoTemporalDispatch 补充分发类 Temporal 调用元数据
func (h *GoHandler) enrichGoTemporalDispatch(dc goDeferredCall, sel goSelectorCallMatch, src []byte, kind string) goDeferredCall {
	nameArg := goTemporalDispatchArg(sel.expr.Node)
	if nameArg == nil {
		return dc
	}
	dc.tempKind = kind
	dc.tempName = goTemporalNameFromExpr(nameArg, src)
	// 当分发名称为标识符（变量）时，尝试 env-default 和 var-trace 追踪
	if dc.tempName != "" && nameArg.Type() == "identifier" {
		return h.enrichGoTemporalDispatchIdentifier(dc, sel, src)
	}
	return dc
}

// enrichGoTemporalDispatchIdentifier 追踪标识符形式的 Temporal 分发名称
func (h *GoHandler) enrichGoTemporalDispatchIdentifier(dc goDeferredCall, sel goSelectorCallMatch, src []byte) goDeferredCall {
	// 环境变量默认值追踪 (GF-1)
	if litDef, constName, source, envOK := goTemporalEnvDefaultName(sel.expr.Node, dc.tempName, src, h.envHelperExtra); envOK {
		dc.tempEnvDefault = true
		dc.tempEnvSource = source
		applyGoTemporalNameTrace(&dc, litDef, constName)
		return dc
	}
	// 变量追踪回退 (GF-2)
	if litDef, constName, varOK := goTemporalVarTrace(sel.expr.Node, dc.tempName, src); varOK {
		dc.tempVarTrace = true
		applyGoTemporalNameTrace(&dc, litDef, constName)
	}
	return dc
}

// applyGoTemporalNameTrace 应用 Temporal 名称追踪结果
func applyGoTemporalNameTrace(dc *goDeferredCall, litDef, constName string) {
	if litDef != "" {
		dc.tempName = litDef
	}
	if constName != "" {
		dc.tempDefaultConst = constName
	}
}

// enrichGoTemporalRegister 补充注册类 Temporal 调用元数据
func enrichGoTemporalRegister(dc goDeferredCall, sel goSelectorCallMatch, src []byte, kind string, plural bool) goDeferredCall {
	if plural {
		return enrichGoTemporalPluralRegister(dc, sel, src, kind)
	}
	name := goTemporalRegisterName(sel.expr.Node, src)
	if name == "" {
		return dc
	}
	dc.tempKind = "register_" + kind
	dc.tempName = name
	if override := goTemporalRegisterNameOverride(sel.expr.Node, src); override != "" {
		dc.tempRegisteredName = override
	}
	return dc
}

// enrichGoTemporalPluralRegister 补充复数注册类 Temporal 调用元数据
func enrichGoTemporalPluralRegister(dc goDeferredCall, sel goSelectorCallMatch, src []byte, kind string) goDeferredCall {
	if st := goTemporalRegisterStructType(sel.expr.Node, src); st != "" {
		dc.tempKind = "register_" + kind
		dc.tempName = st
		dc.tempRegisterPlural = true
		return dc
	}
	if name := goTemporalRegisterName(sel.expr.Node, src); name != "" {
		dc.tempKind = "register_" + kind
		dc.tempName = name
	}
	return dc
}

// enrichGoTemporalHandler 补充 handler 类 Temporal 调用元数据
func enrichGoTemporalHandler(dc goDeferredCall, sel goSelectorCallMatch, src []byte, kind string) goDeferredCall {
	if name := goTemporalHandlerName(sel.expr.Node, src); name != "" {
		dc.tempHandlerKind = kind
		dc.tempName = name
	}
	return dc
}

// enrichGoTemporalSignalQuery 补充 signal/query 类 Temporal 输出元数据
func enrichGoTemporalSignalQuery(dc goDeferredCall, sel goSelectorCallMatch, src []byte, kind string, namePos int) goDeferredCall {
	if name := goTemporalNthStringLiteralArg(sel.expr.Node, namePos, src); name != "" {
		dc.tempOutKind = kind
		dc.tempName = name
	}
	return dc
}

// enrichGoTemporalStart 补充 workflow start 目标名称
func enrichGoTemporalStart(dc goDeferredCall, sel goSelectorCallMatch, src []byte, wfPos int) goDeferredCall {
	if name := goTemporalNthArgName(sel.expr.Node, wfPos, src); name != "" {
		dc.tempStartName = name
	}
	return dc
}

// appendGoSelectorFrameworkEvents 追加选择器调用上的框架与字面量事件
func appendGoSelectorFrameworkEvents(sel goSelectorCallMatch, src []byte, imports map[string]string, state *goQueryState) {
	expr := sel.expr
	method := sel.method
	receiver := sel.receiver
	// SQL 调用检测
	if tables, cols, query, ok := detectGoSQLCall(expr.Node, method, src); ok {
		state.sqlEvents = append(state.sqlEvents, goSQLEvent{
			method: method, tables: tables, columns: cols,
			query: query, line: expr.StartLine + 1,
		})
	}
	// 配置键检测
	if source, op, key, ok := detectGoConfigKey(expr.Node, receiver, method, src); ok {
		if goConfigSourceImported(source, imports) {
			state.configEvents = append(state.configEvents, goConfigEvent{
				source: source, op: op, method: method,
				key: key, line: expr.StartLine + 1,
			})
		}
	}
	// 可观测性事件检测
	if name, ok := detectGoLogEvent(expr.Node, method, src); ok {
		state.observabilityEvents = append(state.observabilityEvents, goObservabilityEvent{
			method: method, name: name, line: expr.StartLine + 1,
		})
	}
	// Pub/Sub 检测
	if ev, ok := detectGoPubsubCall(expr.Node, method, src); ok {
		state.pubsubEvents = append(state.pubsubEvents, ev)
	}
	// 功能标志检测
	if provider, name, ok := detectGoFlagCheck(expr.Node, method, src); ok {
		state.flagEvents = append(state.flagEvents, goFlagEvent{
			provider: provider, method: method, name: name, line: expr.StartLine + 1,
		})
	}
	// 指标字符串检测
	if name, ok := detectGoMetric(expr.Node, method, src); ok {
		state.stringEvents = append(state.stringEvents, goStringEvent{
			context: stringCtxMetric, method: method, value: name, line: expr.StartLine + 1,
		})
	}
	// 错误消息检测
	if msg, ok := detectGoErrorMessage(expr.Node, receiver, method, src); ok {
		state.stringEvents = append(state.stringEvents, goStringEvent{
			context: stringCtxErrorMsg, method: receiver + "." + method, value: msg, line: expr.StartLine + 1,
		})
	}
	// 路由检测
	if route, ok := detectGoRoute(expr.Node, method, src); ok {
		state.stringEvents = append(state.stringEvents, goStringEvent{
			context: stringCtxRoute, method: method, value: route, line: expr.StartLine + 1,
		})
	}
	// Gin 路由检测
	if path, ok := detectGoGinRoute(expr.Node, receiver, method, src); ok {
		state.ginEvents = append(state.ginEvents, goGinEvent{
			method: method, path: path, line: expr.StartLine + 1,
		})
	}
	// WebSocket 检测
	if path, ok := detectGoWebSocket(expr.Node, receiver, method, src); ok {
		state.wsEvents = append(state.wsEvents, goGinEvent{
			method: method, path: path, line: expr.StartLine + 1,
		})
	}
}
