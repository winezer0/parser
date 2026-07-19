package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/java"
)

// javaHandlerContext 跨方法共享的提取状态，P0 阶段生成，P2 阶段消费
type javaHandlerContext struct {
	calls         []javaDeferredCall
	fieldAccesses []javaDeferredFieldAccess
	funcRanges    []funcRange
	tenv          typeEnv
	valueFields   map[string]string
}

const javaCtxKey = "javaHandlerContext"

type javaExtractState struct {
	annotationSeen map[string]bool
	ifaceMethods   map[string][]string
	importsByName  map[string]string
	rnModules      map[string]string
	calls          []javaDeferredCall
	varBuf         []javaDeferredVar
	fieldAccesses  []javaDeferredFieldAccess
}

// JavaHandler Java 语言 NodeHandler 实现
// 实现 NodeHandler + DataflowProcessor + FrameworkProcessor + ClosureProcessor + CallProcessor
type JavaHandler struct {
	qAll               *prequery.PreparedQuery
	javaInvokers       map[string]bool
	javaInvokerMethods map[string]bool
}

// NewJavaHandler 创建 Java 语言 handler，预编译 tree-sitter 查询
func NewJavaHandler() *JavaHandler {
	lang := java.GetLanguage()
	return &JavaHandler{qAll: prequery.MustPreparedQuery(qJavaAll, lang)}
}

// Language 返回语言名称
func (h *JavaHandler) Language() string { return basetypes.LanguageJava }

// Extensions 返回支持的文件扩展名
func (h *JavaHandler) Extensions() []string { return []string{".java"} }

// Grammar 返回 tree-sitter 语法对象
func (h *JavaHandler) Grammar() *tsitter.Language { return java.GetLanguage() }

// SetTemporalInvokers 设置 Temporal invoker 配置
func (h *JavaHandler) SetTemporalInvokers(invokers, methods []string) {
	h.javaInvokers = toLowerableSet(invokers, false)
	if len(methods) == 0 {
		h.javaInvokerMethods = nil
	} else {
		h.javaInvokerMethods = toLowerableSet(methods, false)
	}
}

// ExtractNodes 从 Java AST 中提取节点、调用边、字段读写和类型环境
func (h *JavaHandler) ExtractNodes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, em.Root, src)

	st := newJavaExtractState(em, src)
	h.collectJavaMatches(src, em, st)
	applyJavaInterfaceMethods(em, st.ifaceMethods)
	tenv := buildJavaTypeEnv(st.varBuf, src)
	funcRanges := buildFuncRanges(em.Result)
	h.emitJavaFabricManagers(em, src, st.rnModules)

	if em.PkgName != "" {
		stampScopePkg(em.Result, em.PkgName)
	}
	// 后处理：从已发射的字段节点聚合 Shape 到类型节点
	h.buildJavaShapes(em)
	langutils.CaptureValueRefCandidates(em.Result, em.Root, em.FilePath, src)
	langutils.CaptureFnValueCandidates(em.Result, em.Root, em.FilePath, src)

	ctx.Set(javaCtxKey, &javaHandlerContext{
		calls:         st.calls,
		fieldAccesses: st.fieldAccesses,
		funcRanges:    funcRanges,
		tenv:          tenv,
		valueFields:   h.javaValueFields(st.varBuf, src),
	})
}

func newJavaExtractState(em *basetypes.NodeEmitter, src []byte) *javaExtractState {
	return &javaExtractState{
		annotationSeen: make(map[string]bool),
		ifaceMethods:   make(map[string][]string),
		importsByName:  collectJavaImportMap(em.Root, src),
		rnModules:      extractJavaRNModuleNames(src),
	}
}

func (h *JavaHandler) collectJavaMatches(src []byte, em *basetypes.NodeEmitter, st *javaExtractState) {
	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		if h.handleJavaDefinitionMatch(m, em, src, st) {
			return
		}
		if h.handleJavaVariableOrImportMatch(m, em, src, st) {
			return
		}
		if h.handleJavaMethodCallMatch(m, src, st) {
			return
		}
		if h.handleJavaFieldAccessMatch(m, st) {
			return
		}
		h.handleJavaPlainCallMatch(m, src, st)
	})
}

