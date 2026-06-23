package golang

import (
	"github.com/winezer0/parser/basetypes"
	prequery2 "github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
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
func (h *GoHandler) walkGoQuery(
	q *prequery2.PreparedQuery, root *sitter.Node, src []byte,
	em *basetypes.NodeEmitter,
	seenTypeName map[string]bool,
	paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool,
	imports map[string]string,
	tenv typeEnv, wfAlias string,
	state *goQueryState,
) {
	prequery2.EachMatch(q, root, src, func(m prequery2.QueryResult) {
		switch {
		case m.Captures["pkg.name"] != nil:
			// 包名不作为图节点

		case m.Captures["func.def"] != nil:
			h.emitFunction(m, em, src, paramsByFunc, paramNamesByFunc, imports)

		case m.Captures["method.def"] != nil:
			h.emitMethod(m, em, src, paramsByFunc, paramNamesByFunc, imports)

		case m.Captures["typedef.def"] != nil:
			h.emitTypeDecl(m, em, src, seenTypeName)

		case m.Captures["alias.def"] != nil:
			h.emitTypeAlias(m, em, src, seenTypeName)

		case m.Captures["import.spec"] != nil:
			h.emitImport(m, em, imports)

		case m.Captures["call.expr"] != nil:
			h.emitGoPlainCall(m, em.FilePath, src, state)

		case m.Captures["callm.expr"] != nil:
			h.emitGoSelectorCall(m, em.FilePath, src, imports, wfAlias, tenv, state)

		case m.Captures["var.def"] != nil:
			h.emitVar(m, em, tenv)

		case m.Captures["const.def"] != nil:
			h.emitConst(m, em, src)

		case m.Captures["svar.def"] != nil:
			h.recordShortVarType(m, src, tenv)
			recordGoGRPCStubVar(m, src, state.grpcStubVars)

		case m.Captures["comp.expr"] != nil:
			expr := m.Captures["comp.expr"]
			state.instantiates = append(state.instantiates, goDeferredTypeRef{
				typeName: m.Captures["comp.type"].Text,
				line:     expr.StartLine + 1,
				kind:     basetypes.EdgeInstantiates,
			})

		case m.Captures["compq.expr"] != nil:
			expr := m.Captures["compq.expr"]
			state.instantiates = append(state.instantiates, goDeferredTypeRef{
				typeName: m.Captures["compq.type"].Text,
				pkg:      m.Captures["compq.pkg"].Text,
				line:     expr.StartLine + 1,
				kind:     basetypes.EdgeInstantiates,
			})

		case m.Captures["ftype.decl"] != nil:
			decl := m.Captures["ftype.decl"]
			state.typeRefs = append(state.typeRefs, goDeferredTypeRef{
				typeName: m.Captures["ftype.name"].Text,
				line:     decl.StartLine + 1,
				kind:     basetypes.EdgeReferences,
			})

		case m.Captures["ctype.decl"] != nil:
			decl := m.Captures["ctype.decl"]
			state.typeRefs = append(state.typeRefs, goDeferredTypeRef{
				typeName: m.Captures["ctype.name"].Text,
				line:     decl.StartLine + 1,
				kind:     basetypes.EdgeReferences,
			})

		case m.Captures["vtype.decl"] != nil:
			decl := m.Captures["vtype.decl"]
			state.typeRefs = append(state.typeRefs, goDeferredTypeRef{
				typeName: m.Captures["vtype.name"].Text,
				line:     decl.StartLine + 1,
				kind:     basetypes.EdgeReferences,
			})

		case m.Captures["ptype.decl"] != nil:
			decl := m.Captures["ptype.decl"]
			state.typeRefs = append(state.typeRefs, goDeferredTypeRef{
				typeName: m.Captures["ptype.name"].Text,
				line:     decl.StartLine + 1,
				kind:     basetypes.EdgeReferences,
			})

		case m.Captures["assert.decl"] != nil:
			decl := m.Captures["assert.decl"]
			state.typeRefs = append(state.typeRefs, goDeferredTypeRef{
				typeName: m.Captures["assert.name"].Text,
				line:     decl.StartLine + 1,
				kind:     basetypes.EdgeReferences,
			})

		case m.Captures["assertq.decl"] != nil:
			decl := m.Captures["assertq.decl"]
			state.typeRefs = append(state.typeRefs, goDeferredTypeRef{
				typeName: m.Captures["assertq.name"].Text,
				pkg:      m.Captures["assertq.pkg"].Text,
				line:     decl.StartLine + 1,
				kind:     basetypes.EdgeReferences,
			})

		case m.Captures["selarg.list"] != nil:
			list := m.Captures["selarg.list"]
			state.valueSels = append(state.valueSels, goDeferredValueSel{
				field:    m.Captures["selarg.field"].Text,
				receiver: m.Captures["selarg.receiver"].Text,
				line:     list.StartLine + 1,
				kind:     basetypes.EdgeReads,
			})

		case m.Captures["identarg.list"] != nil:
			list := m.Captures["identarg.list"]
			state.valueIdents = append(state.valueIdents, goDeferredValueIdent{
				name: m.Captures["identarg.name"].Text,
				line: list.StartLine + 1,
			})

		case m.Captures["retsel.list"] != nil:
			list := m.Captures["retsel.list"]
			state.valueSels = append(state.valueSels, goDeferredValueSel{
				field:    m.Captures["retsel.field"].Text,
				receiver: m.Captures["retsel.receiver"].Text,
				line:     list.StartLine + 1,
				kind:     basetypes.EdgeReads,
			})

		case m.Captures["retident.list"] != nil:
			list := m.Captures["retident.list"]
			state.valueIdents = append(state.valueIdents, goDeferredValueIdent{
				name: m.Captures["retident.name"].Text,
				line: list.StartLine + 1,
			})

		case m.Captures["assign.def"] != nil:
			def := m.Captures["assign.def"]
			state.writes = append(state.writes, goDeferredValueSel{
				field:    m.Captures["assign.field"].Text,
				receiver: m.Captures["assign.receiver"].Text,
				line:     def.StartLine + 1,
				kind:     basetypes.EdgeWrites,
			})

		case m.Captures["incsel.def"] != nil:
			def := m.Captures["incsel.def"]
			state.writes = append(state.writes, goDeferredValueSel{
				field:    m.Captures["incsel.field"].Text,
				receiver: m.Captures["incsel.receiver"].Text,
				line:     def.StartLine + 1,
				kind:     basetypes.EdgeWrites,
			})

		case m.Captures["decsel.def"] != nil:
			def := m.Captures["decsel.def"]
			state.writes = append(state.writes, goDeferredValueSel{
				field:    m.Captures["decsel.field"].Text,
				receiver: m.Captures["decsel.receiver"].Text,
				line:     def.StartLine + 1,
				kind:     basetypes.EdgeWrites,
			})

		case m.Captures["fieldval.elem"] != nil:
			elem := m.Captures["fieldval.elem"]
			state.valueIdents = append(state.valueIdents, goDeferredValueIdent{
				name: m.Captures["fieldval.value"].Text,
				line: elem.StartLine + 1,
			})

		case m.Captures["fieldsel.elem"] != nil:
			elem := m.Captures["fieldsel.elem"]
			state.valueSels = append(state.valueSels, goDeferredValueSel{
				field:    m.Captures["fieldsel.method"].Text,
				receiver: m.Captures["fieldsel.receiver"].Text,
				line:     elem.StartLine + 1,
				kind:     basetypes.EdgeReads,
			})

		case m.Captures["fieldstr.elem"] != nil:
			// 字符串字面量字段值不生成边
		}
	})
}

// emitGoPlainCall 处理普通函数调用查询结果
func (h *GoHandler) emitGoPlainCall(
	m prequery2.QueryResult, filePath string, src []byte, state *goQueryState,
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
	m prequery2.QueryResult, filePath string, src []byte,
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
