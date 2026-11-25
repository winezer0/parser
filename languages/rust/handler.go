package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/packages"
	rustlexical "github.com/winezer0/parser/languages/rust/lexical"
	sharedlexical "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/rust"
)

// rustHandlerContext Shared extraction state across methods
type rustHandlerContext struct {
	expressions    rustExpressionContext
	calls          []rustDeferredCall
	reads          []rustDeferredRead
	writes         []rustDeferredWrite
	tracingMatches []tracingMatch
	indexReads     []rustDeferredRead
	indexWrites    []rustDeferredWrite
	hasAxumImport  bool
	functionBodies *functions.FunctionBodyIndex
}

const rustCtxKey = "rustHandlerContext"

// RustHandler Rust language NodeHandler implementation
type RustHandler struct {
	qAll *prequery.PreparedQuery
}

// NewRustHandler Creates a Rust language handler, precompiles tree-sitter queries
func NewRustHandler() *RustHandler {
	lang := rust.GetLanguage()
	return &RustHandler{qAll: prequery.MustPreparedQuery(qRustAll, lang)}
}

// Close releases the queries owned by the Rust handler.
func (h *RustHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language Returns the language name
func (h *RustHandler) Language() string { return basetypes.LanguageRust }

// Extensions Returns the supported file extensions
func (h *RustHandler) Extensions() []string { return []string{".rs"} }

// Grammar Returns the tree-sitter grammar object
func (h *RustHandler) Grammar() *tsitter.Language { return rust.GetLanguage() }

// ExtractNodes Extracts graph nodes and edges from Rust source files
// Receives the pre-created emitter and context from Pipeline, controls the EachMatch dispatch flow
func (h *RustHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	// TODO In the future, derive crate name from Cargo.toml instead of file path inference
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	em.Result.LexicalSnapshot = rustlexical.Build(em.Root, src)
	if err := sharedlexical.Prepare(em.Result); err != nil {
		panic(err)
	}

	hc := newRustHandlerContext()
	hc.hasAxumImport = strings.Contains(string(src), "use axum")
	h.collectRustMatches(src, em, hc)

	hc.functionBodies = rustCallableBodies(em, src)
	hc.expressions = newRustExpressionContext(src, em.Result, em.Root)
	hc.expressions.stampDeclarations(em.Root)

	ctx.Set(rustCtxKey, hc)
}

func newRustHandlerContext() *rustHandlerContext {
	return &rustHandlerContext{}
}

func (h *RustHandler) collectRustMatches(src []byte, em *tsemitter.NodeEmitter, hc *rustHandlerContext) {
	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		if h.handleRustNodeMatch(m, em, src) {
			return
		}
		if h.handleRustImportOrTypeMatch(m, em, src, hc) {
			return
		}
		if handleRustCallMatch(m, src, hc) {
			return
		}
		if handleRustReadWriteMatch(m, hc) {
			return
		}
		if handleRustTracingMatch(m, src, hc) {
			return
		}
		handleRustIndexMatch(m, src, hc)
	})
}

func (h *RustHandler) handleRustNodeMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) bool {
	switch {
	case m.Captures["func.def"] != nil:
		h.emitFunction(m, em, src)
	case m.Captures["struct.def"] != nil:
		h.emitStruct(m, em, src)
	case m.Captures["enum.def"] != nil:
		h.emitEnum(m, em, src)
	case m.Captures["trait.def"] != nil:
		h.emitTrait(m, em, src)
	case m.Captures["impl.def"] != nil:
		h.emitImpl(m, em, src)
	case m.Captures["variant.def"] != nil:
		h.emitVariant(m, em, src)
	case m.Captures["field.def"] != nil:
		h.emitField(m, em, src)
	case m.Captures["const.def"] != nil:
		h.emitNamed(m, "const", em, src)
	case m.Captures["static.def"] != nil:
		h.emitNamed(m, "static", em, src)
	default:
		return false
	}
	return true
}

func (h *RustHandler) handleRustImportOrTypeMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, hc *rustHandlerContext) bool {
	switch {
	case m.Captures["use.def"] != nil:
		h.emitUse(m, em, src)
	case m.Captures["mod.def"] != nil:
		h.emitExternalModule(m, em)
	case m.Captures["lvar.def"] != nil:
	default:
		return false
	}
	return true
}

