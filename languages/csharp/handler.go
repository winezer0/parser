package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp/framework"
	csharplexical "github.com/winezer0/parser/languages/csharp/lexical"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/packages"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/csharp"
)

// csharpDeferredCall Delayed function call processing
type csharpDeferredCall struct {
	name     string
	receiver string
	line     int
	isMember bool
	node     *tsitter.Node
	argCount *basetypes.ArityRange
}

// csharpHandlerContext Fetch state shared across methods
type csharpHandlerContext struct {
	calls           []csharpDeferredCall
	events          []csharpEventDecl
	indexers        []csharpIndexerDecl
	expressions     csharpExpressionContext
	methodIndex     csharpMethodIndex
	methodInfoIndex csharpMethodInfoIndex
	functionBodies  csharpFunctionBodyIndex
}

const csharpCtxKey = "csharpHandlerContext"

// CSharpHandler C# language NodeHandler implementation
// CSharpHandler implements NodeHandler, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, FrameworkProcessor, ClosureProcessor, and CallProcessor.
type CSharpHandler struct {
	qAll *prequery.PreparedQuery
}

// NewCSharpHandler creates C# language handler and pre-compiles tree-sitter query
func NewCSharpHandler() *CSharpHandler {
	lang := csharp.GetLanguage()
	return &CSharpHandler{qAll: prequery.MustPreparedQuery(qCSharpAll, lang)}
}

// Close releases the queries owned by the C# handler.
func (h *CSharpHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language returns the language name
func (h *CSharpHandler) Language() string { return basetypes.LanguageCSharp }

// Extensions returns supported file extensions
func (h *CSharpHandler) Extensions() []string { return []string{".cs"} }

// Grammar returns the tree-sitter grammar object
func (h *CSharpHandler) Grammar() *tsitter.Language { return csharp.GetLanguage() }

// ExtractNodes extracts graph nodes and edges from C# source files
// EachMatch collects graph declarations and syntax; lexical facts select names.
func (h *CSharpHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	em.Result.LexicalSnapshot = csharplexical.Build(em.Root, src)
	if err := lexical.Prepare(em.Result); err != nil {
		panic(err)
	}
	if hasCSharpTopLevelStatements(em.Root) {
		em.SetFileMeta(basetypes.MetaTopLevelStatements, true)
	}

	seenCalls := make(map[string]bool)
	var calls []csharpDeferredCall
	var events []csharpEventDecl
	var indexers []csharpIndexerDecl

	// Pass 1: Node extraction + call acquisition
	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["ns.def"] != nil:
			h.emitNamespace(m, em)
		case m.Captures["class.def"] != nil:
			h.emitContainer(m, "class", basetypes.KindType, em, src)
		case m.Captures["iface.def"] != nil:
			h.emitContainer(m, "iface", basetypes.KindInterface, em, src)
		case m.Captures["struct.def"] != nil:
			h.emitContainer(m, "struct", basetypes.KindType, em, src)
		case m.Captures["record.def"] != nil:
			h.emitContainer(m, "record", basetypes.KindType, em, src)
		case m.Captures["enum.def"] != nil:
			h.emitContainer(m, "enum", basetypes.KindType, em, src)
		case m.Captures["method.def"] != nil:
			h.emitMethod(m, em, src)
		case m.Captures["ctor.def"] != nil:
			h.emitConstructor(m, em, src)
		case m.Captures["field.def"] != nil:
			h.emitField(m, em, src)
		case m.Captures["prop.def"] != nil:
			h.emitProperty(m, em, src)
		case m.Captures["event.def"] != nil:
			if cap := m.Captures["event.def"]; cap != nil {
				events = append(events, captureCSharpEvent(m, src))
			}
		case m.Captures["indexer.def"] != nil:
			if cap := m.Captures["indexer.def"]; cap != nil {
				indexers = append(indexers, captureCSharpIndexer(m, src))
			}
		case m.Captures["using.def"] != nil:
			h.emitUsing(m, em, src)
		case m.Captures["lvar.def"] != nil:
			h.emitLocalVariable(m, em)
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			call := buildCSharpDeferredCall(expr.Node, src)
			if call.name == "" {
				return
			}
			call.node = expr.Node
			call.line = expr.StartLine + 1
			call.argCount = arity.CountFieldArguments(expr.Node, "arguments")
			key := buildCSharpCallKey(call)
			if seenCalls[key] {
				return
			}
			seenCalls[key] = true
			calls = append(calls, call)
		}
	})

	funcRanges := buildFuncRanges(em.Result)
	methodIndex := buildCSharpMethodIndex(em.Result)
	methodInfoIndex := buildCSharpMethodInfoIndex(em.Result)
	functionBodies := buildCSharpFunctionBodyIndex(em.Root, funcRanges, em.Result, src)
	h.addNestedCallables(src, em, functionBodies)
	expressions := newCSharpExpressionContext(src, em.Result, em.Root)
	expressions.owners = functionBodies

	ctx.Set(csharpCtxKey, &csharpHandlerContext{
		calls:           calls,
		events:          events,
		indexers:        indexers,
		expressions:     expressions,
		methodIndex:     methodIndex,
		methodInfoIndex: methodInfoIndex,
		functionBodies:  functionBodies,
	})
}

