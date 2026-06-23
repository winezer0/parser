package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

const (
	goStateKey      = "goState"
	goTenvKey       = "goTenv"
	goParamsKey     = "goParamsByFunc"
	goParamNamesKey = "goParamNamesByFunc"
	goImportsKey    = "goImports"
	goRecvNameKey   = "goRecvNameByID"
	goRecvTypeKey   = "goRecvTypeByID"
)

// GoHandler 实现 NodeHandler + DataflowProcessor + ClosureProcessor + CallProcessor
// + SQLProcessor + ConfigProcessor + ObservabilityProcessor + PubSubProcessor
// + FlagProcessor + RouteProcessor + WebSocketProcessor + FrameworkProcessor
// 封装 Go 语言的完整节点/边提取流水线
type GoHandler struct {
	qAll           *prequery.PreparedQuery
	envHelperExtra map[string]bool
}

// NewGoHandler 创建新的 Go 处理器
func NewGoHandler() *GoHandler {
	return &GoHandler{
		qAll: prequery.MustPreparedQuery(qGoAll, golang.GetLanguage()),
	}
}

// Init 实现 pipeline.Initializable 接口，通过统一配置入口接收初始化参数
// 支持的配置键：
//   - "env_helpers": []string — 环境变量助手函数名白名单
func (h *GoHandler) Init(config map[string]any) {
	if config == nil {
		return
	}
	if names, ok := config["env_helpers"].([]string); ok {
		if len(names) == 0 {
			h.envHelperExtra = nil
			return
		}
		m := make(map[string]bool, len(names))
		for _, n := range names {
			if n = strings.TrimSpace(n); n != "" {
				m[strings.ToLower(n)] = true
			}
		}
		h.envHelperExtra = m
	}
}

func (h *GoHandler) Language() string { return basetypes.LanguageGo }

// Extensions 返回支持的文件扩展名（实现 NodeHandler 接口）
func (h *GoHandler) Extensions() []string { return []string{".go"} }

// Grammar 返回 tree-sitter 语法对象（实现 NodeHandler 接口）
func (h *GoHandler) Grammar() *tsitter.Language { return golang.GetLanguage() }

// ExtractNodes 提取 Go 文件的节点（函数/方法/类型/变量/常量等）
// 实现 NodeHandler 接口，Pipeline 已准备好 AST + Emitter + Ctx
func (h *GoHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	imports := make(map[string]string)
	wfAlias := goWorkflowReceiverAlias(root, src)
	tenv := make(typeEnv)
	paramsByFunc := map[string]typeEnv{}
	paramNamesByFunc := map[string]map[string]bool{}
	seenTypeName := map[string]bool{}

	state := &goQueryState{grpcStubVars: make(map[string]string)}
	h.walkGoQuery(h.qAll, root, src, em, seenTypeName,
		paramsByFunc, paramNamesByFunc, imports, tenv, wfAlias, state)

	// 构建 recvNameByID：方法节点 ID -> 接收器变量名
	recvNameByID := map[string]string{}
	recvTypeByID := map[string]string{}
	for _, n := range em.Result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Meta != nil {
			if rn, _ := n.Meta[basetypes.MetaRecvName].(string); rn != "" {
				recvNameByID[string(n.ID)] = rn
			}
			if rt, _ := n.Meta[basetypes.MetaReceiver].(string); rt != "" {
				recvTypeByID[string(n.ID)] = rt
			}
		}
	}

	// 将后处理所需状态存入 ctx
	ctx.Set(goParamsKey, paramsByFunc)
	ctx.Set(goParamNamesKey, paramNamesByFunc)
	ctx.Set(goImportsKey, imports)
	ctx.Set(goTenvKey, tenv)
	ctx.Set(goStateKey, state)
	ctx.Set(goRecvNameKey, recvNameByID)
	ctx.Set(goRecvTypeKey, recvTypeByID)
}