func handleRustCallMatch(m prequery.QueryResult, src []byte, hc *rustHandlerContext) bool {
	if hc.hasAxumImport && isAxumRouteRegistrationCall(m, src) {
		return true
	}
	switch {
	case m.Captures["callg.expr"] != nil:
		hc.calls = append(hc.calls, rustCallFromNode(m.Captures["callg.expr"].Node, src))
	case m.Captures["callm.expr"] != nil:
		call := rustSelectorCall(m)
		hc.calls = append(hc.calls, call)
	case m.Captures["callp.expr"] != nil:
		hc.calls = append(hc.calls, rustPathCall(m, src))
	case m.Captures["call.expr"] != nil:
		expr := m.Captures["call.expr"]
		hc.calls = append(hc.calls, rustDeferredCall{name: m.Captures["call.name"].Text, line: basetypes.SourceLineFromZeroBased(expr.StartLine), node: expr.Node})
	default:
		return false
	}
	return true
}

func isAxumRouteRegistrationCall(m prequery.QueryResult, src []byte) bool {
	if m.Captures["callm.expr"] != nil {
		return m.Captures["callm.method"].Text == "route" || m.Captures["callm.method"].Text == "route_with"
	}
	if m.Captures["callp.expr"] == nil {
		return false
	}
	function := m.Captures["callp.expr"].Node.ChildByFieldName("function")
	if function == nil {
		return false
	}
	path := function.Content(src)
	return path == "Router::new" || strings.HasPrefix(path, "axum::routing::")
}

func rustSelectorCall(m prequery.QueryResult) rustDeferredCall {
	expr := m.Captures["callm.expr"]
	return rustDeferredCall{
		name:       m.Captures["callm.method"].Text,
		receiver:   m.Captures["callm.receiver"].Text,
		line:       basetypes.SourceLineFromZeroBased(expr.StartLine),
		isSelector: true,
		node:       expr.Node,
	}
}

func rustPathCall(m prequery.QueryResult, src []byte) rustDeferredCall {
	expr := m.Captures["callp.expr"]
	c := rustDeferredCall{name: m.Captures["callp.name"].Text, line: basetypes.SourceLineFromZeroBased(expr.StartLine), node: expr.Node}
	if expr.Node != nil {
		if fn := expr.Node.ChildByFieldName("function"); fn != nil {
			c.path = fn.Content(src)
		}
	}
	return c
}

func handleRustReadWriteMatch(m prequery.QueryResult, hc *rustHandlerContext) bool {
	switch {
	case m.Captures["read.expr"] != nil:
		if rustShouldSkipRead(m) {
			return true
		}
		expr := m.Captures["read.expr"]
		hc.reads = append(hc.reads, rustDeferredRead{
			node:     m.Captures["read.receiver"].Node,
			receiver: m.Captures["read.receiver"].Text,
			field:    m.Captures["read.field"].Text,
			line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
			col:      expr.StartCol,
		})
	case m.Captures["write.expr"] != nil:
		expr := m.Captures["write.expr"]
		hc.writes = append(hc.writes, rustDeferredWrite{
			node:     m.Captures["write.receiver"].Node,
			receiver: m.Captures["write.receiver"].Text,
			field:    m.Captures["write.field"].Text,
			line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
			col:      expr.StartCol,
		})
	default:
		return false
	}
	return true
}

func rustShouldSkipRead(m prequery.QueryResult) bool {
	expr := m.Captures["read.expr"]
	if expr.Node == nil || expr.Node.Parent() == nil {
		return false
	}
	parent := expr.Node.Parent()
	if parent.Type() == "call_expression" {
		return true
	}
	if parent.Type() != "assignment_expression" {
		return false
	}
	left := parent.ChildByFieldName("left")
	return left != nil && left.Equal(expr.Node)
}