// hasCSharpTopLevelStatements detects the grammar fact emitted for executable
// compilation-unit statements. It does not infer a Main method or framework
// entrypoint from the file name.
func hasCSharpTopLevelStatements(root *tsitter.Node) bool {
	if root == nil {
		return false
	}
	var walk func(*tsitter.Node) bool
	walk = func(node *tsitter.Node) bool {
		if node == nil {
			return false
		}
		if node.Type() == "global_statement" {
			return true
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

// ProcessStructuralFacts emits C# reads, writes, events, and indexers.
// ProcessStructuralFacts emits C# reads, writes, events, and indexers.
func (h *CSharpHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[csharpHandlerContext](ctx, csharpCtxKey)
	if !ok {
		return
	}
	index := ctx.GetSyntaxFacts(em.Root)
	h.emitCSharpReads(hc.expressions, em, index)
	h.emitCSharpWrites(hc.expressions, em, index)
	h.emitCSharpEvents(em, hc.events, src)
	h.emitCSharpIndexers(em, hc.indexers, src)
}

// ProcessFullValueFlow emits complex C# value propagation.
func (h *CSharpHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	var candidates map[string]bool
	if ctx != nil {
		facts, candidates = ctx.GetFlowFactBuilder(), ctx.FullValueFlowCandidates
	}
	h.emitCSDataflow(em.FilePath, src, em, csFlowFull, facts, candidates, h.csharpFunctionBodies(em, ctx, src), h.csharpMethodInfoIndex(ctx, em.Result))
}

// ProcessBaseValueFlow emits bounded C# assignments, arguments, and returns.
func (h *CSharpHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	h.emitCSDataflow(em.FilePath, src, em, csFlowBase, facts, nil, h.csharpFunctionBodies(em, ctx, src), h.csharpMethodInfoIndex(ctx, em.Result))
	materializeCSBaseFacts(facts, em)
}

// ProcessFramework emits C# framework semantic edges (AspNet/EFCore)
func (h *CSharpHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	bodies := h.csharpFunctionBodies(em, ctx, src)
	frameworkHandler := framework.Handler{
		OwnerAt:     func(node *tsitter.Node) string { return csharpOwnerIDAt(node, bodies, nil) },
		OwnerAtByte: func(offset uint32) string { return csharpOwnerIDAtByte(offset, bodies) },
		Container:   findEnclosingCSharpContainerNode,
	}
	frameworkHandler.EmitAzureRoutes(em, src)
	frameworkHandler.EmitAspNet(index, src, em)
	frameworkHandler.EmitMinimalRoutes(src, em)
	frameworkHandler.EmitEFCore(index, src, em)
}

// ProcessClosures emits captures after callable owners are established during extraction.
func (h *CSharpHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitLexicalCaptures(src, em, h.csharpFunctionBodies(em, ctx, src))
}

// csharpFunctionBodies returns the handler's one-pass body index and falls back for direct helper tests.
func (h *CSharpHandler) csharpFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx, src []byte) csharpFunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[csharpHandlerContext](ctx, csharpCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return buildCSharpFunctionBodyIndex(em.Root, buildFuncRanges(em.Result), em.Result, src)
}

// csharpMethodInfoIndex returns the P0 method metadata index for dataflow inference.
func (h *CSharpHandler) csharpMethodInfoIndex(ctx *basetypes.HandlerCtx, result *basetypes.ExtractionResult) csharpMethodInfoIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[csharpHandlerContext](ctx, csharpCtxKey); ok && hc != nil {
			return hc.methodInfoIndex
		}
	}
	return buildCSharpMethodInfoIndex(result)
}
