package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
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

	em.Result.AddEdge(em.PrepareEdge(edge))

	if c.spawn {
		spawnToNode := h.resolveSpawnTarget(c, em.Result, tenv)
		spawnEdge := basetypes.MakeEdge(callerID, spawnToNode, basetypes.EdgeSpawns, em.FilePath, c.line)
		if !spawnToNode.IsResolved {
			spawnEdge.Source = basetypes.SourceUnknown
		}
		spawnEdge.Meta = map[string]any{basetypes.MetaMode: "goroutine"}
		em.Result.AddEdge(em.PrepareEdge(spawnEdge))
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
	ctx := goAdvancedCallCtx{
		callerID:         callerID,
		imports:          imports,
		tenv:             tenv,
		paramsByFunc:     paramsByFunc,
		src:              src,
		paramNamesByFunc: paramNamesByFunc,
		recvNameByID:     recvNameByID,
		lookupRecvType:   lookupRecvType,
		em:               em,
	}
	edge := h.buildGoAdvancedCallEdge(c, ctx)
	if h.emitGoTemporalWrapperIfNeeded(c, ctx) {
		return
	}
	h.applyGoTemporalAdvancedMeta(edge, c)
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitGoSpawnEdgeIfNeeded(c, ctx)
}

// goAdvancedCallCtx 聚合高级 Go 调用边发射上下文
type goAdvancedCallCtx struct {
	callerID         string
	imports          map[string]string
	tenv             typeEnv
	paramsByFunc     map[string]typeEnv
	src              []byte
	paramNamesByFunc map[string]map[string]bool
	recvNameByID     map[string]string
	lookupRecvType   func(callerID, name string) (string, bool)
	em               *basetypes.NodeEmitter
}

// buildGoAdvancedCallEdge 构造高级调用边并补齐非 Temporal-wrapper 元数据
func (h *GoHandler) buildGoAdvancedCallEdge(c goDeferredCall, ctx goAdvancedCallCtx) *basetypes.Edge {
	toNode := buildCallTarget(c, ctx.imports)
	edge := basetypes.MakeEdge(ctx.callerID, toNode, basetypes.EdgeCalls, ctx.em.FilePath, c.line)
	edge.Source = goCallTargetSource(c, ctx.imports)
	applyGoReceiverOwnership(edge, c, ctx)
	applyGoReceiverType(edge, c, ctx)
	applyGoStdlibReceiverTarget(edge, c, ctx)
	// 返回值使用分类
	h.stampGoReturnUsage(edge, c, ctx.callerID, ctx.src, ctx.paramNamesByFunc)
	attachGoTemporalArgNamesForCaller(h, edge, c, ctx)
	return edge
}

// applyGoStdlibReceiverTarget 将标准库 receiver 方法调用升级为已解析目标。
func applyGoStdlibReceiverTarget(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	if edge == nil || !c.isSelector || c.method == "" {
		return
	}
	recvType, _ := ensureGoEdgeMeta(edge)[basetypes.MetaReceiverType].(string)
	toNode, ok := goStdlibReceiverMethodToNode(recvType, c, ctx.imports)
	if !ok {
		return
	}
	edge.To = basetypes.ToNodeIDWithContext(toNode, ctx.em.Context)
	edge.Source = basetypes.SourceStd
	edge.Origin = basetypes.OriginASTResolved
}

// goStdlibReceiverMethodToNode 构造标准库 receiver 方法目标节点。
func goStdlibReceiverMethodToNode(recvType string, c goDeferredCall, imports map[string]string) (basetypes.ToNode, bool) {
	alias, typeName := splitGoQualifiedType(recvType)
	if alias == "" || typeName == "" {
		return basetypes.ToNode{}, false
	}
	importPath := imports[alias]
	if !stdlib.IsStdLib(basetypes.LanguageGo, importPath) {
		return basetypes.ToNode{}, false
	}
	return basetypes.ToNode{
		NodeKind:   basetypes.KindMethod,
		Name:       c.method,
		Method:     c.method,
		PkgName:    importPath,
		TypeName:   typeName,
		Language:   basetypes.LanguageGo,
		ArgCount:   langutils.CountFieldNamedChildren(c.callNode, "arguments"),
		IsResolved: true,
	}, true
}

// applyGoReceiverOwnership 标记调用是否作用于当前方法接收器或其字段
func applyGoReceiverOwnership(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	// recv_self/recv_field 归因：判断调用是否作用于当前方法的接收器
	recvName := ctx.recvNameByID[ctx.callerID]
	if recvName == "" || !c.isSelector {
		return
	}
	if c.receiver == recvName {
		edge.Meta = map[string]any{basetypes.MetaRecvSelf: true}
		return
	}
	if f, ok := ownReceiverField(c.receiver, recvName); ok {
		edge.Meta = map[string]any{basetypes.MetaRecvField: f}
	}
}

// applyGoReceiverType 补充 selector 调用的 receiver_type 元数据
func applyGoReceiverType(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	if !c.isSelector {
		return
	}
	if recvType, ok := ctx.lookupRecvType(ctx.callerID, c.receiver); ok {
		ensureGoEdgeMeta(edge)[basetypes.MetaReceiverType] = recvType
		return
	}
	if !strings.Contains(c.receiver, ".") && !strings.Contains(c.receiver, "(") {
		return
	}
	// 链式类型解析回退
	composed := composeGoCallTypeEnv(ctx.tenv, ctx.paramsByFunc[ctx.callerID])
	if chainType := langutils.ResolveChainType(c.receiver, composed, ctx.em.Result); chainType != "" {
		ensureGoEdgeMeta(edge)[basetypes.MetaReceiverType] = chainType
	}
}