func handleRustTracingMatch(m prequery.QueryResult, src []byte, hc *rustHandlerContext) bool {
	if m.Captures["tracing.expr"] == nil {
		return false
	}
	expr := m.Captures["tracing.expr"]
	macroName := m.Captures["tracing.name"].Text
	if isRustConsoleMacro(macroName) {
		hc.calls = append(hc.calls, rustDeferredCall{name: macroName, line: basetypes.SourceLineFromZeroBased(expr.StartLine), isConsole: true, node: expr.Node})
		return true
	}
	hc.tracingMatches = append(hc.tracingMatches, tracingMatch{
		macroName: macroName,
		argsNode:  m.Captures["tracing.args"].Node,
		node:      expr.Node,
		src:       src,
		line:      basetypes.SourceLineFromZeroBased(expr.StartLine),
	})
	return true
}

func isRustConsoleMacro(name string) bool {
	switch name {
	case "print", "println", "eprint", "eprintln":
		return true
	default:
		return false
	}
}

func handleRustIndexMatch(m prequery.QueryResult, src []byte, hc *rustHandlerContext) bool {
	switch {
	case m.Captures["index.expr"] != nil:
		return handleRustIndexRead(m, src, hc)
	case m.Captures["index_write.expr"] != nil:
		return handleRustIndexWrite(m, src, hc)
	default:
		return false
	}
}

func handleRustIndexRead(m prequery.QueryResult, src []byte, hc *rustHandlerContext) bool {
	expr := m.Captures["index.expr"]
	if expr.Node != nil && expr.Node.Parent() != nil && expr.Node.Parent().Type() == "assignment_expression" {
		return true
	}
	if valueNode, keyNode := rustIndexParts(expr.Node); valueNode != nil && keyNode != nil {
		hc.indexReads = append(hc.indexReads, rustDeferredRead{
			receiver: valueNode.Content(src),
			field:    keyNode.Content(src),
			line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
			col:      expr.StartCol,
		})
	}
	return true
}

func handleRustIndexWrite(m prequery.QueryResult, src []byte, hc *rustHandlerContext) bool {
	expr := m.Captures["index_write.expr"]
	if valueNode, keyNode := rustIndexParts(expr.Node); valueNode != nil && keyNode != nil {
		hc.indexWrites = append(hc.indexWrites, rustDeferredWrite{
			receiver: valueNode.Content(src),
			field:    keyNode.Content(src),
			line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
			col:      expr.StartCol,
		})
	}
	return true
}

func rustIndexParts(expr *tsitter.Node) (*tsitter.Node, *tsitter.Node) {
	if expr == nil || expr.NamedChildCount() < 2 {
		return nil, nil
	}
	return expr.NamedChild(0), expr.NamedChild(1)
}

// ProcessStructuralFacts emits Rust deferred reads, writes, and index facts.
// ProcessStructuralFacts emits Rust deferred reads, writes, and index facts.
func (h *RustHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRustTracingEvents(em, hc.tracingMatches)
	h.emitRustDeferredReads(em, hc)
	h.emitRustDeferredWrites(em, hc)
	h.emitRustDeferredIndexReads(em, hc.indexReads)
	h.emitRustDeferredIndexWrites(em, hc.indexWrites)
}

// ProcessFullValueFlow emits complex Rust value propagation.
func (h *RustHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	var candidates map[string]bool
	if ctx != nil {
		facts, candidates = ctx.GetFlowFactBuilder(), ctx.FullValueFlowCandidates
	}
	h.emitRsDataflow(em, src, rsFlowFull, facts, candidates, h.rustFunctionBodies(em, ctx))
}

// ProcessBaseValueFlow emits bounded Rust assignments, arguments, and returns.
func (h *RustHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	h.emitRsDataflow(em, src, rsFlowBase, facts, nil, h.rustFunctionBodies(em, ctx))
	materializeRsBaseFacts(facts, em)
}

// ProcessFramework Emits Rust framework semantic edges
// Implements FrameworkProcessor interface, dispatched by Pipeline after ProcessRoutes completes.
func (h *RustHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRustChannelEvents(em, hc.calls)
}

// ProcessClosures Emits Rust closure nodes (closure_expression -> KindClosure)
func (h *RustHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if ok {
		emitRustCaptures(hc.expressions, hc.functionBodies, em)
	}
}

// rustFunctionBodies returns the handler's one-pass function body index.
func (h *RustHandler) rustFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(em.Result), "function_item", "function_signature_item")
}
