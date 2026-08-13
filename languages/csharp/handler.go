package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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
	argCount *int
}

// typeEnv type environment
type typeEnv = map[string]string

// csharpHandlerContext Fetch state shared across methods
type csharpHandlerContext struct {
	calls           []csharpDeferredCall
	events          []csharpEventDecl
	indexers        []csharpIndexerDecl
	tenv            typeEnv
	aliases         csharpAliasMap
	methodIndex     csharpMethodIndex
	methodInfoIndex csharpMethodInfoIndex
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

// Language returns the language name
func (h *CSharpHandler) Language() string { return basetypes.LanguageCSharp }

// Extensions returns supported file extensions
func (h *CSharpHandler) Extensions() []string { return []string{".cs"} }

// Grammar returns the tree-sitter grammar object
func (h *CSharpHandler) Grammar() *tsitter.Language { return csharp.GetLanguage() }

// ExtractNodes extracts graph nodes and edges from C# source files
// EachMatch is run internally twice: the first pass extracts nodes, and the second pass infers local variable types.
func (h *CSharpHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, em.Root, src)

	seenCalls := make(map[string]bool)
	tenv := make(typeEnv)
	aliases := make(csharpAliasMap)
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
			h.emitUsing(m, em, src, aliases)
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
			call.argCount = langutils.CountFieldNamedChildren(expr.Node, "arguments")
			key := buildCSharpCallKey(call)
			if seenCalls[key] {
				return
			}
			seenCalls[key] = true
			calls = append(calls, call)
		}
	})

	// Pass 2: Local variable type inference
	funcRanges := buildFuncRanges(em.Result)
	methodIndex := buildCSharpMethodIndex(em.Result)
	methodInfoIndex := buildCSharpMethodInfoIndex(em.Result)
	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		if m.Captures["lvar.def"] == nil {
			return
		}
		callerID := findEnclosingFunc(funcRanges, m.Captures["lvar.def"].StartLine+1)
		if callerID == "" {
			return
		}
		if name, inferredType := inferCSharpLocalType(m.Captures["lvar.def"].Node, src, callerID, em.Result, tenv, methodInfoIndex, aliases); name != "" && inferredType != "" {
			tenv[name] = inferredType
		}
	})

	// Post-processing: Aggregate Shapes from emitted field nodes to type nodes
	h.buildCSharpShapes(em)

	ctx.Set(csharpCtxKey, &csharpHandlerContext{
		calls:           calls,
		events:          events,
		indexers:        indexers,
		tenv:            tenv,
		aliases:         aliases,
		methodIndex:     methodIndex,
		methodInfoIndex: methodInfoIndex,
	})
}

// ProcessStructuralFacts emits C# reads, writes, events, and indexers.
// ProcessStructuralFacts emits C# reads, writes, events, and indexers.
func (h *CSharpHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[csharpHandlerContext](ctx, csharpCtxKey)
	if !ok {
		return
	}
	h.emitCSharpReads(em.FilePath, src, em.Result, hc.tenv, hc.aliases, em)
	h.emitCSharpWrites(em.FilePath, src, em.Result, hc.tenv, hc.aliases, em)
	h.emitCSharpEvents(em, hc.events)
	h.emitCSharpIndexers(em, hc.indexers)
}

// ProcessFullValueFlow emits complex C# value propagation.
func (h *CSharpHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactCache
	var candidates map[string]bool
	if ctx != nil {
		facts, candidates = ctx.Facts, ctx.FullValueFlowCandidates
	}
	h.emitCSDataflow(em.FilePath, src, em, csFlowFull, facts, candidates)
}

// ProcessBaseValueFlow emits bounded C# assignments, arguments, and returns.
func (h *CSharpHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.Facts != nil {
		ctx.Facts.BeginCollection()
	}
	var facts *basetypes.FlowFactCache
	if ctx != nil {
		facts = ctx.Facts
	}
	h.emitCSDataflow(em.FilePath, src, em, csFlowBase, facts, nil)
	materializeCSBaseFacts(facts, em)
}

// ProcessReturnsTo emits call-result binding edges without full value propagation.
func (h *CSharpHandler) ProcessReturnsTo(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitCSDataflow(em.FilePath, src, em, csFlowReturnsTo, nil, nil)
}

// ProcessFramework emits C# framework semantic edges (AspNet/EFCore)
func (h *CSharpHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitAspNetEdges(em, src)
	h.emitEFCoreEdges(em.Root, src, em.FilePath, em.Result)
}

// ProcessClosures emits C# closure nodes (lambda_expression → KindClosure)
func (h *CSharpHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := buildFuncRanges(em.Result)
	for _, fr := range funcRanges {
		body := findCSharpFuncBody(fr.ID, em.Result, em.Root)
		if body == nil {
			continue
		}
		h.emitCSharpClosureNodes(fr.ID, fr.StartLine, body, src, em)
	}
}

// findCSharpFuncBody searches the function body in the syntax tree and matches it exactly according to the function line range.
func findCSharpFuncBody(funcID string, result *basetypes.ExtractionResult, root *tsitter.Node) *tsitter.Node {
	if root == nil || funcID == "" {
		return nil
	}
	var targetStartLine, targetEndLine int
	for _, n := range result.Nodes {
		if n.ID == funcID && (n.Kind == basetypes.KindMethod || n.Kind == basetypes.KindFunction) {
			targetStartLine = n.StartLine
			targetEndLine = n.EndLine
			break
		}
	}
	if targetStartLine == 0 {
		return nil
	}
	var found *tsitter.Node
	walkCSharpNodes(root, func(n *tsitter.Node) bool {
		if n.Type() != "method_declaration" && n.Type() != "constructor_declaration" {
			return true
		}
		nodeStart := int(n.StartPoint().Row) + 1
		nodeEnd := int(n.EndPoint().Row) + 1
		if nodeStart != targetStartLine || nodeEnd != targetEndLine {
			return true
		}
		body := n.ChildByFieldName("body")
		if body != nil {
			found = body
			return false
		}
		return true
	})
	return found
}