// ProcessDataflow 处理数据流后处理：类型引用、值引用、写入边、数据流分析等
// 实现 DataflowProcessor 接口
// ProcessDataflow P2 数据流处理：发射类型引用、值引用、写入边、数据流边及候选扫描
// 实现 DataflowProcessor 接口
func (h *GoHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	tenv := ctx.Get(goTenvKey).(typeEnv)
	paramsByFunc := ctx.Get(goParamsKey).(map[string]typeEnv)
	paramNamesByFunc := ctx.Get(goParamNamesKey).(map[string]map[string]bool)
	imports := ctx.Get(goImportsKey).(map[string]string)

	funcRanges := langutils2.BuildFuncRanges(em.Result)

	emitGoInstantiates(state.instantiates, funcRanges, em.FilePath, em.Result)
	emitGoTypeRefs(state.typeRefs, funcRanges, em.FilePath, em.Result)
	emitGoValueSels(state.valueSels, funcRanges, tenv, paramsByFunc, em.FilePath, em.Result)
	emitGoValueIdents(state.valueIdents, funcRanges, em.FilePath, em.Result)
	emitGoWrites(state.writes, funcRanges, tenv, paramsByFunc, em.FilePath, em.Result)

	// 数据流分析
	emitGoFuncDataflows(em.Result, root, src, paramNamesByFunc, imports, em)

	// 字符串观察检测
	emitGoStringEvents(state.stringEvents,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
	// 函数值引用候选扫描
	langutils2.CaptureFnValueCandidates(em.Result, root, em.FilePath, src)
	// 值引用候选扫描
	langutils2.CaptureValueRefCandidates(em.Result, root, em.FilePath, src)
}

// emitGoInstantiates 发射类型实例化边
func emitGoInstantiates(instantiates []goDeferredTypeRef, funcRanges []langutils2.FuncRange, filePath string, result *basetypes.ExtractionResult) {
	for _, r := range instantiates {
		callerID := langutils2.FindEnclosingFunc(funcRanges, r.line)
		if callerID == "" {
			callerID = filePath
		}
		emitInstantiatesEdge(callerID, r.typeName, r.pkg, filePath, r.line, result)
	}
}

// emitGoTypeRefs 发射类型引用边
func emitGoTypeRefs(typeRefs []goDeferredTypeRef, funcRanges []langutils2.FuncRange, filePath string, result *basetypes.ExtractionResult) {
	for _, r := range typeRefs {
		callerID := langutils2.FindEnclosingFunc(funcRanges, r.line)
		if callerID == "" {
			callerID = filePath
		}
		emitTypeRefEdge(callerID, r.typeName, r.pkg, filePath, r.line, r.kind, result)
	}
}

// emitGoValueSels 发射值选择器引用边
func emitGoValueSels(valueSels []goDeferredValueSel, funcRanges []langutils2.FuncRange, tenv typeEnv, paramsByFunc map[string]typeEnv, filePath string, result *basetypes.ExtractionResult) {
	for _, v := range valueSels {
		callerID := langutils2.FindEnclosingFunc(funcRanges, v.line)
		if callerID == "" {
			callerID = filePath
		}
		meta := map[string]any{}
		if recvType := resolveReceiverTypeWithParams(v.receiver, tenv, paramsByFunc, callerID); recvType != "" {
			meta[basetypes.MetaReceiverType] = recvType
		}
		emitValueRefEdge(callerID, v.field, filePath, v.line, v.kind, meta, tenv, result)
	}
}

// emitGoValueIdents 发射值标识符读取边
func emitGoValueIdents(valueIdents []goDeferredValueIdent, funcRanges []langutils2.FuncRange, filePath string, result *basetypes.ExtractionResult) {
	for _, v := range valueIdents {
		if isGoBuiltinOrKeyword(v.name) {
			continue
		}
		callerID := langutils2.FindEnclosingFunc(funcRanges, v.line)
		if callerID == "" {
			callerID = filePath
		}
		toNode := basetypes.MakeToNodeFUNC("", v.name, "")
		for _, n := range result.Nodes {
			if n.Kind == basetypes.KindFunction && n.Name == v.name && n.FilePath == filePath {
				toNode = basetypes.ToNode{ID: basetypes.NodeString(string(n.ID)), IsResolved: true}
				break
			}
		}
		edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeReads, filePath, v.line)
		result.Edges = append(result.Edges, edge)
	}
}

// emitGoWrites 发射字段写入边
func emitGoWrites(writes []goDeferredValueSel, funcRanges []langutils2.FuncRange, tenv typeEnv, paramsByFunc map[string]typeEnv, filePath string, result *basetypes.ExtractionResult) {
	for _, w := range writes {
		callerID := langutils2.FindEnclosingFunc(funcRanges, w.line)
		if callerID == "" {
			callerID = filePath
		}
		meta := map[string]any{}
		if recvType := resolveReceiverTypeWithParams(w.receiver, tenv, paramsByFunc, callerID); recvType != "" {
			meta[basetypes.MetaReceiverType] = recvType
		}
		toNode := basetypes.ToNode{
			Name:       w.field,
			NodeKind:   basetypes.KindField,
			PrefixType: basetypes.PrefixTypeLocal,
		}
		edge := basetypes.MakeEdgeWithMeta(basetypes.NodeString(callerID), toNode, w.kind, filePath, w.line, meta)
		result.Edges = append(result.Edges, edge)
	}
}