func (h *JavaHandler) handleJavaDefinitionMatch(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, st *javaExtractState) bool {
	switch {
	case m.Captures["class.def"] != nil:
		h.emitClass(m, em, src, st.annotationSeen, st.importsByName)
	case m.Captures["iface.def"] != nil:
		h.emitInterface(m, em, src, st.annotationSeen)
	case m.Captures["enum.def"] != nil:
		h.emitEnum(m, em, src, st.annotationSeen)
	case m.Captures["anon.def"] != nil:
		h.emitAnonymousClass(m, em, src)
	case m.Captures["method.def"] != nil:
		h.emitMethod(m, em, src, st.annotationSeen, st.ifaceMethods)
	case m.Captures["ctor.def"] != nil:
		h.emitConstructor(m, em, src, st.annotationSeen)
	case m.Captures["enum_member.def"] != nil:
		h.emitEnumMember(m, em, src)
	default:
		return false
	}
	return true
}

func (h *JavaHandler) handleJavaVariableOrImportMatch(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, st *javaExtractState) bool {
	switch {
	case m.Captures["fvar.def"] != nil:
		h.emitField(m, em, src)
		st.varBuf = append(st.varBuf, javaVarFromCapture(m, "fvar", false))
	case m.Captures["lvar.def"] != nil:
		h.emitLocalVariable(m, em)
		st.varBuf = append(st.varBuf, javaVarFromCapture(m, "lvar", true))
	case m.Captures["import.def"] != nil:
		h.emitImport(m, em)
	default:
		return false
	}
	return true
}

func javaVarFromCapture(m prequery.QueryResult, prefix string, isLocal bool) javaDeferredVar {
	return javaDeferredVar{
		name:     m.Captures[prefix+".name"].Text,
		explicit: normalizeJavaTypeName(m.Captures[prefix+".type"].Text),
		defNode:  m.Captures[prefix+".def"].Node,
		isLocal:  isLocal,
	}
}

func (h *JavaHandler) handleJavaMethodCallMatch(m prequery.QueryResult, src []byte, st *javaExtractState) bool {
	if m.Captures["callm.expr"] == nil {
		return false
	}
	expr := m.Captures["callm.expr"]
	method := m.Captures["callm.method"].Text
	dc := javaDeferredCall{
		name:        method,
		receiver:    m.Captures["callm.receiver"].Text,
		line:        expr.StartLine + 1,
		isSelector:  true,
		returnUsage: langutils.ClassifyReturnUsage(expr.Node, src, langutils.JavaReturnUsageSpec),
		callNode:    expr.Node,
		argCount:    langutils.CountFieldNamedChildren(expr.Node, "arguments"),
	}
	if wf := javaTemporalStartWorkflowName(expr.Node, method, src); wf != "" {
		dc.tempStartWorkflow = wf
	}
	if sk, sn := javaTemporalSignalQuery(expr.Node, method, src); sk != "" {
		dc.tempSignalKind, dc.tempSignalName = sk, sn
	}
	st.calls = append(st.calls, dc)
	return true
}

func (h *JavaHandler) handleJavaFieldAccessMatch(m prequery.QueryResult, st *javaExtractState) bool {
	if m.Captures["fa.expr"] == nil {
		return false
	}
	expr := m.Captures["fa.expr"]
	st.fieldAccesses = append(st.fieldAccesses, javaDeferredFieldAccess{
		receiver: m.Captures["fa.object"].Text,
		field:    m.Captures["fa.field"].Text,
		line:     expr.StartLine + 1,
		faNode:   expr.Node,
	})
	return true
}

func (h *JavaHandler) handleJavaPlainCallMatch(m prequery.QueryResult, src []byte, st *javaExtractState) bool {
	if m.Captures["call.expr"] == nil {
		return false
	}
	expr := m.Captures["call.expr"]
	if expr.Node != nil && expr.Node.ChildByFieldName("object") != nil {
		return true
	}
	st.calls = append(st.calls, javaDeferredCall{
		name:        m.Captures["call.name"].Text,
		line:        expr.StartLine + 1,
		returnUsage: langutils.ClassifyReturnUsage(expr.Node, src, langutils.JavaReturnUsageSpec),
		callNode:    expr.Node,
		argCount:    langutils.CountFieldNamedChildren(expr.Node, "arguments"),
	})
	return true
}

