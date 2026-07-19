package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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

// SetEnvHelpers 设置环境变量助手函数名白名单。
// 替代原先通过 pipeline.Initializable.Init 延迟注入的方式，
// 直接在构造期完成配置，调用链路清晰。
func (h *GoHandler) SetEnvHelpers(names []string) {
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

func (h *GoHandler) Language() string { return basetypes.LanguageGo }

// Extensions 返回支持的文件扩展名（实现 NodeHandler 接口）
func (h *GoHandler) Extensions() []string { return []string{".go"} }

// Grammar 返回 tree-sitter 语法对象（实现 NodeHandler 接口）
func (h *GoHandler) Grammar() *tsitter.Language { return golang.GetLanguage() }

// ExtractNodes 提取 Go 文件的节点（函数/方法/类型/变量/常量等）
// 实现 NodeHandler 接口，Pipeline 已准备好 AST + Emitter + Ctx
func (h *GoHandler) ExtractNodes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	// 提取包名
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	imports := make(map[string]string)
	wfAlias := goWorkflowReceiverAlias(em.Root, src)
	tenv := make(typeEnv)
	paramsByFunc := map[string]typeEnv{}
	paramNamesByFunc := map[string]map[string]bool{}
	seenTypeName := map[string]bool{}

	state := &goQueryState{grpcStubVars: make(map[string]string)}
	h.walkGoQuery(h.qAll, src, em, seenTypeName, paramsByFunc, paramNamesByFunc, imports, tenv, wfAlias, state)

	// 构建 recvNameByID：方法节点 ID -> 接收器变量名
	recvNameByID := map[string]string{}
	recvTypeByID := map[string]string{}
	for _, n := range em.Result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Meta != nil {
			if rn, _ := n.Meta[basetypes.MetaRecvName].(string); rn != "" {
				recvNameByID[n.ID] = rn
			}
			if rt, _ := n.Meta[basetypes.MetaReceiver].(string); rt != "" {
				recvTypeByID[n.ID] = rt
			}
		}
	}

	// 将后处理所需状态存入 ctx（全部以指针形式存储，与 GetTyped 泛型接口兼容）
	ctx.Set(goParamsKey, &paramsByFunc)
	ctx.Set(goParamNamesKey, &paramNamesByFunc)
	ctx.Set(goImportsKey, &imports)
	ctx.Set(goTenvKey, &tenv)
	ctx.Set(goStateKey, state) // *goQueryState，已是指针
	ctx.Set(goRecvNameKey, &recvNameByID)
	ctx.Set(goRecvTypeKey, &recvTypeByID)

	// PkgName/QualName 后处理已统一由 ExtractPipeline.Run() 在 P2 之后执行
}

