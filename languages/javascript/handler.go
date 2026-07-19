package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/javascript"
)

// jsHandlerContext 跨方法共享的提取状态
type jsHandlerContext struct {
	calls      []jsDeferredCall
	vars       []jsDeferredVar
	propExprs  []jsDeferredPropExpr
	arrowNames map[string]bool
	rnVars     map[string]string
}

// jsExtractionState 保存 ExtractNodes 阶段的中间状态
type jsExtractionState struct {
	calls      []jsDeferredCall
	vars       []jsDeferredVar
	propExprs  []jsDeferredPropExpr
	arrowNames map[string]bool
}

const jsCtxKey = "jsHandlerContext"

// JSHandler JavaScript 语言 NodeHandler 实现
// 实现 NodeHandler + DataflowProcessor + ClosureProcessor + CallProcessor + RouteProcessor + SQLProcessor
// （SQL 检测、Fabric 组件仍在 ProcessDataflow 中）
type JSHandler struct {
	qAll *prequery.PreparedQuery
}

// NewJSHandler 创建 JavaScript 语言 handler，预编译 tree-sitter 查询
func NewJSHandler() *JSHandler {
	lang := javascript.GetLanguage()
	return &JSHandler{qAll: prequery.MustPreparedQuery(qJSAll, lang)}
}

// Language 返回语言名称
func (h *JSHandler) Language() string { return basetypes.LanguageJavaScript }

// Extensions 返回支持的文件扩展名
func (h *JSHandler) Extensions() []string {
	return []string{".js", ".jsx", ".mjs", ".cjs", ".xsjs", ".xsjslib"}
}

// Grammar 返回 tree-sitter 语法对象
func (h *JSHandler) Grammar() *tsitter.Language { return javascript.GetLanguage() }

// ExtractNodes 从 JavaScript 源文件中提取图节点和边
func (h *JSHandler) ExtractNodes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	state := newJSExtractionState()
	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		h.handleJSQueryMatch(m, state, em, src)
	})
	h.emitJSTopLevelVars(state, em)
	h.storeJSHandlerContext(state, src, ctx)
}

// newJSExtractionState 创建 JavaScript 提取状态
func newJSExtractionState() *jsExtractionState {
	return &jsExtractionState{arrowNames: make(map[string]bool)}
}

// handleJSQueryMatch 分发 JavaScript 查询捕获结果
func (h *JSHandler) handleJSQueryMatch(m prequery.QueryResult, state *jsExtractionState, em *basetypes.NodeEmitter, src []byte) {
	switch {
	case m.Captures["func.def"] != nil:
		h.emitFunction(m, em, src)
	case m.Captures["arrow.def"] != nil:
		if name := h.emitArrow(m, em, src); name != "" {
			state.arrowNames[name] = true
		}
	case m.Captures["class.def"] != nil:
		h.emitJSClassMatch(m, em, src)
	case m.Captures["objfn.def"] != nil:
		h.emitArrowField(m, em, src)
	case m.Captures["objmethod.def"] != nil:
		h.emitObjectMethod(m, em, src)
		collectCallsInSubtree(m.Captures["objmethod.def"].Node, src, &state.calls)
	case m.Captures["method.def"] != nil:
		h.emitMethod(m, em, src)
	case m.Captures["classarrow.def"] != nil:
		h.emitClassArrowField(m, em, src)
		collectCallsInSubtree(m.Captures["classarrow.def"].Node, src, &state.calls)
	case m.Captures["anon_arrow.def"] != nil:
		h.emitAnonymousArrow(m, em, src)
		collectCallsInSubtree(m.Captures["anon_arrow.def"].Node, src, &state.calls)
	case m.Captures["anon_arrow_pair.def"] != nil:
		h.emitAnonymousArrowPair(m, em, src)
		collectCallsInSubtree(m.Captures["anon_arrow_pair.def"].Node, src, &state.calls)
	case m.Captures["import.def"] != nil:
		h.emitImport(m, em, src)
	case m.Captures["reexport.def"] != nil:
		h.emitReExport(m, em, src)
	case m.Captures["req.def"] != nil:
		h.emitRequire(m, em, src)
	case m.Captures["callm.expr"] != nil:
		state.calls = append(state.calls, jsMemberCallFromMatch(m))
	case m.Captures["call.expr"] != nil:
		state.calls = append(state.calls, jsPlainCallFromMatch(m))
	case m.Captures["new.expr"] != nil:
		state.calls = append(state.calls, jsNewCallFromMatch(m))
	case m.Captures["prop.expr"] != nil:
		appendJSPropExpr(state, m)
	case m.Captures["var.def"] != nil:
		state.vars = append(state.vars, jsVarFromMatch(m, "var"))
	case m.Captures["varDecl.def"] != nil:
		state.vars = append(state.vars, jsVarFromMatch(m, "varDecl"))
	}
}

