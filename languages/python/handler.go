package python

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/packages"
	langreferences "github.com/winezer0/parser/languages/langutils/references"
	pylexical "github.com/winezer0/parser/languages/python/lexical"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/python"
)

// pythonDeferredPropExpr is a deferred attribute expression used to emit field read/write edges.
type pythonDeferredPropExpr struct {
	name    string
	objName string
	objNode *tsitter.Node
	src     []byte
	line    int
	col     int
}

// pyDeferredClass is a deferred class definition used for P2 ORM detection.
type pyDeferredClass struct {
	classNode *tsitter.Node
	classID   string
}

// pyHandlerContext stores extraction state shared across methods.
type pyHandlerContext struct {
	tenv            typeEnv
	imports         map[string]string
	tenvHasExplicit map[string]bool
	calls           []pyDeferredCall
	classes         []pyDeferredClass
	functionBodies  *functions.FunctionBodyIndex
}

const pyCtxKey = "pyHandlerContext"

// PyHandler is the Python NodeHandler implementation.
// It implements NodeHandler, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, CallProcessor, FrameworkProcessor, RouteProcessor, SQLProcessor, and ClosureProcessor.
type PyHandler struct {
	qAll *prequery.PreparedQuery
}

// NewPyHandler creates the Python handler and precompiles the tree-sitter query.
func NewPyHandler() *PyHandler {
	lang := python.GetLanguage()
	return &PyHandler{qAll: prequery.MustPreparedQuery(qPyAll, lang)}
}

