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
	expr := m.Captures["callm.expr"]
	method := m.Captures["callm.method"].Text
	receiver := m.Captures["callm.receiver"].Text
	dc := goDeferredCall{
		method:     method,
		receiver:   receiver,
		line:       expr.StartLine + 1,
		isSelector: true,
		spawn:      isGoroutineSpawn(expr.Node),
		callNode:   expr.Node,
	}
	if svc, argNode, ok := grpcRegisterArgNode(expr.Node, method); ok {
		dc.grpcRegService = svc
		dc.grpcRegArgNode = argNode
	}
	canonRecv := goCanonicalWorkflowReceiver(receiver, wfAlias)
	if kind, _, ok := goTemporalDispatchKind(canonRecv, method); ok {
		if nameArg := goTemporalDispatchArg(expr.Node); nameArg != nil {
			dc.tempKind = kind
			dc.tempName = goTemporalNameFromExpr(nameArg, src)
			// 当分发名称为标识符（变量）时，尝试 env-default 和 var-trace 追踪
			if dc.tempName != "" && nameArg.Type() == "identifier" {
				// 环境变量默认值追踪 (GF-1)
				if litDef, constName, source, envOK := goTemporalEnvDefaultName(expr.Node, dc.tempName, src, h.envHelperExtra); envOK {
					dc.tempEnvDefault = true
					dc.tempEnvSource = source
					if litDef != "" {
						dc.tempName = litDef
					}
					if constName != "" {
						dc.tempDefaultConst = constName
					}
				} else {
					// 变量追踪回退 (GF-2)
					if litDef, constName, varOK := goTemporalVarTrace(expr.Node, dc.tempName, src); varOK {
						dc.tempVarTrace = true
						if litDef != "" {
							dc.tempName = litDef
						}
						if constName != "" {
							dc.tempDefaultConst = constName
						}
					}
				}
			}
		}
	} else if kind, plural, ok := goTemporalRegisterKind(method); ok {
		if plural {
			if st := goTemporalRegisterStructType(expr.Node, src); st != "" {
				dc.tempKind = "register_" + kind
				dc.tempName = st
				dc.tempRegisterPlural = true
			} else if name := goTemporalRegisterName(expr.Node, src); name != "" {
				dc.tempKind = "register_" + kind
				dc.tempName = name
			}
		} else if name := goTemporalRegisterName(expr.Node, src); name != "" {
			dc.tempKind = "register_" + kind
			dc.tempName = name
			if override := goTemporalRegisterNameOverride(expr.Node, src); override != "" {
				dc.tempRegisteredName = override
			}
		}
	} else if hkind, ok := goTemporalHandlerKind(canonRecv, method); ok {
		if name := goTemporalHandlerName(expr.Node, src); name != "" {
			dc.tempHandlerKind = hkind
			dc.tempName = name
		}
	} else if okind, namePos, ok := goTemporalSignalQueryOutKind(canonRecv, method); ok {
		if name := goTemporalNthStringLiteralArg(expr.Node, namePos, src); name != "" {
			dc.tempOutKind = okind
			dc.tempName = name
		}
	} else if wfPos, ok := goTemporalStartKind(method); ok {
		if name := goTemporalNthArgName(expr.Node, wfPos, src); name != "" {
			dc.tempStartName = name
		}
	}
	state.calls = append(state.calls, dc)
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