// emitJSClassMatch 发射类节点并扫描类字段
func (h *JSHandler) emitJSClassMatch(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	classDef := m.Captures["class.def"]
	classID := h.emitClass(m, em, src)
	for i := 0; i < int(classDef.Node.NamedChildCount()); i++ {
		child := classDef.Node.NamedChild(i)
		if child != nil && child.Type() == "class_body" {
			h.walkClassBodyForFields(child, src, em.FilePath, classID, m.Captures["class.name"].Text, em.PkgName, em.Result)
			break
		}
	}
}

// jsMemberCallFromMatch 构造成员调用延迟项
func jsMemberCallFromMatch(m prequery.QueryResult) jsDeferredCall {
	expr := m.Captures["callm.expr"]
	return jsDeferredCall{
		name:     m.Captures["callm.method"].Text,
		receiver: m.Captures["callm.receiver"].Text,
		line:     expr.StartLine + 1,
		isMember: true,
		expr:     expr.Node,
		argCount: jsCallArgCount(expr.Node),
	}
}

// jsPlainCallFromMatch 构造普通调用延迟项
func jsPlainCallFromMatch(m prequery.QueryResult) jsDeferredCall {
	expr := m.Captures["call.expr"]
	return jsDeferredCall{
		name:     m.Captures["call.name"].Text,
		line:     expr.StartLine + 1,
		argCount: jsCallArgCount(expr.Node),
	}
}

// jsNewCallFromMatch 构造 new 调用延迟项
func jsNewCallFromMatch(m prequery.QueryResult) jsDeferredCall {
	expr := m.Captures["new.expr"]
	return jsDeferredCall{
		name:     m.Captures["new.name"].Text,
		line:     expr.StartLine + 1,
		isNew:    true,
		expr:     expr.Node,
		argCount: jsCallArgCount(expr.Node),
	}
}

// appendJSPropExpr 按需收集属性读写表达式
func appendJSPropExpr(state *jsExtractionState, m prequery.QueryResult) {
	expr := m.Captures["prop.expr"]
	if expr.Node.Parent() != nil && expr.Node.Parent().Type() == "call_expression" {
		return
	}
	state.propExprs = append(state.propExprs, jsDeferredPropExpr{
		name:    m.Captures["prop.name"].Text,
		objName: m.Captures["prop.obj"].Text,
		line:    expr.StartLine + 1,
		isWrite: jsIsPropExprWrite(expr.Node),
	})
}

// jsVarFromMatch 构造变量延迟项
func jsVarFromMatch(m prequery.QueryResult, prefix string) jsDeferredVar {
	def := m.Captures[prefix+".def"]
	return jsDeferredVar{
		name:    m.Captures[prefix+".name"].Text,
		defNode: def.Node,
		line:    def.StartLine + 1,
		endLine: def.EndLine + 1,
	}
}

// emitJSTopLevelVars 发射非箭头函数的顶层变量节点
func (h *JSHandler) emitJSTopLevelVars(state *jsExtractionState, em *basetypes.NodeEmitter) {
	for _, v := range state.vars {
		if state.arrowNames[v.name] {
			continue
		}
		parent := v.defNode.Parent()
		if parent != nil && parent.Type() == "export_statement" {
			parent = parent.Parent()
		}
		if parent == nil || parent.Type() != "program" {
			continue
		}
		nodeAuto204 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindVariable, Name: v.name, StartLine: v.line, StartCol: 0, EndLine: v.endLine, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
		em.Result.AddNode(nodeAuto204)
		em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto204.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: v.line}))
	}
}

// storeJSHandlerContext 保存 JavaScript 后处理阶段需要的上下文
func (h *JSHandler) storeJSHandlerContext(state *jsExtractionState, src []byte, ctx *basetypes.HandlerCtx) {
	rnVars := langutils.RNNativeModuleVars(src)
	ctx.Set(jsCtxKey, &jsHandlerContext{
		calls:      state.calls,
		vars:       state.vars,
		propExprs:  state.propExprs,
		arrowNames: state.arrowNames,
		rnVars:     rnVars,
	})
}

// ProcessDataflow 发射调用边、字段读写边、数据流边及框架模板
func (h *JSHandler) ProcessDataflow(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey)
	if !ok {
		return
	}
	tenv := jsBuildTypeEnv(em.Root, src)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.jsEmitFieldReads(em.FilePath, em.Result, hc.propExprs, funcRanges, tenv)
	h.jsEmitFieldWrites(em.FilePath, em.Result, hc.propExprs, funcRanges, tenv)

	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := findJSFuncBody(n, em.Root, src)
		if body != nil {
			h.emitJSXRenderEdges(n.ID, body, src, em.FilePath, em.Result)
		}
	}

	h.emitJSDataflow(em, src)
	langutils.ApplyFrameworkTemplatePasses(src, em.FilePath, em.FileID, basetypes.LanguageJavaScript, em.Result)

	langutils.EmitFabricComponentNodes(src, em.FilePath, basetypes.LanguageJavaScript, em.FileID, em.Result)
}

// ProcessClosures 遍历函数/方法体发射闭包捕获节点与边
func (h *JSHandler) ProcessClosures(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := findJSFuncBody(n, em.Root, src)
		if body != nil {
			h.emitJSClosureNodes(n.ID, body, src, em.FilePath, em.Result)
		}
	}
}
