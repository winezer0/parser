package python

import (
	"unicode"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/python"
)

// pythonDeferredPropExpr 延迟处理的属性表达式，用于字段读写边发射
type pythonDeferredPropExpr struct {
	name    string
	objName string
	line    int
}

// pyDeferredClass 延迟处理的类定义，用于 P2 阶段 ORM 检测
type pyDeferredClass struct {
	classNode *tsitter.Node
	classID   string
}

// pyHandlerContext 跨方法共享的提取状态
type pyHandlerContext struct {
	tenv            typeEnv
	imports         map[string]string
	tenvHasExplicit map[string]bool
	calls           []pyDeferredCall
	classes         []pyDeferredClass
}

const pyCtxKey = "pyHandlerContext"

// PyHandler Python 语言 NodeHandler 实现
// 实现 NodeHandler + DataflowProcessor + CallProcessor + FrameworkProcessor + RouteProcessor + SQLProcessor + ClosureProcessor
type PyHandler struct {
	qAll *prequery.PreparedQuery
}

// NewPyHandler 创建 Python 语言 handler，预编译 tree-sitter 查询
func NewPyHandler() *PyHandler {
	lang := python.GetLanguage()
	return &PyHandler{qAll: prequery.MustPreparedQuery(qPyAll, lang)}
}

// Language 返回语言名称
func (h *PyHandler) Language() string { return basetypes.LanguagePython }

// Extensions 返回支持的文件扩展名
func (h *PyHandler) Extensions() []string { return []string{".py"} }

// Grammar 返回 tree-sitter 语法对象
func (h *PyHandler) Grammar() *tsitter.Language { return python.GetLanguage() }

// ExtractNodes 从 Python 源文件中提取图节点和边
func (h *PyHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, root, src)
	hc := &pyHandlerContext{
		tenv:            make(typeEnv),
		imports:         make(map[string]string),
		tenvHasExplicit: make(map[string]bool),
	}
	annotationSeen := make(map[string]bool)

	// 第 0 遍：复用 emitTopLevelVar 模式，确保顶层变量使用新的 emitter 上下文
	_ = annotationSeen // 供 emitFunction 使用

	prequery.EachMatch(h.qAll, root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["func.def"] != nil:
			funcNode := m.Captures["func.def"].Node
			callerID := h.emitFunction(funcNode, src, em, annotationSeen)
			if callerID != "" {
				h.emitPyThrowsEdges(funcNode, em, callerID, src)
			}

		case m.Captures["class.def"] != nil:
			classNode := m.Captures["class.def"].Node
			classID := h.emitClass(classNode, src, em, annotationSeen)
			if classID != "" {
				hc.classes = append(hc.classes, pyDeferredClass{classNode: classNode, classID: classID})
			}

		case m.Captures["import.def"] != nil:
			h.emitImport(m.Captures["import.def"].Node, src, em, hc.imports)

		case m.Captures["importfrom.def"] != nil:
			h.emitImportFrom(m.Captures["importfrom.def"].Node, src, em, hc.imports)

		case m.Captures["importfrom_rel.def"] != nil:
			var relNode *tsitter.Node
			if relCap := m.Captures["importfrom.rel"]; relCap != nil {
				relNode = relCap.Node
			}
			h.emitImportFromRelative(m.Captures["importfrom_rel.def"].Node, relNode, src, em, hc.imports)

		case m.Captures["callattr.expr"] != nil:
			hc.calls = append(hc.calls, pyDeferredCall{
				name:     m.Captures["callattr.method"].Text,
				receiver: m.Captures["callattr.receiver"].Text,
				line:     m.Captures["callattr.expr"].StartLine + 1,
				isAttr:   true,
				expr:     m.Captures["callattr.expr"].Node,
				src:      src,
			})

		case m.Captures["call.expr"] != nil:
			hc.calls = append(hc.calls, pyDeferredCall{
				name: m.Captures["call.name"].Text,
				line: m.Captures["call.expr"].StartLine + 1,
				expr: m.Captures["call.expr"].Node,
				src:  src,
			})

		case m.Captures["subcall.expr"] != nil:
			hc.calls = append(hc.calls, pyDeferredCall{
				receiver:  m.Captures["subcall.receiver"].Text,
				key:       m.Captures["subcall.key"].Text,
				line:      m.Captures["subcall.expr"].StartLine + 1,
				isDynamic: true,
				expr:      m.Captures["subcall.expr"].Node,
				src:       src,
			})

		case m.Captures["tvar.def"] != nil:
			name := m.Captures["tvar.name"].Text
			typeName := normalizePyTypeName(m.Captures["tvar.type"].Text)
			if typeName != "" {
				hc.tenv[name] = typeName
				hc.tenvHasExplicit[name] = true
			}

		case m.Captures["uvar.def"] != nil:
			name := m.Captures["uvar.name"].Text
			if hc.tenvHasExplicit[name] {
				return
			}
			if _, exists := hc.tenv[name]; exists {
				return
			}
			callee := m.Captures["uvar.callee"].Text
			if callee != "" && unicode.IsUpper(rune(callee[0])) {
				hc.tenv[name] = callee
			}

		case m.Captures["var.def"] != nil:
			h.emitTopLevelVar(m.Captures["var.def"].Node, src, em)
		}
	})

	ctx.Set(pyCtxKey, hc)
}

// ProcessDataflow 发射调用边、数据流边、字段访问边
func (h *PyHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey)
	if !ok {
		return
	}
	h.emitPyDataflow(em, root, src)
	h.emitPythonReads(em, src, root, hc.tenv)
	h.emitPythonWrites(em, src, root, hc.tenv)
	langutils.CaptureFnValueCandidates(em.Result, root, em.FilePath, src)
	langutils.CaptureValueRefCandidates(em.Result, root, em.FilePath, src)
	langutils.MaybeEnrichDatabricks(em.FilePath, em.FilePath, src, em.Result)
}

// ProcessClosures 遍历函数/方法体发射闭包捕获节点与边
func (h *PyHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := pyFuncBody(n, root, src)
		if body != nil {
			h.emitPyClosureNodes(n.ID, n.StartLine, body, src, em.FilePath, em.Result)
		}
	}
}

// ProcessFramework 框架语义检测：Celery 任务、ORM 模型、PubSub 事件
func (h *PyHandler) ProcessFramework(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey)
	if !ok {
		h.minePyCeleryTasks(root, src, em)
		return
	}

	// Celery 任务检测
	h.minePyCeleryTasks(root, src, em)

	// ORM 模型检测：遍历 P0 阶段收集的类定义
	for _, dc := range hc.classes {
		h.detectPythonORMModel(dc.classNode, src, em.FilePath, dc.classID, em.Result)
	}

	// PubSub 检测：遍历 P0 阶段收集的调用表达式
	funcRanges := langutils.BuildFuncRanges(em.Result)
	importPaths := importPaths(hc.imports)
	for _, c := range hc.calls {
		if !c.isAttr {
			continue
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		h.detectPyPubsubCall(c.expr, c.name, c.src, em.FilePath, c.line, em.Result, callerID, importPaths)
	}
}
