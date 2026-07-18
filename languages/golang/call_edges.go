package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// emitGoCallEdge 发射函数调用边（使用 ToNode）
// tenv 用于查找接收器类型，设置 receiver_type 元数据
func (h *GoHandler) emitGoCallEdge(c goDeferredCall, callerID string, imports map[string]string, tenv typeEnv, em *basetypes.NodeEmitter) {
	toNode := buildCallTarget(c, imports)
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
	edge.Source = goCallTargetSource(c, imports)

	// 设置 receiver_type 元数据（类型环境推断）
	if c.isSelector && tenv != nil {
		if recvType, ok := tenv[c.receiver]; ok {
			if edge.Meta == nil {
				edge.Meta = map[string]any{}
			}
			edge.Meta[basetypes.MetaReceiverType] = recvType
		}
	}

	em.AddEdgeObj(edge)

	if c.spawn {
		spawnToNode := h.resolveSpawnTarget(c, em.Result, tenv)
		spawnEdge := basetypes.MakeEdge(callerID, spawnToNode, basetypes.EdgeSpawns, em.FilePath, c.line)
		if !spawnToNode.IsResolved {
			spawnEdge.Source = basetypes.SourceUnknown
		}
		spawnEdge.Meta = map[string]any{basetypes.MetaMode: "goroutine"}
		em.AddEdgeObj(spawnEdge)
	}
}

// resolveSpawnTarget 查找 goroutine 启动目标函数在图中已注册的真实节点 ID
// 优先使用已解析的函数/方法节点 ID（统一格式），避免使用调用边风格的 ToNode 编码
// tenv 用于解析 receiver 变量名到类型名
func (h *GoHandler) resolveSpawnTarget(c goDeferredCall, result *basetypes.ExtractionResult, tenv typeEnv) basetypes.ToNode {
	if !c.isSelector {
		// 普通调用：go SimpleFunction()
		for _, n := range result.Nodes {
			if n.Kind == basetypes.KindFunction && n.Name == c.callName {
				return basetypes.ToNode{ID: n.ID, IsResolved: true}
			}
		}
		// 未找到时回退无 ArgCount 的简单 ToNode
		return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.callName, Language: basetypes.LanguageGo, IsResolved: false}
	}
	// 解析 receiver 类型（如果 type environment 可用）
	receiverType := c.receiver
	if tenv != nil && c.receiver != "" {
		if t, ok := tenv[c.receiver]; ok {
			receiverType = t
		}
	}
	// 选择器调用：go obj.Method()
	// BUG-004 修复：按 receiver type + method name 匹配，避免同名方法错误绑定
	var candidates []*basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindMethod {
			continue
		}
		if n.Name != c.method {
			continue
		}
		// 如果 receiver 类型信息可用，要求 TypeName 匹配
		if receiverType != "" && n.TypeName != "" {
			// 检查 receiver 类型是否匹配（支持指针和非指针类型）
			if n.TypeName == receiverType || n.TypeName == "*"+receiverType ||
				strings.TrimPrefix(n.TypeName, "*") == strings.TrimPrefix(receiverType, "*") {
				candidates = append(candidates, n)
			}
		} else {
			// receiver 信息不可用时，按名称匹配
			candidates = append(candidates, n)
		}
	}
	// 如果找到唯一匹配，返回已解析节点
	if len(candidates) == 1 {
		return basetypes.ToNode{ID: candidates[0].ID, IsResolved: true}
	}
	// 多个匹配或无匹配时，返回 unresolved
	return basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.method, Language: basetypes.LanguageGo, IsResolved: false}
}

