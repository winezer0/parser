package cpp

import (
	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/packages"
	sharedlexical "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/cpp"
)

// cppHandlerContext is cross-method shared extraction state
type cppHandlerContext struct {
	calls          []cppDeferredCall
	funcRanges     *funcRange
	declarations   *cppDeclarationContext
	functionBodies *functions.FunctionBodyIndex
}

const cppCtxKey = "cppHandlerContext"

// CppHandler is the C++ language NodeHandler implementation
// CppHandler implements NodeHandler, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, FrameworkProcessor, ClosureProcessor, and CallProcessor.
type CppHandler struct {
	qAll *prequery.PreparedQuery
}

// NewCppHandler creates a C++ language handler, precompiles tree-sitter queries
func NewCppHandler() *CppHandler {
	lang := cpp.GetLanguage()
	return &CppHandler{qAll: prequery.MustPreparedQuery(qCppAll, lang)}
}

// Close releases the queries owned by the C++ handler.
func (h *CppHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language returns the language name
func (h *CppHandler) Language() string { return basetypes.LanguageCpp }

// Extensions returns the supported file extensions
func (h *CppHandler) Extensions() []string {
	return []string{".cpp", ".cc", ".cxx", ".hpp", ".hxx"}
}

// Grammar returns the tree-sitter grammar object
func (h *CppHandler) Grammar() *tsitter.Language { return cpp.GetLanguage() }

// ExtractNodes extracts graph nodes and edges from C++ source files
func (h *CppHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.Result.LexicalSnapshot = cpplexical.Build(em.Root, src)
	if err := sharedlexical.Prepare(em.Result); err != nil {
		panic(err)
	}
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)

	var calls []cppDeferredCall

	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["ns.def"] != nil:
			h.emitNamespace(m, em)
		case m.Captures["class.def"] != nil:
			h.emitClass(m, em, src)
		case m.Captures["struct.def"] != nil:
			h.emitStruct(m, em, src)
		case m.Captures["enum.def"] != nil:
			h.emitEnum(m, em, src)
		case m.Captures["alias.def"] != nil:
			h.emitTypeAlias(m, em, src)
		case m.Captures["func.def"] != nil:
			// Inline methods are emitted once by the enclosing class traversal.
			if !h.isCppClassMethod(m, src) {
				h.emitFunction(m, em, src)
			}
		case m.Captures["qfunc.def"] != nil:
			h.emitClassMethod(m, em, src)
		case m.Captures["include.def"] != nil:
			h.emitInclude(m, em)
		case m.Captures["macro.def"] != nil:
			h.emitMacro(m, em, src, false)
		case m.Captures["macrofn.def"] != nil:
			h.emitMacro(m, em, src, true)
		case m.Captures["callm.expr"] != nil:
			expr := m.Captures["callm.expr"]
			calls = append(calls, cppDeferredCall{
				receiver: cppMemberCallReceiverText(expr.Node, src),
				name:     m.Captures["callm.method"].Text,
				line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
				isMember: true,
				node:     expr.Node,
				argCount: cppCallArgCount(expr.Node),
			})
		case m.Captures["callq.expr"] != nil:
			expr := m.Captures["callq.expr"]
			calls = append(calls, cppDeferredCall{
				receiver: cppQualifiedCallReceiverText(expr.Node, src),
				name:     cppCallName(expr.Node, src),
				line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
				isMember: true,
				node:     expr.Node,
				argCount: cppCallArgCount(expr.Node),
			})
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			calls = append(calls, cppDeferredCall{
				name:     m.Captures["call.name"].Text,
				line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
				node:     expr.Node,
				argCount: cppCallArgCount(expr.Node),
			})
		case m.Captures["callany.expr"] != nil:
			expr := m.Captures["callany.expr"]
			calls = append(calls, cppDeferredCall{name: cppCallName(expr.Node, src), receiver: cppCallReceiverText(expr.Node, src), line: basetypes.SourceLineFromZeroBased(expr.StartLine), isMember: cppIsMemberCallNode(expr.Node), node: expr.Node, argCount: cppCallArgCount(expr.Node)})
		case m.Captures["new.expr"] != nil:
			expr := m.Captures["new.expr"]
			calls = append(calls, cppDeferredCall{
				name:     m.Captures["new.type"].Text,
				line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
				node:     expr.Node,
				isNew:    true,
				argCount: cppNewArgCount(expr.Node),
			})
		case m.Captures["op.def"] != nil:
			h.emitOperator(m, em, src)
		}
	})

	calls = uniqueCppCalls(calls)
	cppAnnotateStandardLibraryCalls(em.Result, calls)
	funcRanges := buildFuncRanges(em.Result)
	functionBodies := buildCppFunctionBodies(em.Root, em.Result)
	for _, ownerID := range functionBodies.Order {
		if entry, ok := functionBodies.ByID[ownerID]; ok && entry.Body != nil {
			h.emitCppClosureNodes(ownerID, entry.Body, src, em)
		}
	}
	ctx.Set(cppCtxKey, &cppHandlerContext{
		calls:          calls,
		funcRanges:     funcRanges,
		declarations:   newCppDeclarationContext(em.Root, src, em.Result),
		functionBodies: functionBodies,
	})

	// PkgName/QualName post-processing is unified by ExtractPipeline.Run() executed after P2
}

// ProcessStructuralFacts emits C++ field reads and writes.
// ProcessStructuralFacts emits C++ field reads and writes.
func (h *CppHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	h.emitCppReads(em, src, hc.funcRanges, hc.declarations)
	h.emitCppWrites(em, src, hc.funcRanges, hc.declarations)
}

// ProcessFullValueFlow emits complex C++ value propagation.
func (h *CppHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	var facts *basetypes.FlowFactBuilder
	var candidates map[string]bool
	if ctx != nil {
		facts, candidates = ctx.GetFlowFactBuilder(), ctx.FullValueFlowCandidates
	}
	h.emitCppDataflow(em, src, cppFlowInput{mode: cppFlowFull, facts: facts, candidates: candidates, state: hc})
}

// ProcessBaseValueFlow emits bounded C++ assignments, arguments, and returns.
func (h *CppHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	h.emitCppDataflow(em, src, cppFlowInput{mode: cppFlowBase, facts: facts, state: hc})
	materializeCppBaseFacts(facts, em)
}

// ProcessFramework emits C++ framework semantic edges (Qt signals/slots, etc.)
func (h *CppHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitCppFrameworkEdges(src, em, ctx)
}

// ProcessClosures traverses function/method bodies to emit closure capture nodes and edges
func (h *CppHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var functionBodies *functions.FunctionBodyIndex
	if hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey); ok && hc != nil {
		functionBodies = hc.functionBodies
	}
	if functionBodies == nil {
		functionBodies = buildCppFunctionBodies(em.Root, em.Result)
	}
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		entry, found := functionBodies.ByID[n.ID]
		if found && entry.Body != nil {
			h.emitCppClosureNodes(n.ID, entry.Body, src, em)
		}
	}
}
