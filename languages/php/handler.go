package php

import (
	"fmt"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/packages"
	phplexical "github.com/winezer0/parser/languages/php/lexical"
	sharedlexical "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/php"
)

// phpHandlerContext stores extraction state shared across methods.
type phpHandlerContext struct {
	calls          []phpDeferredCall
	propExprs      []phpDeferredPropExpr
	functionBodies *functions.FunctionBodyIndex
	closureBodies  map[string]*tsitter.Node
	expressions    *phpExpressionContext
}

const phpCtxKey = "phpHandlerContext"

// PhpHandler implements NodeHandler, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, FrameworkProcessor, ClosureProcessor, CallProcessor, and RouteProcessor.
type PhpHandler struct {
	qAll *prequery.PreparedQuery
}

// NewPhpHandler creates a new PHP handler and precompiles the tree-sitter query.
func NewPhpHandler() *PhpHandler {
	lang := php.GetLanguage()
	return &PhpHandler{qAll: prequery.MustPreparedQuery(qPhpAll, lang)}
}

// Close releases the queries owned by the PHP handler.
func (h *PhpHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language returns the language name.
func (h *PhpHandler) Language() string { return basetypes.LanguagePHP }

// Extensions returns the supported file extensions.
func (h *PhpHandler) Extensions() []string { return []string{".php"} }

// Grammar returns the tree-sitter grammar object.
func (h *PhpHandler) Grammar() *tsitter.Language { return php.GetLanguage() }

// ExtractNodes extracts nodes and edges from the PHP AST (P0).
func (h *PhpHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.Result.LexicalSnapshot = phplexical.Build(em.Root, src)
	if err := sharedlexical.Prepare(em.Result); err != nil {
		panic(err)
	}
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	var calls []phpDeferredCall
	var propExprs []phpDeferredPropExpr

	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["ns.def"] != nil:
			h.extractNamespace(m.Captures["ns.def"].Node, src, em)
		case m.Captures["class.def"] != nil:
			h.extractClassQuery(m, src, em)
		case m.Captures["iface.def"] != nil:
			h.extractInterface(m.Captures["iface.def"].Node, src, em)
		case m.Captures["trait.def"] != nil:
			h.extractTrait(m.Captures["trait.def"].Node, src, em)
		case m.Captures["enum.def"] != nil:
			h.extractEnum(m.Captures["enum.def"].Node, src, em)
		case m.Captures["func.def"] != nil:
			h.extractFunctionNode(m.Captures["func.def"].Node, src, em)
		case m.Captures["use.def"] != nil:
			h.extractUseImport(m.Captures["use.def"].Node, src, em)
		case m.Captures["require.expr"] != nil:
			h.extractRequireInclude(m.Captures["require.expr"].Node, src, em)
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			calls = append(calls, phpCaptureFunctionCall(expr.Node, src))
		case m.Captures["dcall.expr"] != nil:
			expr := m.Captures["dcall.expr"]
			calls = append(calls, phpCaptureDynamicMemberCall(expr.Node, src))
		case m.Captures["callm.expr"] != nil:
			expr := m.Captures["callm.expr"]
			calls = append(calls, phpCaptureMemberCall(expr.Node, src))
		case m.Captures["calls.expr"] != nil:
			expr := m.Captures["calls.expr"]
			if isPHPRouteRegistration(expr.Node, src, em.Result.ImportBindingFacts) {
				return
			}
			calls = append(calls, phpCaptureScopedCall(expr.Node, src))
		case m.Captures["new.expr"] != nil:
			expr := m.Captures["new.expr"]
			calls = append(calls, phpCaptureNewExpression(expr.Node, src))
		case m.Captures["prop.expr"] != nil:
			expr := m.Captures["prop.expr"]
			propExprs = append(propExprs, phpCapturePropExpr(expr.Node, src))
		}
	})

	functionBodies := phpExactFunctionBodies(em.Root, em.Result)
	closureBodies := make(map[string]*tsitter.Node)
	h.emitPhpClosureDeclarations(em.FileID, em.Root, src, em, closureBodies)
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		if entry.Body != nil {
			h.emitPhpClosureDeclarations(ownerID, entry.Body, src, em, closureBodies)
		}
	}
	expressions := newPHPExpressionContext(src, em.Result, em.Root)
	expressions.stampDeclarations(em.Root)
	if err := basetypes.CanonicalizeNodeIDs(em.Result); err != nil {
		ctx.ReportStageDiagnostic(basetypes.StageDiagnostic{
			Code: basetypes.DiagnosticExtractionFailed, Message: err.Error(), FilePath: em.FilePath,
		})
		return
	}
	functionBodies = phpExactFunctionBodies(em.Root, em.Result)
	closureBodies = phpCanonicalClosureBodies(closureBodies, em.Result)
	expressions.materializeVariables(em, closureBodies)
	ctx.Set(phpCtxKey, &phpHandlerContext{calls: calls, propExprs: propExprs, functionBodies: functionBodies, closureBodies: closureBodies, expressions: expressions})
}

