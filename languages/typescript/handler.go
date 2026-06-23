package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	prequery2 "github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/tsx"
	"github.com/winezer0/parser/tsitter/typescript"
)

// tsHandlerContext 跨方法共享的提取状态
type tsHandlerContext struct {
	calls          []deferredCall
	classCarries   []classCarry
	vars           []deferredVar
	tenv           typeEnv
	imports        map[string]string
	arrowNames     map[string]bool
	annotationSeen map[string]bool
}

const tsCtxKey = "tsHandlerContext"

// TSHandler TypeScript 语言 NodeHandler 实现
// 实现 NodeHandler + GrammarRouter + DataflowProcessor + ClosureProcessor + CallProcessor + SQLProcessor
type TSHandler struct {
	tsQAll  *prequery2.PreparedQuery
	tsxQAll *prequery2.PreparedQuery
}

// NewTSHandler 创建 TypeScript 语言 handler，预编译 tree-sitter 查询
func NewTSHandler() *TSHandler {
	tsLang := typescript.GetLanguage()
	tsxLang := tsx.GetLanguage()
	return &TSHandler{
		tsQAll:  prequery2.MustPreparedQuery(tsQAll, tsLang),
		tsxQAll: prequery2.MustPreparedQuery(tsQAll, tsxLang),
	}
}

// Language 返回语言名称
func (h *TSHandler) Language() string { return basetypes.LanguageTypeScript }

// Extensions 返回支持的文件扩展名
func (h *TSHandler) Extensions() []string {
	return []string{".ts", ".tsx", ".mts", ".cts"}
}

// Grammar 返回 tree-sitter 语法对象
func (h *TSHandler) Grammar() *tsitter.Language { return typescript.GetLanguage() }

// GrammarFor 多语法路由：.tsx 文件使用 TSX 语法，其它使用 TypeScript 语法
func (h *TSHandler) GrammarFor(filePath string) *tsitter.Language {
	if strings.HasSuffix(strings.ToLower(filePath), ".tsx") {
		return tsx.GetLanguage()
	}
	return typescript.GetLanguage()
}

// ExtractNodes 从 TypeScript 源文件中提取图节点和边
func (h *TSHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	qAll := h.tsQAll
	if strings.HasSuffix(strings.ToLower(em.FilePath), ".tsx") {
		qAll = h.tsxQAll
	}

	imports := make(map[string]string)
	arrowNames := make(map[string]bool)
	tenv := make(typeEnv)
	annotationSeen := make(map[string]bool)

	var calls []deferredCall
	var vars []deferredVar
	var classCarries []classCarry

	prequery2.EachMatch(qAll, root, src, func(m prequery2.QueryResult) {
		switch {
		case m.Captures["func.def"] != nil:
			h.emitFunction(m, em, src)

		case m.Captures["arrow.def"] != nil:
			if name := h.emitArrow(m, em, src); name != "" {
				arrowNames[name] = true
			}

		case m.Captures["objfn.def"] != nil:
			h.emitArrowField(m, em, src)

		case m.Captures["class.def"] != nil:
			classID := h.emitClass(m, em, src)
			def := m.Captures["class.def"]
			if def.Node != nil && classID != "" {
				classCarries = append(classCarries, classCarry{node: def.Node, id: classID})
				emitTSAnnotationEdges(classDecorators(def.Node), classID, em, src, annotationSeen)
			}

		case m.Captures["iface.def"] != nil:
			h.emitInterface(m, em, src)

		case m.Captures["type.def"] != nil:
			h.emitTypeAlias(m, em, src)

		case m.Captures["enum.def"] != nil:
			h.emitEnum(m, em, src)

		case m.Captures["import.def"] != nil:
			h.emitImport(m, em, src, imports)

		case m.Captures["reexport.def"] != nil:
			h.emitReExport(m, em, src)

		case m.Captures["method.def"] != nil:
			methodID := h.emitMethod(m, em, src)
			if methodID != "" && m.Captures["method.def"].Node != nil {
				emitTSMethodAnnotationEdges(m.Captures["method.def"].Node, methodID, em, src, annotationSeen)
			}

		case m.Captures["prop.def"] != nil:
			h.emitClassProperty(m, em, src)

		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			calls = append(calls, deferredCall{
				name:     m.Captures["call.name"].Text,
				line:     expr.StartLine + 1,
				expr:     expr.Node,
				argCount: langutils2.CountFieldNamedChildren(expr.Node, "arguments"),
			})

		case m.Captures["new.expr"] != nil:
			expr := m.Captures["new.expr"]
			className := m.Captures["new.name"].Text
			calls = append(calls, deferredCall{
				name:     className,
				line:     expr.StartLine + 1,
				isNew:    true,
				expr:     expr.Node,
				argCount: langutils2.CountFieldNamedChildren(expr.Node, "arguments"),
			})

		case m.Captures["callm.expr"] != nil:
			expr := m.Captures["callm.expr"]
			calls = append(calls, deferredCall{
				method:   m.Captures["callm.method"].Text,
				receiver: m.Captures["callm.receiver"].Text,
				line:     expr.StartLine + 1,
				isMember: true,
				expr:     expr.Node,
				argCount: langutils2.CountFieldNamedChildren(expr.Node, "arguments"),
			})

		case m.Captures["tvar.def"] != nil:
			name := m.Captures["tvar.name"].Text
			if tn := normalizeTypeName(m.Captures["tvar.type"].Text); tn != "" {
				tenv[name] = tn
			}

		case m.Captures["var.def"] != nil:
			def := m.Captures["var.def"]
			vars = append(vars, deferredVar{
				name:    m.Captures["var.name"].Text,
				defNode: def.Node,
				startLn: def.StartLine,
				endLn:   def.EndLine,
			})
		}
	})

	for _, cc := range classCarries {
		walkClassMembers(cc.node, src, cc.id, em, tenv)
	}

	ctx.Set(tsCtxKey, &tsHandlerContext{
		calls:          calls,
		classCarries:   classCarries,
		vars:           vars,
		tenv:           tenv,
		imports:        imports,
		arrowNames:     arrowNames,
		annotationSeen: annotationSeen,
	})
}

// ProcessDataflow 发射数据流边、JSX 组件渲染边及框架模板通道
func (h *TSHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if !ok {
		return
	}

	for k, v := range hc.tenv {
		ctx.TypeEnv[k] = v
	}
	for k, v := range hc.imports {
		ctx.Imports[k] = v
	}

	emitTSDataflow(em, root, src)

	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := tsFuncBody(n, root, src)
		if body != nil {
			emitJSXRenderEdges(string(n.ID), body, src, em)
		}
	}

	langutils2.ApplyFrameworkTemplatePasses(src, em.FilePath, string(em.FileID), basetypes.LanguageTypeScript, em.Result)

	langutils2.EmitFabricComponentNodes(src, em.FilePath, basetypes.LanguageTypeScript, string(em.FileID), em.Result)
}

// ProcessClosures 遍历函数/方法体发射闭包捕获节点与边
func (h *TSHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := tsFuncBody(n, root, src)
		if body != nil {
			emitTSClosureNodes(string(n.ID), n.StartLine, body, src, em)
		}
	}
}