// buildCallTarget 根据调用类型构建目标 ToNode
func buildCallTarget(c goDeferredCall, imports map[string]string) basetypes.ToNode {
	if !c.isSelector {
		toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.callName, Language: basetypes.LanguageGo, IsResolved: false}
		toNode.ArgCount = langutils.CountFieldNamedChildren(c.callNode, "arguments")
		return toNode
	}
	if importPath, ok := imports[c.receiver]; ok {
		toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.method, PkgName: importPath, Language: basetypes.LanguageGo, IsResolved: true}
		toNode.Name = c.method
		toNode.ArgCount = langutils.CountFieldNamedChildren(c.callNode, "arguments")
		return toNode
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.method, Language: basetypes.LanguageGo, IsResolved: false}
	toNode.Name = c.method
	toNode.ArgCount = langutils.CountFieldNamedChildren(c.callNode, "arguments")
	return toNode
}

// emitGoCallEdgeWithTempAdvanced 发射调用边，应用 recv_self/recv_field、chain-type、return_usage 和 Temporal 元数据
func (h *GoHandler) emitGoCallEdgeWithTempAdvanced(
	c goDeferredCall, callerID string,
	imports map[string]string, tenv typeEnv,
	paramsByFunc map[string]typeEnv, src []byte,
	paramNamesByFunc map[string]map[string]bool,
	recvNameByID map[string]string,
	lookupRecvType func(callerID, name string) (string, bool),
	em *basetypes.NodeEmitter,
) {
	toNode := buildCallTarget(c, imports)
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
	edge.Source = goCallTargetSource(c, imports)

	// recv_self/recv_field 归因：判断调用是否作用于当前方法的接收器
	if recvName := recvNameByID[callerID]; recvName != "" && c.isSelector {
		if c.receiver == recvName {
			edge.Meta = map[string]any{basetypes.MetaRecvSelf: true}
		} else if f, ok := ownReceiverField(c.receiver, recvName); ok {
			edge.Meta = map[string]any{basetypes.MetaRecvField: f}
		}
	}

	// receiver_type 解析：先查函数参数作用域，再查文件级 tenv
	if c.isSelector {
		if recvType, ok := lookupRecvType(callerID, c.receiver); ok {
			if edge.Meta == nil {
				edge.Meta = map[string]any{}
			}
			edge.Meta[basetypes.MetaReceiverType] = recvType
		} else if strings.Contains(c.receiver, ".") || strings.Contains(c.receiver, "(") {
			// 链式类型解析回退
			composed := tenv
			if scope, ok := paramsByFunc[callerID]; ok && len(scope) > 0 {
				composed = make(typeEnv, len(tenv)+len(scope))
				for k, v := range tenv {
					composed[k] = v
				}
				for k, v := range scope {
					composed[k] = v
				}
			}
			if chainType := langutils.ResolveChainType(c.receiver, composed, em.Result); chainType != "" {
				if edge.Meta == nil {
					edge.Meta = map[string]any{}
				}
				edge.Meta[basetypes.MetaReceiverType] = chainType
			}
		}
	}

	// 返回值使用分类
	h.stampGoReturnUsage(edge, c, callerID, src, paramNamesByFunc)

	// 调用参数名元数据（用于包装器追踪）
	callerParams := paramNamesByFunc[callerID]
	if len(callerParams) > 0 {
		h.attachGoTemporalCallArgNames(edge, c, c.callNode, src, callerParams)
	}

	// Temporal wrapper 检测：如果 dispatch name 是当前函数的参数，标记为包装器
	if (c.tempKind == "activity" || c.tempKind == "workflow") && !c.tempEnvDefault {
		if names, ok := paramNamesByFunc[callerID]; ok && names[c.tempName] {
			h.markGoTemporalWrapper(em, callerID, c.tempKind, c.tempName)
			// 包装器边：使用参数名作为 temporal_name_param
			wrapperTarget := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.tempName, QualName: "temporal::" + c.tempKind, IsResolved: false}.ToNodeID()
			wrapperMeta := map[string]any{
				basetypes.MetaVia:          basetypes.ViaTemporalStub,
				basetypes.MetaTemporalKind: c.tempKind,
				basetypes.MetaTemporalName: c.tempName,
				"temporal_name_param":      c.tempName,
			}
			if c.tempLocal {
				wrapperMeta[basetypes.MetaTemporalLocal] = true
			}
			wrapperEdge := &basetypes.Edge{
				From: callerID, To: wrapperTarget,
				Kind: basetypes.EdgeCalls, SourceFile: em.FilePath, Line: c.line,
				Meta: wrapperMeta,
			}
			// 包装器边附加 arg_names 元数据
			if callerParams, ok := paramNamesByFunc[callerID]; ok && len(callerParams) > 0 {
				if names, ok := goTemporalCallArgNames(c.callNode, src, callerParams); ok {
					wrapperEdge.Meta["arg_names"] = names
					if c.isSelector {
						wrapperEdge.Meta[basetypes.MetaCallee] = c.method
					} else if c.callName != "" {
						wrapperEdge.Meta[basetypes.MetaCallee] = c.callName
					}
				}
			}
			em.AddEdgeObj(wrapperEdge)
			return
		}
	}

	// Temporal 元数据：仅应用匹配的分支
	if c.tempKind != "" && !strings.HasPrefix(c.tempKind, "register_") {
		h.applyGoTemporalDispatchMeta(edge, c)
	} else if c.tempRegisteredName != "" || strings.HasPrefix(c.tempKind, "register_") {
		h.applyGoTemporalRegisterMeta(edge, c)
	} else if c.tempHandlerKind != "" {
		h.applyGoTemporalHandlerMeta(edge, c)
	} else if c.tempOutKind != "" {
		h.applyGoTemporalSignalQueryMeta(edge, c)
	} else if c.tempStartName != "" {
		h.applyGoTemporalStartMeta(edge, c)
	}

	em.AddEdgeObj(edge)

	if c.spawn {
		spawnToNode := h.resolveSpawnTarget(c, em.Result, tenv)
		spawnEdge := basetypes.MakeEdge(callerID, spawnToNode, basetypes.EdgeSpawns, em.FilePath, c.line)
		if !spawnToNode.IsResolved {
			spawnEdge.Source = basetypes.SourceUnknown
		}
		spawnEdge.Meta = map[string]any{basetypes.MetaMode: "goroutine"}
		em.AddEdgeObj(spawnEdge)
	}
}

