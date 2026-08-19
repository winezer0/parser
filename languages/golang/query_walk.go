package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// goQueryState holds all latency data collected during query traversal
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
	routerFacts         []goRouterFactEvent
	wsEvents            []goGinEvent
	grpcStubVars        map[string]string
}

// goSelectorCallMatch A structured field that holds selector call matching results
type goSelectorCallMatch struct {
	expr     *prequery.CapturedNode
	method   string
	receiver string
}

// walkQuery traverses the tree-sitter query results and distributes them to the corresponding emitters
func (h *GoHandler) walkGoQuery(q *prequery.PreparedQuery, src []byte, em *tsemitter.NodeEmitter, seenTypeName map[string]bool, paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool, imports map[string]string, tenv typeEnv, wfAlias string, state *goQueryState) {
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

// emitGoPlainCall processes ordinary function call query results
func (h *GoHandler) emitGoPlainCall(
	m prequery.QueryResult, filePath string, src []byte, state *goQueryState,
) {
	expr := m.Captures["call.expr"]
	callName := m.Captures["call.name"].Text
	if kind, ok := builtin.Lookup(basetypes.LanguageGo, callName); ok && kind == builtin.BuiltinType {
		return
	}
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

// emitGoSelectorCall handles selector method call query results
func (h *GoHandler) emitGoSelectorCall(
	m prequery.QueryResult, filePath string, src []byte,
	imports map[string]string, wfAlias string, tenv typeEnv,
	state *goQueryState,
) {
	sel := goSelectorCallFromMatch(m)
	dc := h.goDeferredSelectorCall(sel, src, wfAlias)
	state.calls = append(state.calls, dc)
	appendGoSelectorFrameworkEvents(sel, src, imports, state)
	if fact, ok := detectGoRouterFact(sel, src, imports); ok {
		state.routerFacts = append(state.routerFacts, fact)
	}
}

// goSelectorCallFromMatch extracts selector call fields from query match results
func goSelectorCallFromMatch(m prequery.QueryResult) goSelectorCallMatch {
	return goSelectorCallMatch{
		expr:     m.Captures["callm.expr"],
		method:   m.Captures["callm.method"].Text,
		receiver: m.Captures["callm.receiver"].Text,
	}
}

// goDeferredSelectorCall constructs a selector to call the delayed edge and supplements gRPC/Temporal metadata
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

// enrichGoSelectorTemporal recognizes Temporal semantics in selector calls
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

// enrichGoTemporalDispatch supplement distribution class Temporal call metadata
func (h *GoHandler) enrichGoTemporalDispatch(dc goDeferredCall, sel goSelectorCallMatch, src []byte, kind string) goDeferredCall {
	nameArg := goTemporalDispatchArg(sel.expr.Node)
	if nameArg == nil {
		return dc
	}
	dc.tempKind = kind
	dc.tempName = goTemporalNameFromExpr(nameArg, src)
	// When the distribution name is an identifier (variable), try env-default and var-trace tracing
	if dc.tempName != "" && nameArg.Type() == "identifier" {
		return h.enrichGoTemporalDispatchIdentifier(dc, sel, src)
	}
	return dc
}

// enrichGoTemporalDispatchIdentifier Temporal distribution name as tracking identifier
func (h *GoHandler) enrichGoTemporalDispatchIdentifier(dc goDeferredCall, sel goSelectorCallMatch, src []byte) goDeferredCall {
	// Environment variable default value tracking (GF-1)
	if litDef, constName, source, envOK := goTemporalEnvDefaultName(sel.expr.Node, dc.tempName, src, h.envHelperExtra); envOK {
		dc.tempEnvDefault = true
		dc.tempEnvSource = source
		applyGoTemporalNameTrace(&dc, litDef, constName)
		return dc
	}
	// Variable tracking fallback (GF-2)
	if litDef, constName, varOK := goTemporalVarTrace(sel.expr.Node, dc.tempName, src); varOK {
		dc.tempVarTrace = true
		applyGoTemporalNameTrace(&dc, litDef, constName)
	}
	return dc
}

// applyGoTemporalNameTrace applies Temporal name trace results
func applyGoTemporalNameTrace(dc *goDeferredCall, litDef, constName string) {
	if litDef != "" {
		dc.tempName = litDef
	}
	if constName != "" {
		dc.tempDefaultConst = constName
	}
}

// enrichGoTemporalRegister Supplementary registration class Temporal call metadata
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

// enrichGoTemporalPluralRegister supplements the plural registration class Temporal call metadata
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

// enrichGoTemporalHandler supplements handler class Temporal calling metadata
func enrichGoTemporalHandler(dc goDeferredCall, sel goSelectorCallMatch, src []byte, kind string) goDeferredCall {
	if name := goTemporalHandlerName(sel.expr.Node, src); name != "" {
		dc.tempHandlerKind = kind
		dc.tempName = name
	}
	return dc
}

// enrichGoTemporalSignalQuery complements the signal/query class Temporal output metadata
func enrichGoTemporalSignalQuery(dc goDeferredCall, sel goSelectorCallMatch, src []byte, kind string, namePos int) goDeferredCall {
	if name := goTemporalNthStringLiteralArg(sel.expr.Node, namePos, src); name != "" {
		dc.tempOutKind = kind
		dc.tempName = name
	}
	return dc
}

// enrichGoTemporalStart enrich workflow start target name
func enrichGoTemporalStart(dc goDeferredCall, sel goSelectorCallMatch, src []byte, wfPos int) goDeferredCall {
	if name := goTemporalNthArgName(sel.expr.Node, wfPos, src); name != "" {
		dc.tempStartName = name
	}
	return dc
}

// appendGoSelectorFrameworkEvents appends frame and literal events on selector calls
func appendGoSelectorFrameworkEvents(sel goSelectorCallMatch, src []byte, imports map[string]string, state *goQueryState) {
	expr := sel.expr
	method := sel.method
	receiver := sel.receiver
	// SQL call detection
	if tables, cols, query, ok := detectGoSQLCall(expr.Node, method, src); ok {
		state.sqlEvents = append(state.sqlEvents, goSQLEvent{
			method: method, tables: tables, columns: cols,
			query: query, line: expr.StartLine + 1,
		})
	}
	// Configuration key detection
	if source, op, key, ok := detectGoConfigKey(expr.Node, receiver, method, src); ok {
		if goConfigSourceImported(source, imports) {
			state.configEvents = append(state.configEvents, goConfigEvent{
				source: source, op: op, method: method,
				key: key, line: expr.StartLine + 1,
			})
		}
	}
	// Observability event detection
	if name, ok := detectGoLogEvent(expr.Node, method, src); ok {
		state.observabilityEvents = append(state.observabilityEvents, goObservabilityEvent{
			method: method, name: name, line: expr.StartLine + 1,
		})
	}
	// Pub/Sub detection
	if ev, ok := detectGoPubsubCall(expr.Node, method, src); ok {
		state.pubsubEvents = append(state.pubsubEvents, ev)
	}
	// Function flag detection
	if provider, name, ok := detectGoFlagCheck(expr.Node, method, src); ok {
		state.flagEvents = append(state.flagEvents, goFlagEvent{
			provider: provider, method: method, name: name, line: expr.StartLine + 1,
		})
	}
	// Indicator string detection
	if name, ok := detectGoMetric(expr.Node, method, src); ok {
		state.stringEvents = append(state.stringEvents, goStringEvent{
			context: stringCtxMetric, method: method, value: name, line: expr.StartLine + 1,
		})
	}
	// Error message detection
	if msg, ok := detectGoErrorMessage(expr.Node, receiver, method, src); ok {
		state.stringEvents = append(state.stringEvents, goStringEvent{
			context: stringCtxErrorMsg, method: receiver + "." + method, value: msg, line: expr.StartLine + 1,
		})
	}
	// Route detection
	if route, ok := detectGoRoute(expr.Node, method, src); ok {
		state.stringEvents = append(state.stringEvents, goStringEvent{
			context: stringCtxRoute, method: method, value: route, line: expr.StartLine + 1,
		})
	}
	// Framework route detection requires import and receiver evidence.
	if path, httpMethod, framework, ok := detectGoFrameworkRoute(expr.Node, receiver, method, src, imports); ok {
		handlers, middlewares := goRouteParticipants(expr.Node, src, framework)
		state.ginEvents = append(state.ginEvents, goGinEvent{
			method: httpMethod, path: path, line: expr.StartLine + 1, framework: framework, router: receiver,
			handlers: handlers, middlewares: middlewares,
		})
	}
	// WebSocket detection
	if path, ok := detectGoWebSocket(expr.Node, receiver, method, src); ok {
		state.wsEvents = append(state.wsEvents, goGinEvent{
			method: method, path: path, line: expr.StartLine + 1,
		})
	}
}
