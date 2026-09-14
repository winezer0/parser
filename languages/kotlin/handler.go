package kotlin

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/packages"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/kotlin"
)

// ktHandlerContext Fetch state shared across methods
type ktHandlerContext struct {
	annotationSeen map[string]bool
	tenv           typeEnv
	aliases        kotlinAliasMap
	calls          []kotlinDeferredCall
	reads          []kotlinDeferredRead
	writes         []kotlinDeferredWrite
	functionBodies *functions.FunctionBodyIndex
}

const ktCtxKey = "ktHandlerContext"

// KtHandler Kotlin language NodeHandler implementation
// KtHandler implements NodeHandler, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, CallProcessor, FrameworkProcessor, and ClosureProcessor.
type KtHandler struct {
	qAll *prequery.PreparedQuery
}

// NewKtHandler creates a Kotlin language handler and precompiles tree-sitter queries
func NewKtHandler() *KtHandler {
	lang := kotlin.GetLanguage()
	return &KtHandler{qAll: prequery.MustPreparedQuery(qKotlinAll, lang)}
}

// Close releases the queries owned by the Kotlin handler.
func (h *KtHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language returns the language name
func (h *KtHandler) Language() string { return basetypes.LanguageKotlin }

// Extensions returns supported file extensions
func (h *KtHandler) Extensions() []string { return []string{".kt", ".kts"} }

// Grammar returns the tree-sitter grammar object
func (h *KtHandler) Grammar() *tsitter.Language { return kotlin.GetLanguage() }

// ExtractNodes extracts graph nodes and edges from Kotlin source files
func (h *KtHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)

	annotationSeen := make(map[string]bool)
	tenv := make(typeEnv)
	aliases := make(kotlinAliasMap)

	var calls []kotlinDeferredCall
	var reads []kotlinDeferredRead
	var writes []kotlinDeferredWrite
	hasKtorImport := hasKtorRoutingImport(em.Root, src)

	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["class.def"] != nil:
			h.emitClass(m, em, src, annotationSeen)
		case m.Captures["obj.def"] != nil:
			h.emitObject(m, em, src, annotationSeen)
		case m.Captures["method.def"] != nil:
			h.emitMethod(m, em, src, annotationSeen)
		case m.Captures["func.def"] != nil:
			h.emitFunction(m, em, src, annotationSeen)
		case m.Captures["tprop.def"] != nil:
			name := m.Captures["tprop.name"].Text
			typeName := resolveKotlinTypeName(m.Captures["tprop.type"].Text, aliases)
			if typeName != "" {
				tenv[name] = typeName
			}
		case m.Captures["prop.def"] != nil:
			h.emitProperty(m, em, src)
			name := m.Captures["prop.name"].Text
			if name != "" {
				def := m.Captures["prop.def"].Node
				for i := 0; i < int(def.NamedChildCount()); i++ {
					vd := def.NamedChild(i)
					if vd == nil || vd.Type() != "variable_declaration" {
						continue
					}
					for j := 0; j < int(vd.NamedChildCount()); j++ {
						c := vd.NamedChild(j)
						if c != nil && c.Type() == "call_expression" {
							for k := 0; k < int(c.NamedChildCount()); k++ {
								cc := c.NamedChild(k)
								if cc != nil && cc.Type() == "simple_identifier" {
									ctor := strings.TrimSpace(cc.Content(src))
									if ctor != "" {
										tenv[name] = ctor
									}
								}
							}
						}
					}
				}
			}
		case m.Captures["import.def"] != nil:
			h.emitImport(m, em, src, aliases)
		case m.Captures["callm.expr"] != nil:
			expr := m.Captures["callm.expr"]
			receiver := m.Captures["callm.receiver"].Text
			callName := m.Captures["callm.method"].Text
			dynamicKey, dynamicMechanism := kotlinDynamicCallKey(expr.Node, callName, src)
			calls = append(calls, kotlinDeferredCall{
				name:              callName,
				receiver:          receiver,
				receiverType:      kotlinReceiverTypeForCall(expr.Node, receiver, tenv, aliases, src),
				line:              expr.StartLine + 1,
				isMember:          true,
				isDynamic:         dynamicKey != "",
				dynamicKey:        dynamicKey,
				dynamicMechanism:  dynamicMechanism,
				dynamicExpression: expr.Node.Content(src),
				node:              expr.Node,
			})
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			callName := m.Captures["call.name"].Text
			if hasKtorImport && isKtorHTTPMethod(callName) {
				return
			}
			isCtor := len(callName) > 0 && unicode.IsUpper(rune(callName[0]))
			calls = append(calls, kotlinDeferredCall{
				name:          callName,
				line:          expr.StartLine + 1,
				isConstructor: isCtor,
			})
		case m.Captures["read.expr"] != nil:
			if m.Captures["callm.expr"] != nil {
				return
			}
			if isKotlinCallTargetNavigationNode(m.Captures["read.expr"].Node) {
				return
			}
			expr := m.Captures["read.expr"]
			if isKotlinAssignmentTarget(expr.Node) {
				return
			}
			reads = append(reads, kotlinDeferredRead{
				name:     m.Captures["read.field"].Text,
				receiver: m.Captures["read.receiver"].Text,
				line:     expr.StartLine + 1,
			})
		case m.Captures["write.target"] != nil:
			wt := m.Captures["write.target"]
			_, recv, field := parseKotlinNavExpr(wt.Node, src)
			if recv != "" && field != "" {
				writes = append(writes, kotlinDeferredWrite{name: field, receiver: recv, line: wt.StartLine + 1})
			}
		}
	})
	functionBodies := functions.BuildFunctionBodyIndexWithResolver(em.Root, basetypes.BuildFuncRangeIndex(em.Result), findKotlinFunctionBody, "function_declaration")

	ctx.Set(ktCtxKey, &ktHandlerContext{
		annotationSeen: annotationSeen,
		tenv:           tenv,
		aliases:        aliases,
		calls:          calls,
		reads:          reads,
		writes:         writes,
		functionBodies: functionBodies,
	})
}

