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
func (h *JSHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, root, src)

	arrowNames := make(map[string]bool)
	var calls []jsDeferredCall
	var vars []jsDeferredVar
	var propExprs []jsDeferredPropExpr

	prequery.EachMatch(h.qAll, root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["func.def"] != nil:
			h.emitFunction(m, em, src)
		case m.Captures["arrow.def"] != nil:
			if name := h.emitArrow(m, em, src); name != "" {
				arrowNames[name] = true
			}
		case m.Captures["class.def"] != nil:
			classDef := m.Captures["class.def"]
			classID := h.emitClass(m, em, src)
			for i := 0; i < int(classDef.Node.NamedChildCount()); i++ {
				child := classDef.Node.NamedChild(i)
				if child != nil && child.Type() == "class_body" {
					h.walkClassBodyForFields(child, src, em.FilePath, classID, m.Captures["class.name"].Text, em.PkgName, em.Result)
					break
				}
			}
		case m.Captures["objfn.def"] != nil:
			h.emitArrowField(m, em, src)
		case m.Captures["objmethod.def"] != nil:
			h.emitObjectMethod(m, em, src)
			collectCallsInSubtree(m.Captures["objmethod.def"].Node, src, &calls)
		case m.Captures["method.def"] != nil:
			h.emitMethod(m, em, src)
		case m.Captures["classarrow.def"] != nil:
			h.emitClassArrowField(m, em, src)
			collectCallsInSubtree(m.Captures["classarrow.def"].Node, src, &calls)
		case m.Captures["anon_arrow.def"] != nil:
			h.emitAnonymousArrow(m, em, src)
			collectCallsInSubtree(m.Captures["anon_arrow.def"].Node, src, &calls)
		case m.Captures["anon_arrow_pair.def"] != nil:
			h.emitAnonymousArrowPair(m, em, src)
			collectCallsInSubtree(m.Captures["anon_arrow_pair.def"].Node, src, &calls)
		case m.Captures["import.def"] != nil:
			h.emitImport(m, em, src)
		case m.Captures["reexport.def"] != nil:
			h.emitReExport(m, em, src)
		case m.Captures["req.def"] != nil:
			h.emitRequire(m, em, src)
		case m.Captures["callm.expr"] != nil:
			expr := m.Captures["callm.expr"]
			calls = append(calls, jsDeferredCall{
				name:     m.Captures["callm.method"].Text,
				receiver: m.Captures["callm.receiver"].Text,
				line:     expr.StartLine + 1,
				isMember: true,
				expr:     expr.Node,
				argCount: jsCallArgCount(expr.Node),
			})
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			calls = append(calls, jsDeferredCall{
				name:     m.Captures["call.name"].Text,
				line:     expr.StartLine + 1,
				argCount: jsCallArgCount(expr.Node),
			})
		case m.Captures["new.expr"] != nil:
			expr := m.Captures["new.expr"]
			calls = append(calls, jsDeferredCall{
				name:     m.Captures["new.name"].Text,
				line:     expr.StartLine + 1,
				isNew:    true,
				expr:     expr.Node,
				argCount: jsCallArgCount(expr.Node),
			})
		case m.Captures["prop.expr"] != nil:
			expr := m.Captures["prop.expr"]
			if expr.Node.Parent() != nil && expr.Node.Parent().Type() == "call_expression" {
				break
			}
			propExprs = append(propExprs, jsDeferredPropExpr{
				name:    m.Captures["prop.name"].Text,
				objName: m.Captures["prop.obj"].Text,
				line:    expr.StartLine + 1,
				isWrite: jsIsPropExprWrite(expr.Node),
			})
		case m.Captures["var.def"] != nil:
			def := m.Captures["var.def"]
			vars = append(vars, jsDeferredVar{name: m.Captures["var.name"].Text, defNode: def.Node, line: def.StartLine + 1, endLine: def.EndLine + 1})
		case m.Captures["varDecl.def"] != nil:
			def := m.Captures["varDecl.def"]
			vars = append(vars, jsDeferredVar{name: m.Captures["varDecl.name"].Text, defNode: def.Node, line: def.StartLine + 1, endLine: def.EndLine + 1})
		}
	})

	// 发射非箭头函数的变量节点
	for _, v := range vars {
		if arrowNames[v.name] {
			continue
		}
		parent := v.defNode.Parent()
		if parent != nil && parent.Type() == "export_statement" {
			parent = parent.Parent()
		}
		if parent == nil || parent.Type() != "program" {
			continue
		}
		em.AddNodeAndDefines(basetypes.KindVariable, v.name, v.line, 0, v.endLine, 0, "", nil, nil)
	}

	rnVars := langutils.RNNativeModuleVars(src)
	ctx.Set(jsCtxKey, &jsHandlerContext{
		calls:      calls,
		vars:       vars,
		propExprs:  propExprs,
		arrowNames: arrowNames,
		rnVars:     rnVars,
	})
}

// ProcessDataflow 发射调用边、字段读写边、数据流边及框架模板
func (h *JSHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey)
	if !ok {
		return
	}
	tenv := jsBuildTypeEnv(root, src)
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
		body := findJSFuncBody(n, root, src)
		if body != nil {
			h.emitJSXRenderEdges(n.ID, body, src, em.FilePath, em.Result)
		}
	}

	h.emitJSDataflow(root, em.FilePath, src, em.Result)
	langutils.ApplyFrameworkTemplatePasses(src, em.FilePath, em.FileID, basetypes.LanguageJavaScript, em.Result)

	langutils.EmitFabricComponentNodes(src, em.FilePath, basetypes.LanguageJavaScript, em.FileID, em.Result)
}

// ProcessClosures 遍历函数/方法体发射闭包捕获节点与边
func (h *JSHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := findJSFuncBody(n, root, src)
		if body != nil {
			h.emitJSClosureNodes(n.ID, n.StartLine, body, src, em.FilePath, em.Result)
		}
	}
}