// ProcessDataflow 处理数据流后处理：类型引用、值引用、写入边、数据流分析等
// 实现 DataflowProcessor 接口
// ProcessDataflow P2 数据流处理：发射类型引用、值引用、写入边、数据流边及候选扫描
// 实现 DataflowProcessor 接口
func (h *GoHandler) ProcessDataflow(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	tenvPtr, _ := basetypes.GetTyped[typeEnv](ctx, goTenvKey)
	paramsByFuncPtr, _ := basetypes.GetTyped[map[string]typeEnv](ctx, goParamsKey)
	paramNamesByFuncPtr, _ := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	tenv, paramsByFunc, paramNamesByFunc, imports := *tenvPtr, *paramsByFuncPtr, *paramNamesByFuncPtr, *importsPtr

	funcRanges := langutils.BuildFuncRanges(em.Result)

	h.emitGoInstantiates(state.instantiates, funcRanges, em.FilePath, em)
	h.emitGoTypeRefs(state.typeRefs, funcRanges, em.FilePath, em)
	h.emitGoValueSels(state.valueSels, funcRanges, tenv, paramsByFunc, em.FilePath, em)
	h.emitGoValueIdents(state.valueIdents, funcRanges, em.FilePath, em)
	h.emitGoWrites(state.writes, funcRanges, tenv, paramsByFunc, em.FilePath, em)

	// 数据流分析
	h.emitGoFuncDataflows(em.Result, src, paramNamesByFunc, imports, em)

	// 字符串观察检测
	h.emitGoStringEvents(state.stringEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
	// 函数值引用候选扫描
	langutils.CaptureFnValueCandidates(em.Result, em.Root, em.FilePath, src, em.Context)
	// 值引用候选扫描
	langutils.CaptureValueRefCandidates(em.Result, em.Root, em.FilePath, src, em.Context)
}

// emitGoInstantiates 发射类型实例化边
func (h *GoHandler) emitGoInstantiates(instantiates []goDeferredTypeRef, funcRanges []langutils.FuncRange, filePath string, em *basetypes.NodeEmitter) {
	for _, r := range instantiates {
		callerID := langutils.FindEnclosingFunc(funcRanges, r.line)
		if callerID == "" {
			callerID = em.FileID
		}
		h.emitInstantiatesEdge(callerID, r.typeName, r.pkg, filePath, r.line, em)
	}
}

// emitGoTypeRefs 发射类型引用边
func (h *GoHandler) emitGoTypeRefs(typeRefs []goDeferredTypeRef, funcRanges []langutils.FuncRange, filePath string, em *basetypes.NodeEmitter) {
	for _, r := range typeRefs {
		callerID := langutils.FindEnclosingFunc(funcRanges, r.line)
		if callerID == "" {
			callerID = em.FileID
		}
		h.emitTypeRefEdge(callerID, r.typeName, r.pkg, filePath, r.line, r.kind, em)
	}
}

// emitGoValueSels 发射值选择器引用边
func (h *GoHandler) emitGoValueSels(valueSels []goDeferredValueSel, funcRanges []langutils.FuncRange, tenv typeEnv, paramsByFunc map[string]typeEnv, filePath string, em *basetypes.NodeEmitter) {
	for _, v := range valueSels {
		callerID := langutils.FindEnclosingFunc(funcRanges, v.line)
		if callerID == "" {
			callerID = em.FileID
		}
		meta := map[string]any{}
		if recvType := resolveReceiverTypeWithParams(v.receiver, tenv, paramsByFunc, callerID); recvType != "" {
			meta[basetypes.MetaReceiverType] = recvType
		}
		h.emitValueRefEdge(callerID, v.field, filePath, v.line, v.kind, meta, tenv, em)
	}
}

// emitGoValueIdents 发射值标识符读取边
func (h *GoHandler) emitGoValueIdents(valueIdents []goDeferredValueIdent, funcRanges []langutils.FuncRange, filePath string, em *basetypes.NodeEmitter) {
	for _, v := range valueIdents {
		if isGoBuiltinOrKeyword(v.name) {
			continue
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, v.line)
		if callerID == "" {
			callerID = em.FileID
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: v.name, Language: basetypes.LanguageGo, IsResolved: false}
		for _, n := range em.Result.Nodes {
			if n.Kind == basetypes.KindFunction && n.Name == v.name && n.FilePath == filePath {
				toNode = basetypes.ToNode{ID: n.ID, IsResolved: true}
				break
			}
		}
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeReads, filePath, v.line)
		edge.Source = basetypes.SourceUnknown
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitGoWrites 发射字段写入边
func (h *GoHandler) emitGoWrites(writes []goDeferredValueSel, funcRanges []langutils.FuncRange, tenv typeEnv, paramsByFunc map[string]typeEnv, filePath string, em *basetypes.NodeEmitter) {
	for _, w := range writes {
		callerID := langutils.FindEnclosingFunc(funcRanges, w.line)
		if callerID == "" {
			callerID = em.FileID
		}
		meta := map[string]any{}
		if recvType := resolveReceiverTypeWithParams(w.receiver, tenv, paramsByFunc, callerID); recvType != "" {
			meta[basetypes.MetaReceiverType] = recvType
		}
		toNode := basetypes.ToNode{Name: w.field, NodeKind: basetypes.KindField}
		edge := basetypes.MakeEdgeWithMeta(callerID, toNode, w.kind, filePath, w.line, meta)
		edge.Source = basetypes.SourceLocal
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitGoFuncDataflows 遍历函数/方法体执行数据流分析
func (h *GoHandler) emitGoFuncDataflows(result *basetypes.ExtractionResult, src []byte, paramNamesByFunc map[string]map[string]bool, imports map[string]string, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	root := em.Root
	topLevelFuncs := make(map[string]struct{})
	paramIDsByFunc := buildGoParamIDsByFunc(result, filePath)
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
		paramsByName := make(map[string][]string)
		if paramNames, ok := paramNamesByFunc[n.ID]; ok {
			for name := range paramNames {
				paramsByName[name] = paramIDsByFunc[n.ID][name]
			}
		}
		h.emitGoDataflow(n.ID, n.StartLine, body, paramsByName, imports, topLevelFuncs, src, em)
	}
}

// ProcessClosures 闭包捕获后处理：发射闭包节点、spawns 边、captures 边，并重写 ORM 表名覆盖
// 实现 ClosureProcessor 接口
func (h *GoHandler) ProcessClosures(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	imports := *importsPtr
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := goFuncBodyForNode(n, em.Root, src)
		if body == nil {
			continue
		}
		h.emitGoClosureNodes(n.ID, n.Name, n.StartLine, body, src, em, imports)
	}

	h.rewireORMTableNameOverrides(em.Root, src, em)
}

// ProcessFramework 框架语义检测（P2）：Gin 中间件链
// 实现 FrameworkProcessor 接口
func (h *GoHandler) ProcessFramework(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.mineGinMiddleware(src, em)
}

// ProcessCalls 调用边发射：函数调用边、gRPC stubs
// 实现 CallProcessor 接口
func (h *GoHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	tenvPtr, _ := basetypes.GetTyped[typeEnv](ctx, goTenvKey)
	paramsByFuncPtr, _ := basetypes.GetTyped[map[string]typeEnv](ctx, goParamsKey)
	paramNamesByFuncPtr, _ := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	recvNameByIDPtr, _ := basetypes.GetTyped[map[string]string](ctx, goRecvNameKey)
	tenv, paramsByFunc, paramNamesByFunc, imports, recvNameByID := *tenvPtr, *paramsByFuncPtr, *paramNamesByFuncPtr, *importsPtr, *recvNameByIDPtr

	funcRanges := langutils.BuildFuncRanges(em.Result)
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
		callerID := langutils.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if svc, ok := goGRPCStubService(c, state.grpcStubVars); ok {
			toNode := basetypes.ToNode{
				Name: c.method, PkgName: svc,
				NodeKind: basetypes.KindMethod,
				ArgCount: langutils.CountFieldNamedChildren(c.callNode, "arguments"),
			}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Source = basetypes.SourceImport
			edge.Via = basetypes.ViaGRPCStub
			edge.Meta = map[string]any{basetypes.MetaGRPCService: svc, basetypes.MetaGRPCMethod: c.method}
			h.stampGoReturnUsage(edge, c, callerID, src, paramNamesByFunc)
			em.Result.AddEdge(em.PrepareEdge(edge))
			continue
		}
		h.emitGoCallEdgeWithTempAdvanced(c, callerID, imports, tenv, paramsByFunc, src, paramNamesByFunc, recvNameByID, lookupRecvType, em)
	}
}

// ProcessSQL SQL 查询检测 + SQL 调用站点
// 实现 SQLProcessor 接口
func (h *GoHandler) ProcessSQL(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	imports := *importsPtr
	funcRanges := langutils.BuildFuncRanges(em.Result)
	dialect := inferGoSQLDialect(imports)
	h.emitGoSQLEvents(state.sqlEvents, dialect,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
	h.emitGoSQLCallsiteEdges(src,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}

// ProcessRoutes Gin 路由注册检测
// 实现 RouteProcessor 接口
func (h *GoHandler) ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoGinRoutes(state.ginEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}