// ProcessStructuralFacts emits Kotlin reads and writes.
func (h *KtHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[ktHandlerContext](ctx, ktCtxKey)
	if !ok {
		return
	}
	navWrites, navReadsFromWalk := findKotlinAssignmentTargets(em.Root, src, 1000)
	hc.writes = append(hc.writes, navWrites...)
	hc.reads = append(hc.reads, navReadsFromWalk...)
	if len(hc.reads) > 0 && len(hc.calls) > 0 {
		filtered := hc.reads[:0]
		for _, read := range hc.reads {
			isCallTarget := false
			for _, call := range hc.calls {
				if call.isMember && call.line == read.line && call.name == read.name {
					isCallTarget = true
					break
				}
			}
			if !isCallTarget {
				filtered = append(filtered, read)
			}
		}
		hc.reads = filtered
	}

	h.emitDeferredReads(em, hc.tenv, hc.aliases, hc.reads, hc.calls)
	h.emitDeferredWrites(em, hc.tenv, hc.aliases, hc.writes)
}

// ProcessFullValueFlow emits complex Kotlin value propagation.
func (h *KtHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	var candidates map[string]bool
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
		candidates = ctx.FullValueFlowCandidates
	}
	h.emitKotlinDataflow(em, src, ktFlowFull, facts, candidates, h.kotlinFunctionBodies(em, ctx))
}

// ProcessBaseValueFlow emits bounded Kotlin assignments, arguments, and returns.
func (h *KtHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	h.emitKotlinDataflow(em, src, ktFlowBase, facts, nil, h.kotlinFunctionBodies(em, ctx))
	materializeKotlinBaseFacts(facts, em)
}

// ProcessClosures emit Kotlin Lambda closure nodes and capture edges
func (h *KtHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitKotlinLambdaCaptures(em, src, h.kotlinFunctionBodies(em, ctx))
}

// kotlinFunctionBodies returns the handler's one-pass function body index.
func (h *KtHandler) kotlinFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[ktHandlerContext](ctx, ktCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return functions.BuildFunctionBodyIndexWithResolver(em.Root, basetypes.BuildFuncRangeIndex(em.Result), findKotlinFunctionBody, "function_declaration")
}

// ProcessFramework emits Kotlin framework semantic edges (Spring/Ktor)
func (h *KtHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitSpringEdges(src, em, ctx)
	h.emitKtorEdges(src, em, ctx)
}