// Close releases the queries owned by the Python handler.
func (h *PyHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language returns the language name.
func (h *PyHandler) Language() string { return basetypes.LanguagePython }

// Extensions returns the supported file extensions.
func (h *PyHandler) Extensions() []string { return []string{".py"} }

// Grammar returns the tree-sitter grammar object.
func (h *PyHandler) Grammar() *tsitter.Language { return python.GetLanguage() }

// ExtractNodes extracts graph nodes and edges from a Python source file.
func (h *PyHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	if hasPythonMainGuard(em.Root, src) {
		em.SetFileMeta(basetypes.MetaScriptEntrypoint, true)
	}
	hc := &pyHandlerContext{
		tenv:            make(typeEnv),
		imports:         make(map[string]string),
		tenvHasExplicit: make(map[string]bool),
	}
	annotationSeen := make(map[string]bool)
	classIDs := make(map[uint32]string)

	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["func.def"] != nil:
			funcNode := m.Captures["func.def"].Node
			callerID := h.emitFunction(funcNode, src, em, annotationSeen, classIDs)
			if callerID != "" {
				h.emitPyThrowsEdges(funcNode, em, callerID, src)
			}

		case m.Captures["class.def"] != nil:
			classNode := m.Captures["class.def"].Node
			classID := h.emitClass(classNode, src, em, annotationSeen)
			if classID != "" {
				classIDs[classNode.StartByte()] = classID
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
				line:     basetypes.SourceLineFromZeroBased(m.Captures["callattr.expr"].StartLine),
				isAttr:   true,
				expr:     m.Captures["callattr.expr"].Node,
				src:      src,
				argCount: pyCallArgCount(m.Captures["callattr.expr"].Node),
			})

		case m.Captures["call.expr"] != nil:
			hc.calls = append(hc.calls, pyDeferredCall{
				name:     m.Captures["call.name"].Text,
				line:     basetypes.SourceLineFromZeroBased(m.Captures["call.expr"].StartLine),
				expr:     m.Captures["call.expr"].Node,
				src:      src,
				argCount: pyCallArgCount(m.Captures["call.expr"].Node),
			})

		case m.Captures["subcall.expr"] != nil:
			hc.calls = append(hc.calls, pyDeferredCall{
				receiver:  m.Captures["subcall.receiver"].Text,
				key:       m.Captures["subcall.key"].Text,
				keyNode:   m.Captures["subcall.key"].Node,
				line:      basetypes.SourceLineFromZeroBased(m.Captures["subcall.expr"].StartLine),
				isDynamic: true,
				expr:      m.Captures["subcall.expr"].Node,
				src:       src,
			})

		case m.Captures["getattr.expr"] != nil:
			hc.calls = append(hc.calls, pyDeferredCall{
				name:      m.Captures["getattr.name"].Text,
				line:      basetypes.SourceLineFromZeroBased(m.Captures["getattr.expr"].StartLine),
				isDynamic: true,
				mechanism: basetypes.DynamicMechanismReflection,
				expr:      m.Captures["getattr.expr"].Node,
				src:       src,
				argCount:  pyCallArgCount(m.Captures["getattr.expr"].Node),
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

	em.Result.LexicalSnapshot = pylexical.Build(em.Root, src, em.Result.ImportBindingFacts)
	if err := lexical.Prepare(em.Result); err != nil {
		ctx.ReportStageDiagnostic(basetypes.StageDiagnostic{Code: basetypes.DiagnosticExtractionFailed, Message: err.Error(), FilePath: em.FilePath})
		return
	}
	ctx.Set(pyCtxKey, hc)
	hc.functionBodies = functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(em.Result), "function_definition")
	for _, ownerID := range hc.functionBodies.Order {
		entry := hc.functionBodies.ByID[ownerID]
		if entry.Body != nil {
			h.emitPyClosureNodes(ownerID, entry.Body, src, em, hc.tenv, false)
		}
	}
}

// hasPythonMainGuard recognizes the AST-level script launcher idiom without
// classifying an arbitrary function named main as a process entrypoint.
func hasPythonMainGuard(root *tsitter.Node, src []byte) bool {
	if root == nil {
		return false
	}
	var walk func(*tsitter.Node) bool
	walk = func(node *tsitter.Node) bool {
		if node == nil {
			return false
		}
		if node.Type() == "if_statement" {
			condition := node.ChildByFieldName("condition")
			text := strings.Join(strings.Fields(condition.Content(src)), " ")
			text = strings.Trim(text, "()")
			if text == `__name__ == "__main__"` || text == `__name__ == '__main__'` ||
				text == `"__main__" == __name__` || text == `'__main__' == __name__` {
				return true
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if walk(node.NamedChild(i)) {
				return true
			}
		}
		return false
	}
	return walk(root)
}

// ProcessStructuralFacts emits Python reads, writes, and value-reference facts.
func (h *PyHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey)
	if !ok {
		return
	}
	h.emitPythonReads(em, src, hc.tenv)
	h.emitPythonWrites(em, src, hc.tenv)
	ownerAt := func(node *tsitter.Node) string {
		return pythonCallableBodyOwnerAt(h.pyFunctionBodies(em, ctx), node, em.Result)
	}
	langreferences.CaptureFnValueCandidates(em, src, ownerAt)
	langreferences.CaptureValueRefCandidates(em, src, ownerAt)
	langframeworks.MaybeEnrichDatabricks(src, em)
}

// ProcessFullValueFlow emits Python complex value propagation.
func (h *PyHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	var candidates map[string]bool
	if ctx != nil {
		candidates = ctx.FullValueFlowCandidates
	}
	h.emitPyDataflow(em, src, pyFlowFull, facts, candidates, h.pyFunctionBodies(em, ctx))
}

// ProcessBaseValueFlow emits Python bounded assignments, arguments, and returns.
func (h *PyHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	h.emitPyDataflow(em, src, pyFlowBase, facts, nil, h.pyFunctionBodies(em, ctx))
	materializePyBaseFacts(facts, em)
}

// ProcessClosures walks function and method bodies and emits closure capture nodes and edges.
func (h *PyHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	functionBodies := h.pyFunctionBodies(em, ctx)
	var tenv typeEnv
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey); ok && hc != nil {
			tenv = hc.tenv
		}
	}
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		if entry, ok := functionBodies.ByID[n.ID]; ok && entry.Body != nil {
			h.emitPyClosureNodes(n.ID, entry.Body, src, em, tenv, true)
		}
	}
}

// pyFunctionBodies returns the handler's one-pass function body index.
func (h *PyHandler) pyFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(em.Result), "function_definition")
}

// ProcessFramework detects framework semantics such as Celery tasks, ORM models, and PubSub events.
func (h *PyHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey)
	if !ok {
		h.minePyCeleryTasks(src, em, index)
		return
	}

	// Detect Celery tasks.
	h.minePyCeleryTasks(src, em, index)

	// Detect ORM models by walking class definitions collected in phase P0.
	for _, dc := range hc.classes {
		h.detectPythonORMModel(dc.classNode, dc.classID, src, em)
	}

	// Detect PubSub usage by walking call expressions collected in phase P0.
	bodies := h.pyCallableBodies(em, ctx)
	importPaths := importPaths(hc.imports)
	for _, c := range hc.calls {
		if !c.isAttr {
			continue
		}
		callerID := bodies.FindEnclosingFuncAtByte(c.expr.StartByte())
		if callerID == "" {
			continue
		}
		h.detectPyPubsubCall(c.expr, c.name, c.src, em, c.line, callerID, importPaths)
	}
}