// composeGoCallTypeEnv 合并文件级与函数级类型环境
func composeGoCallTypeEnv(base, scope typeEnv) typeEnv {
	if len(scope) == 0 {
		return base
	}
	composed := make(typeEnv, len(base)+len(scope))
	for k, v := range base {
		composed[k] = v
	}
	for k, v := range scope {
		composed[k] = v
	}
	return composed
}

// attachGoTemporalArgNamesForCaller 补充用于 Temporal 包装器追踪的参数名元数据
func attachGoTemporalArgNamesForCaller(h *GoHandler, edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	// 调用参数名元数据（用于包装器追踪）
	callerParams := ctx.paramNamesByFunc[ctx.callerID]
	if len(callerParams) > 0 {
		h.attachGoTemporalCallArgNames(edge, c, c.callNode, ctx.src, callerParams)
	}
}

// emitGoTemporalWrapperIfNeeded 发射 Temporal wrapper 边；已发射时返回 true
func (h *GoHandler) emitGoTemporalWrapperIfNeeded(c goDeferredCall, ctx goAdvancedCallCtx) bool {
	// Temporal wrapper 检测：如果 dispatch name 是当前函数的参数，标记为包装器
	if (c.tempKind != "activity" && c.tempKind != "workflow") || c.tempEnvDefault {
		return false
	}
	names, ok := ctx.paramNamesByFunc[ctx.callerID]
	if !ok || !names[c.tempName] {
		return false
	}
	h.markGoTemporalWrapper(ctx.em, ctx.callerID, c.tempKind, c.tempName)
	ctx.em.Result.AddEdge(ctx.em.PrepareEdge(buildGoTemporalWrapperEdge(c, ctx)))
	return true
}

// buildGoTemporalWrapperEdge 构造 Temporal wrapper 调用边
func buildGoTemporalWrapperEdge(c goDeferredCall, ctx goAdvancedCallCtx) *basetypes.Edge {
	// 包装器边：使用参数名作为 temporal_name_param
	wrapperTarget := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.tempName, QualName: "temporal::" + c.tempKind, IsResolved: false}, ctx.em.Context)
	wrapperMeta := map[string]any{
		basetypes.MetaTemporalKind:      c.tempKind,
		basetypes.MetaTemporalName:      c.tempName,
		basetypes.MetaTemporalNameParam: c.tempName,
	}
	if c.tempLocal {
		wrapperMeta[basetypes.MetaTemporalLocal] = true
	}
	wrapperEdge := &basetypes.Edge{
		From: ctx.callerID, To: wrapperTarget,
		Kind: basetypes.EdgeCalls, SourceFile: ctx.em.FilePath, Line: c.line,
		Via:  basetypes.ViaTemporalStub,
		Meta: wrapperMeta,
	}
	attachGoTemporalWrapperArgNames(wrapperEdge, c, ctx)
	return wrapperEdge
}

// attachGoTemporalWrapperArgNames 补充 Temporal wrapper 边的调用参数名
func attachGoTemporalWrapperArgNames(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	// 包装器边附加 arg_names 元数据
	callerParams, ok := ctx.paramNamesByFunc[ctx.callerID]
	if !ok || len(callerParams) == 0 {
		return
	}
	if names, ok := goTemporalCallArgNames(c.callNode, ctx.src, callerParams); ok {
		edge.Meta[basetypes.MetaArgNames] = names
		if c.isSelector {
			edge.Meta[basetypes.MetaCallee] = c.method
		} else if c.callName != "" {
			edge.Meta[basetypes.MetaCallee] = c.callName
		}
	}
}

// applyGoTemporalAdvancedMeta 按匹配分支补充 Temporal 元数据
func (h *GoHandler) applyGoTemporalAdvancedMeta(edge *basetypes.Edge, c goDeferredCall) {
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
}

// emitGoSpawnEdgeIfNeeded 按需发射 goroutine spawn 边
func (h *GoHandler) emitGoSpawnEdgeIfNeeded(c goDeferredCall, ctx goAdvancedCallCtx) {
	if !c.spawn {
		return
	}
	spawnToNode := h.resolveSpawnTarget(c, ctx.em.Result, ctx.tenv)
	spawnEdge := basetypes.MakeEdge(ctx.callerID, spawnToNode, basetypes.EdgeSpawns, ctx.em.FilePath, c.line)
	if !spawnToNode.IsResolved {
		spawnEdge.Source = basetypes.SourceUnknown
	}
	spawnEdge.Meta = map[string]any{basetypes.MetaMode: "goroutine"}
	ctx.em.Result.AddEdge(ctx.em.PrepareEdge(spawnEdge))
}

// ensureGoEdgeMeta 返回可写的边元数据映射
func ensureGoEdgeMeta(edge *basetypes.Edge) map[string]any {
	if edge.Meta == nil {
		edge.Meta = map[string]any{}
	}
	return edge.Meta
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