// emitGoFuncDataflows 遍历函数/方法体执行数据流分析
func emitGoFuncDataflows(result *basetypes.ExtractionResult, root *tsitter.Node, src []byte, paramNamesByFunc map[string]map[string]bool, imports map[string]string, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	topLevelFuncs := make(map[string]struct{})
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.FilePath == filePath {
			topLevelFuncs[n.Name] = struct{}{}
		}
	}
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != filePath {
			continue
		}
		body := goFuncBodyForNode(n, root, src)
		if body == nil {
			continue
		}
		paramsByName := make(map[string]string)
		if paramNames, ok := paramNamesByFunc[string(n.ID)]; ok {
			for name := range paramNames {
				paramsByName[name] = ""
			}
		}
		emitGoDataflow(string(n.ID), n.StartLine, body, paramsByName, imports, topLevelFuncs, src, em)
	}
}

// ProcessClosures 闭包捕获后处理：发射闭包节点、spawns 边、captures 边，并重写 ORM 表名覆盖
// 实现 ClosureProcessor 接口
func (h *GoHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	imports := ctx.Get(goImportsKey).(map[string]string)
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := goFuncBodyForNode(n, root, src)
		if body == nil {
			continue
		}
		emitGoClosureNodes(string(n.ID), n.StartLine, body, src, em, imports)
	}

	rewireORMTableNameOverrides(root, src, em.Result)
}

// ProcessFramework 框架语义检测：Gin 中间件链
// 实现 FrameworkProcessor 接口
func (h *GoHandler) ProcessFramework(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	mineGinMiddleware(src, em)
}

// ProcessCalls 调用边发射：函数调用边、gRPC stubs
// 实现 CallProcessor 接口
func (h *GoHandler) ProcessCalls(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	tenv := ctx.Get(goTenvKey).(typeEnv)
	paramsByFunc := ctx.Get(goParamsKey).(map[string]typeEnv)
	paramNamesByFunc := ctx.Get(goParamNamesKey).(map[string]map[string]bool)
	imports := ctx.Get(goImportsKey).(map[string]string)
	recvNameByID := ctx.Get(goRecvNameKey).(map[string]string)

	funcRanges := langutils2.BuildFuncRanges(em.Result)
	lookupRecvType := func(callerID, name string) (string, bool) {
		if callerID != "" {
			if scope, ok := paramsByFunc[callerID]; ok {
				if t, ok := scope[name]; ok {
					return t, true
				}
			}
		}
		t, ok := tenv[name]
		return t, ok
	}
	for _, c := range state.calls {
		callerID := langutils2.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if svc, ok := goGRPCStubService(c, state.grpcStubVars); ok {
			toNode := basetypes.ToNode{
				Name: c.method, Package: svc,
				NodeKind: basetypes.KindMethod, PrefixType: basetypes.PrefixTypeExt,
				ArgCount: langutils2.CountFieldNamedChildren(c.callNode, "arguments"),
			}
			edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{"via": "grpc.stub", basetypes.MetaGRPCService: svc, basetypes.MetaGRPCMethod: c.method}
			stampGoReturnUsage(edge, c, callerID, src, paramNamesByFunc)
			em.Result.Edges = append(em.Result.Edges, edge)
			continue
		}
		emitGoCallEdgeWithTempAdvanced(c, callerID, imports, tenv, paramsByFunc, src, paramNamesByFunc, recvNameByID, lookupRecvType, em)
	}
}

// ProcessSQL SQL 查询检测 + SQL 调用站点
// 实现 SQLProcessor 接口
func (h *GoHandler) ProcessSQL(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	imports := ctx.Get(goImportsKey).(map[string]string)
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	dialect := inferGoSQLDialect(imports)
	emitGoSQLEvents(state.sqlEvents, dialect,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
	emitGoSQLCallsiteEdges(src,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
}

// ProcessConfigKeys 配置键引用检测
// 实现 ConfigProcessor 接口
func (h *GoHandler) ProcessConfigKeys(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	emitGoConfigKeys(state.configEvents,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
}

// ProcessObservability 可观测性事件检测
// 实现 ObservabilityProcessor 接口
func (h *GoHandler) ProcessObservability(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	emitGoObservabilityEvents(state.observabilityEvents,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
}

// ProcessPubSub 消息队列事件检测
// 实现 PubSubProcessor 接口
func (h *GoHandler) ProcessPubSub(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	emitGoPubsubEvents(state.pubsubEvents,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
}

// ProcessFlags 功能标志检测
// 实现 FlagProcessor 接口
func (h *GoHandler) ProcessFlags(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	emitGoFlagChecks(state.flagEvents,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
}

// ProcessRoutes Gin 路由注册检测
// 实现 RouteProcessor 接口
func (h *GoHandler) ProcessRoutes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	emitGoGinRoutes(state.ginEvents,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
}

// ProcessWebSocket WebSocket 事件检测 + 升级边扫描
// 实现 WebSocketProcessor 接口
func (h *GoHandler) ProcessWebSocket(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	emitGoWebSocketEvents(state.wsEvents,
		func(line int) string { return langutils2.FindEnclosingFunc(funcRanges, line) }, em)
	emitGoWebSocketEdges(src, em)
}