// stampGoReturnUsage 在调用边上标记返回值使用分类
func (h *GoHandler) stampGoReturnUsage(
	edge *basetypes.Edge, c goDeferredCall,
	callerID string, src []byte,
	paramNamesByFunc map[string]map[string]bool,
) {
	if edge == nil || c.callNode == nil {
		return
	}
	usage := langutils.ClassifyReturnUsage(c.callNode, src, langutils.GoReturnUsageSpec)
	langutils.StampReturnUsage(edge, usage)
	_ = callerID
	_ = paramNamesByFunc
}

// emitGoCallEdgeWithTemp 发射调用边并应用 Temporal 元数据（旧版兼容）
func (h *GoHandler) emitGoCallEdgeWithTemp(c goDeferredCall, callerID string, imports map[string]string, tenv typeEnv, em *basetypes.NodeEmitter) {
	h.emitGoCallEdge(c, callerID, imports, tenv, em)
	if c.tempKind != "" && len(em.Result.Edges) > 0 {
		edge := em.Result.Edges[len(em.Result.Edges)-1]
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerID {
			h.applyGoTemporalDispatchMeta(edge, c)
			h.applyGoTemporalRegisterMeta(edge, c)
			h.applyGoTemporalHandlerMeta(edge, c)
			h.applyGoTemporalSignalQueryMeta(edge, c)
			h.applyGoTemporalStartMeta(edge, c)
		}
	}
}

func goCallTargetSource(c goDeferredCall, imports map[string]string) string {
	if !c.isSelector {
		return basetypes.SourceUnknown
	}
	if _, ok := imports[c.receiver]; ok {
		return basetypes.SourceImport
	}
	return basetypes.SourceUnknown
}