func applyJavaInterfaceMethods(em *basetypes.NodeEmitter, ifaceMethods map[string][]string) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindInterface {
			continue
		}
		if methods, ok := ifaceMethods[n.Name]; ok {
			if n.Meta == nil {
				n.Meta = make(map[string]any)
			}
			n.Meta[basetypes.MetaMethods] = methods
		}
	}
}

func buildJavaTypeEnv(varBuf []javaDeferredVar, src []byte) typeEnv {
	tenv := make(typeEnv)
	addJavaExplicitLocals(tenv, varBuf)
	addJavaExplicitFields(tenv, varBuf)
	inferJavaLocalTypes(tenv, varBuf, src)
	return tenv
}

func addJavaExplicitLocals(tenv typeEnv, varBuf []javaDeferredVar) {
	for _, v := range varBuf {
		if v.isLocal && v.explicit != "" {
			tenv[v.name] = v.explicit
		}
	}
}

func addJavaExplicitFields(tenv typeEnv, varBuf []javaDeferredVar) {
	for _, v := range varBuf {
		if v.isLocal || v.explicit == "" {
			continue
		}
		if _, exists := tenv[v.name]; !exists {
			tenv[v.name] = v.explicit
		}
	}
}

func inferJavaLocalTypes(tenv typeEnv, varBuf []javaDeferredVar, src []byte) {
	for _, v := range varBuf {
		if !shouldInferJavaLocal(tenv, v) {
			continue
		}
		langutils.WalkNodes(v.defNode, func(n *tsitter.Node) {
			if n.Type() != "object_creation_expression" {
				return
			}
			if typeName := inferTypeFromJavaNewExpr(n, src); typeName != "" {
				tenv[v.name] = typeName
			}
		})
	}
}

func shouldInferJavaLocal(tenv typeEnv, v javaDeferredVar) bool {
	if !v.isLocal || v.defNode == nil {
		return false
	}
	_, exists := tenv[v.name]
	return !exists
}

func (h *JavaHandler) javaValueFields(varBuf []javaDeferredVar, src []byte) map[string]string {
	if len(h.javaInvokers) == 0 {
		return nil
	}
	return javaCollectValueFields(varBuf, src)
}

func (h *JavaHandler) emitJavaFabricManagers(em *basetypes.NodeEmitter, src []byte, rnModules map[string]string) {
	for _, fm := range extractJavaFabricManagers(src, rnModules) {
		h.emitJavaFabricManager(em, fm)
	}
}

func (h *JavaHandler) emitJavaFabricManager(em *basetypes.NodeEmitter, fm javaFabricManager) {
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       "fabric:" + fm.component,
		NodeKind:   basetypes.KindType,
		StartLine:  fm.line,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaFabricComponent: fm.component, basetypes.MetaFabricNative: "java"}
	if len(fm.props) > 0 {
		meta[basetypes.MetaFabricProps] = fm.props
	}
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindType, Name: fm.component,
		FilePath: em.FilePath, StartLine: fm.line, EndLine: fm.line,
		Language: basetypes.LanguageJava, Meta: meta,
	}
	em.Result.AddNode(em.PrepareNode(node))
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: fm.line}))
}

// ProcessDataflow 发射数据流边和字段读写边
func (h *JavaHandler) ProcessDataflow(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey)
	if !ok {
		return
	}
	h.emitJavaDataflow(em.FilePath, src, em)
	h.emitJavaFieldEdges(hc.fieldAccesses, hc.funcRanges, em.Result, hc.tenv, em.FilePath)
	h.emitJavaReads(em.Root, src, em.FilePath, em.Result, hc.tenv)
	h.emitJavaWrites(em.Root, src, em.FilePath, em.Result, hc.tenv)
}

// ProcessFramework 发射 Spring 配置读取检测边
func (h *JavaHandler) ProcessFramework(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.mineSpringConfigReads(src, em.Result)
}

// ProcessClosures 遍历函数/方法体发射闭包捕获节点与边
func (h *JavaHandler) ProcessClosures(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := javaFuncBody(n, em.Root, src)
		if body != nil {
			h.emitJavaClosureNodes(n.ID, n.StartLine, body, src, em.FilePath, em.Result)
		}
	}
}