func isPHPRouteRegistration(node *tsitter.Node, src []byte, imports []basetypes.ImportBindingFact) bool {
	scope, method := phpParseScopedCall(node, src)
	if scope == "" || method == "" {
		return false
	}
	if phpIsLaravelRouteScope(scope, imports) {
		_, ok := laravelRouteVerbs[method]
		return ok || method == "match"
	}
	if phpIsThinkPHPScope(scope) {
		_, ok := thinkphpRouteVerbs[method]
		return ok
	}
	return false
}

// ProcessStructuralFacts emits PHP property reads and writes.
// ProcessStructuralFacts emits PHP property reads and writes.
func (h *PhpHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[phpHandlerContext](ctx, phpCtxKey)
	if !ok {
		return
	}
	tenv := phpExpressionsForContext(ctx, em.Root, src)
	h.phpEmitFieldReads(hc.propExprs, tenv, em, hc.closureBodies)
	h.phpEmitFieldWrites(hc.propExprs, tenv, em, hc.closureBodies)
}

// ProcessFullValueFlow emits complex PHP value propagation.
func (h *PhpHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	var candidates map[string]bool
	if ctx != nil {
		facts, candidates = ctx.GetFlowFactBuilder(), ctx.FullValueFlowCandidates
	}
	h.emitPhpDataflow(phpDataflowInput{filePath: em.FilePath, src: src, em: em, mode: phpFlowFull, facts: facts, candidates: candidates, functionBodies: h.phpFunctionBodies(em, ctx), closureBodies: h.phpClosureBodies(em, ctx), ctx: ctx})
}

// ProcessBaseValueFlow emits bounded PHP assignments, arguments, and returns.
func (h *PhpHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	h.emitPhpDataflow(phpDataflowInput{filePath: em.FilePath, src: src, em: em, mode: phpFlowBase, facts: facts, functionBodies: h.phpFunctionBodies(em, ctx), closureBodies: h.phpClosureBodies(em, ctx), ctx: ctx})
	materializePhpBaseFacts(facts, em)
}

// ProcessFramework handles Symfony Doctrine entity framework semantics.
func (h *PhpHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.emitSymfonyDoctrineEntitiesWithIndex(index, src, em.FilePath, em)
}

// ProcessClosures emits capture edges for the P0 closure declarations.
func (h *PhpHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	closureBodies := h.phpClosureBodies(em, ctx)
	for _, closureID := range phpOrderedClosureIDs(closureBodies) {
		closure := closureBodies[closureID]
		h.emitPhpClosureCaptures(closureID, closure, phpExpressionsForContext(ctx, em.Root, src), em)
	}
}

func (h *PhpHandler) phpClosureBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) map[string]*tsitter.Node {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[phpHandlerContext](ctx, phpCtxKey); ok && hc != nil {
			return hc.closureBodies
		}
	}
	return nil
}

// phpFunctionBodies returns the handler's one-pass function body index.
func (h *PhpHandler) phpFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	// P0 identity normalization may replace IDs after the syntax index was built.
	return phpExactFunctionBodies(em.Root, em.Result)
}

// extractClassQuery extracts classes using query captures instead of the old walkNode approach.
func (h *PhpHandler) extractClassQuery(m prequery.QueryResult, src []byte, em *tsemitter.NodeEmitter) {
	node := m.Captures["class.def"].Node
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(fmt.Sprintf("%s:%d", name, node.StartByte()))) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: basetypes.VisibilityPublic, basetypes.MetaKind: basetypes.SubKindClass}
	nodeAuto130 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: int(node.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndLine: int(node.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto130)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto130.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: int(node.StartPoint().Row) + 1}))
	id := nodeAuto130.ID
	attrs := collectPHPAttributes(node, src)
	h.emitPHPAttributeEdges(attrs, id, em.FilePath, em.Result, em)
	h.emitPHPAttributeSemanticEdges(attrs, id, em.FilePath, em.Result, em)
	h.extractPhpExtends(node, src, em.FilePath, id, em.Result, em)
	h.extractPhpImplements(node, src, em.FilePath, id, em.Result, em)
	var methodNodes map[string]*tsitter.Node
	if body := h.findChildByType(node, "declaration_list"); body != nil {
		methodNodes = h.extractPhpMembers(body, src, em, name, id)
	}
	h.emitLaravelMiddleware(methodNodes, src, name, em)
	h.emitLaravelBindings(methodNodes, src, em.FilePath, id, em.Result, em)
}

// extractFunctionNode extracts functions using query captures instead of the old walkNode approach.
func (h *PhpHandler) extractFunctionNode(node *tsitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(fmt.Sprintf("%s:%d", name, node.StartByte()))) {
		return
	}
	startLine := int(node.StartPoint().Row) + 1
	endLine := int(node.EndPoint().Row) + 1
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndLine: endLine, EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column), TypeName: "", Meta: map[string]any{basetypes.MetaVisibility: basetypes.VisibilityPublic}, ArgCount: nil}))
	funcNode := em.Result.Nodes[len(em.Result.Nodes)-1]
	h.emitPHPFunctionShape(node, src, funcNode)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine}))
	h.emitPHPFunctionShapeSubGraph(id, node, src, em, startLine)
	h.emitPHPDocCallableTypeEdges(node, src, id, em)
}
