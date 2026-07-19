package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/rust"
)

// rustHandlerContext 璺ㄦ柟娉曞叡浜殑鎻愬彇鐘舵€?
type rustHandlerContext struct {
	tenv           typeEnv
	aliases        rustAliasMap
	calls          []rustDeferredCall
	reads          []rustDeferredRead
	writes         []rustDeferredWrite
	tracingMatches []tracingMatch
	indexReads     []rustDeferredRead
	indexWrites    []rustDeferredWrite
}

const rustCtxKey = "rustHandlerContext"

// RustHandler Rust 璇█ NodeHandler 瀹炵幇
// 瀹炵幇 NodeHandler + DataflowProcessor + ClosureProcessor + CallProcessor + RouteProcessor + FrameworkProcessor
type RustHandler struct {
	qAll *prequery.PreparedQuery
}

// NewRustHandler 鍒涘缓 Rust 璇█ handler锛岄缂栬瘧 tree-sitter 鏌ヨ
func NewRustHandler() *RustHandler {
	lang := rust.GetLanguage()
	return &RustHandler{qAll: prequery.MustPreparedQuery(qRustAll, lang)}
}

// Language 杩斿洖璇█鍚嶇О
func (h *RustHandler) Language() string { return basetypes.LanguageRust }

// Extensions 杩斿洖鏀寔鐨勬枃浠舵墿灞曞悕
func (h *RustHandler) Extensions() []string { return []string{".rs"} }

// Grammar 杩斿洖 tree-sitter 璇硶瀵硅薄
func (h *RustHandler) Grammar() *tsitter.Language { return rust.GetLanguage() }

// ExtractNodes 浠?Rust 婧愭枃浠朵腑鎻愬彇鍥捐妭鐐瑰拰杈?
// 鎺ユ敹 Pipeline 棰勫垱寤虹殑 emitter 鍜?context锛岃嚜琛屾帶鍒?EachMatch 璋冨害娴佺▼
func (h *RustHandler) ExtractNodes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	// TODO 鍚庣画浠?Cargo.toml 鎻愬彇 crate 鍚嶆浛浠ｆ枃浠惰矾寰勬帹瀵?
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, em.Root, src)

	hc := newRustHandlerContext()
	h.collectRustMatches(src, em, hc)

	// 鍚庡鐞嗭細浠庡凡鍙戝皠鐨勫瓧娈佃妭鐐硅仛鍚?Shape 鍒扮被鍨嬭妭鐐?
	h.buildRustShapes(em)

	ctx.Set(rustCtxKey, hc)
}

func newRustHandlerContext() *rustHandlerContext {
	return &rustHandlerContext{
		tenv:    make(typeEnv),
		aliases: make(rustAliasMap),
	}
}

