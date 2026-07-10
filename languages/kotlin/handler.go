package kotlin

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/kotlin"
)

// ktHandlerContext 跨方法共享的提取状态
type ktHandlerContext struct {
	annotationSeen map[string]bool
	tenv           typeEnv
	aliases        kotlinAliasMap
	calls          []kotlinDeferredCall
	reads          []kotlinDeferredRead
	writes         []kotlinDeferredWrite
}

const ktCtxKey = "ktHandlerContext"

// KtHandler Kotlin 语言 NodeHandler 实现
// 实现 NodeHandler + DataflowProcessor + CallProcessor + FrameworkProcessor + ClosureProcessor
type KtHandler struct {
	qAll *prequery.PreparedQuery
}

// NewKtHandler 创建 Kotlin 语言 handler，预编译 tree-sitter 查询
func NewKtHandler() *KtHandler {
	lang := kotlin.GetLanguage()
	return &KtHandler{qAll: prequery.MustPreparedQuery(qKotlinAll, lang)}
}

// Language 返回语言名称
func (h *KtHandler) Language() string { return basetypes.LanguageKotlin }

// Extensions 返回支持的文件扩展名
func (h *KtHandler) Extensions() []string { return []string{".kt", ".kts"} }

// Grammar 返回 tree-sitter 语法对象
func (h *KtHandler) Grammar() *tsitter.Language { return kotlin.GetLanguage() }

// ExtractNodes 从 Kotlin 源文件中提取图节点和边
func (h *KtHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, root, src)
	annotationSeen := make(map[string]bool)
	tenv := make(typeEnv)
	aliases := make(kotlinAliasMap)

	var calls []kotlinDeferredCall
	var reads []kotlinDeferredRead
	var writes []kotlinDeferredWrite

	prequery.EachMatch(h.qAll, root, src, func(m prequery.QueryResult) {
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
			calls = append(calls, kotlinDeferredCall{
				name:     m.Captures["callm.method"].Text,
				receiver: m.Captures["callm.receiver"].Text,
				line:     expr.StartLine + 1,
				isMember: true,
			})
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			callName := m.Captures["call.name"].Text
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
			expr := m.Captures["read.expr"]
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

	ctx.Set(ktCtxKey, &ktHandlerContext{
		annotationSeen: annotationSeen,
		tenv:           tenv,
		aliases:        aliases,
		calls:          calls,
		reads:          reads,
		writes:         writes,
	})
}

// ProcessDataflow 发射延迟调用边、读写边、数据流
func (h *KtHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[ktHandlerContext](ctx, ktCtxKey)
	if !ok {
		return
	}
	navWrites, navReadsFromWalk := findKotlinAssignmentTargets(root, src, 1000)
	hc.writes = append(hc.writes, navWrites...)
	hc.reads = append(hc.reads, navReadsFromWalk...)

	h.emitDeferredReads(em, hc.tenv, hc.aliases, hc.reads)
	h.emitDeferredWrites(em, hc.tenv, hc.aliases, hc.writes)
	h.emitKotlinDataflow(em, root, src)
}

// ProcessClosures 发射 Kotlin Lambda 闭包节点与捕获边
func (h *KtHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitKotlinLambdaCaptures(em, src, root)
}

// ProcessFramework 发射 Kotlin 框架语义边（Spring/Ktor）
func (h *KtHandler) ProcessFramework(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitSpringEdges(root, src, em)
	h.emitKtorEdges(root, src, em)
}