func (h *RustHandler) collectRustMatches(src []byte, em *basetypes.NodeEmitter, hc *rustHandlerContext) {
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

func (h *RustHandler) handleRustNodeMatch(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) bool {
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

func (h *RustHandler) handleRustImportOrTypeMatch(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, hc *rustHandlerContext) bool {
	switch {
	case m.Captures["use.def"] != nil:
		h.emitUse(m, em, src, hc.aliases)
	case m.Captures["lvar.def"] != nil:
		if t, ok := m.Captures["lvar.type"]; ok {
			hc.tenv[m.Captures["lvar.name"].Text] = resolveRustTypeForMembers(resolveRustTypeAlias(t.Text, hc.aliases))
		}
	default:
		return false
	}
	return true
}

func handleRustCallMatch(m prequery.QueryResult, src []byte, hc *rustHandlerContext) bool {
	switch {
	case m.Captures["callm.expr"] != nil:
		hc.calls = append(hc.calls, rustSelectorCall(m))
	case m.Captures["callp.expr"] != nil:
		hc.calls = append(hc.calls, rustPathCall(m, src))
	case m.Captures["call.expr"] != nil:
		expr := m.Captures["call.expr"]
		hc.calls = append(hc.calls, rustDeferredCall{name: m.Captures["call.name"].Text, line: expr.StartLine + 1})
	default:
		return false
	}
	return true
}

func rustSelectorCall(m prequery.QueryResult) rustDeferredCall {
	expr := m.Captures["callm.expr"]
	return rustDeferredCall{
		name:       m.Captures["callm.method"].Text,
		receiver:   m.Captures["callm.receiver"].Text,
		line:       expr.StartLine + 1,
		isSelector: true,
	}
}

func rustPathCall(m prequery.QueryResult, src []byte) rustDeferredCall {
	expr := m.Captures["callp.expr"]
	c := rustDeferredCall{name: m.Captures["callp.name"].Text, line: expr.StartLine + 1}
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
			receiver: m.Captures["read.receiver"].Text,
			field:    m.Captures["read.field"].Text,
			line:     expr.StartLine + 1,
		})
	case m.Captures["write.expr"] != nil:
		expr := m.Captures["write.expr"]
		hc.writes = append(hc.writes, rustDeferredWrite{
			receiver: m.Captures["write.receiver"].Text,
			field:    m.Captures["write.field"].Text,
			line:     expr.StartLine + 1,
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
	parentType := expr.Node.Parent().Type()
	return parentType == "call_expression" || parentType == "assignment_expression"
}

func handleRustTracingMatch(m prequery.QueryResult, src []byte, hc *rustHandlerContext) bool {
	if m.Captures["tracing.expr"] == nil {
		return false
	}
	expr := m.Captures["tracing.expr"]
	hc.tracingMatches = append(hc.tracingMatches, tracingMatch{
		macroName: m.Captures["tracing.name"].Text,
		argsNode:  m.Captures["tracing.args"].Node,
		src:       src,
		line:      expr.StartLine + 1,
	})
	return true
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
			line:     expr.StartLine + 1,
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
			line:     expr.StartLine + 1,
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

// ProcessDataflow 鍙戝皠鏁版嵁娴佽竟鍜屽欢杩熻皟鐢?璇诲啓杈?
func (h *RustHandler) ProcessDataflow(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRsDataflow(em, src)
	h.emitRustTracingEvents(em, hc.tracingMatches)
	h.emitRustDeferredReads(em, hc.tenv, hc.reads)
	h.emitRustDeferredWrites(em, hc.tenv, hc.writes)
	h.emitRustDeferredIndexReads(em, hc.tenv, hc.indexReads)
	h.emitRustDeferredIndexWrites(em, hc.tenv, hc.indexWrites)
}

// ProcessFramework 鍙戝皠 Rust 妗嗘灦璇箟杈?
// 瀹炵幇 FrameworkProcessor 鎺ュ彛锛屽湪 ProcessRoutes 瀹屾垚鍚庣敱 Pipeline 璋冨害
func (h *RustHandler) ProcessFramework(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRustChannelEvents(em, hc.calls)
}

// ProcessClosures 鍙戝皠 Rust 闂寘鑺傜偣锛坈losure_expression 鈫?KindClosure锛?
func (h *RustHandler) ProcessClosures(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := h.buildRustFuncRanges(em.Result)
	for _, fr := range funcRanges {
		body := h.findRustFuncBody(fr.id, em.Result, em.Root)
		if body == nil {
			continue
		}
		h.emitRustClosureNodes(fr.id, body, src, em)
	}
}

// findRustFuncBody 鍦ㄨ娉曟爲涓煡鎵惧嚱鏁颁綋锛屾寜鍑芥暟琛岃寖鍥寸簿纭尮閰?
func (h *RustHandler) findRustFuncBody(funcID string, result *basetypes.ExtractionResult, root *tsitter.Node) *tsitter.Node {
	if root == nil || funcID == "" {
		return nil
	}
	// 浠?result 涓煡鎵捐 funcID 瀵瑰簲鐨勫嚱鏁拌鑼冨洿
	var targetStartLine, targetEndLine int
	for _, n := range result.Nodes {
		if n.ID == funcID && (n.Kind == basetypes.KindFunction || n.Kind == basetypes.KindMethod) {
			targetStartLine = n.StartLine
			targetEndLine = n.EndLine
			break
		}
	}
	if targetStartLine == 0 {
		return nil
	}
	var found *tsitter.Node
	walkRustNodes(root, func(n *tsitter.Node) bool {
		if n.Type() != "function_item" {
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
