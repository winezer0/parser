package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/rust"
)

// rustHandlerContext 跨方法共享的提取状态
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

// RustHandler Rust 语言 NodeHandler 实现
// 实现 NodeHandler + DataflowProcessor + ClosureProcessor + CallProcessor + RouteProcessor + FrameworkProcessor
type RustHandler struct {
	qAll *prequery.PreparedQuery
}

// NewRustHandler 创建 Rust 语言 handler，预编译 tree-sitter 查询
func NewRustHandler() *RustHandler {
	lang := rust.GetLanguage()
	return &RustHandler{qAll: prequery.MustPreparedQuery(qRustAll, lang)}
}

// Language 返回语言名称
func (h *RustHandler) Language() string { return basetypes.LanguageRust }

// Extensions 返回支持的文件扩展名
func (h *RustHandler) Extensions() []string { return []string{".rs"} }

// Grammar 返回 tree-sitter 语法对象
func (h *RustHandler) Grammar() *tsitter.Language { return rust.GetLanguage() }

// ExtractNodes 从 Rust 源文件中提取图节点和边
// 接收 Pipeline 预创建的 emitter 和 context，自行控制 EachMatch 调度流程
func (h *RustHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	// TODO 后续从 Cargo.toml 提取 crate 名替代文件路径推导
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, root, src)

	hc := &rustHandlerContext{
		tenv:    make(typeEnv),
		aliases: make(rustAliasMap),
	}

	prequery.EachMatch(h.qAll, root, src, func(m prequery.QueryResult) {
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
			h.emitImpl(m, root, em, src)
		case m.Captures["variant.def"] != nil:
			h.emitVariant(m, em, src)
		case m.Captures["field.def"] != nil:
			h.emitField(m, em, src)
		case m.Captures["const.def"] != nil:
			h.emitNamed(m, "const", em, src)
		case m.Captures["static.def"] != nil:
			h.emitNamed(m, "static", em, src)
		case m.Captures["use.def"] != nil:
			h.emitUse(m, em, src, hc.aliases)
		case m.Captures["lvar.def"] != nil:
			if t, ok := m.Captures["lvar.type"]; ok {
				hc.tenv[m.Captures["lvar.name"].Text] = resolveRustTypeForMembers(resolveRustTypeAlias(t.Text, hc.aliases))
			}
		case m.Captures["callm.expr"] != nil:
			expr := m.Captures["callm.expr"]
			hc.calls = append(hc.calls, rustDeferredCall{
				name:       m.Captures["callm.method"].Text,
				receiver:   m.Captures["callm.receiver"].Text,
				line:       expr.StartLine + 1,
				isSelector: true,
			})
		case m.Captures["read.expr"] != nil:
			if m.Captures["read.expr"].Node != nil && m.Captures["read.expr"].Node.Parent() != nil {
				if m.Captures["read.expr"].Node.Parent().Type() == "call_expression" || m.Captures["read.expr"].Node.Parent().Type() == "assignment_expression" {
					return
				}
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
		case m.Captures["callp.expr"] != nil:
			expr := m.Captures["callp.expr"]
			c := rustDeferredCall{
				name: m.Captures["callp.name"].Text,
				line: expr.StartLine + 1,
			}
			if expr.Node != nil {
				if fn := expr.Node.ChildByFieldName("function"); fn != nil {
					c.path = fn.Content(src)
				}
			}
			hc.calls = append(hc.calls, c)
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			hc.calls = append(hc.calls, rustDeferredCall{
				name: m.Captures["call.name"].Text,
				line: expr.StartLine + 1,
			})
		case m.Captures["tracing.expr"] != nil:
			expr := m.Captures["tracing.expr"]
			hc.tracingMatches = append(hc.tracingMatches, tracingMatch{
				macroName: m.Captures["tracing.name"].Text,
				argsNode:  m.Captures["tracing.args"].Node,
				src:       src,
				line:      expr.StartLine + 1,
			})
		case m.Captures["index.expr"] != nil:
			expr := m.Captures["index.expr"]
			if expr.Node != nil && expr.Node.Parent() != nil && expr.Node.Parent().Type() == "assignment_expression" {
				return
			}
			if expr.Node.NamedChildCount() >= 2 {
				valueNode := expr.Node.NamedChild(0)
				keyNode := expr.Node.NamedChild(1)
				if valueNode != nil && keyNode != nil {
					hc.indexReads = append(hc.indexReads, rustDeferredRead{
						receiver: valueNode.Content(src),
						field:    keyNode.Content(src),
						line:     expr.StartLine + 1,
					})
				}
			}
		case m.Captures["index_write.expr"] != nil:
			expr := m.Captures["index_write.expr"]
			if expr.Node.NamedChildCount() >= 2 {
				valueNode := expr.Node.NamedChild(0)
				keyNode := expr.Node.NamedChild(1)
				if valueNode != nil && keyNode != nil {
					hc.indexWrites = append(hc.indexWrites, rustDeferredWrite{
						receiver: valueNode.Content(src),
						field:    keyNode.Content(src),
						line:     expr.StartLine + 1,
					})
				}
			}
		}
	})

	ctx.Set(rustCtxKey, hc)
}

// ProcessDataflow 发射数据流边和延迟调用/读写边
func (h *RustHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRsDataflow(em, root, src)
	h.emitRustTracingEvents(em, hc.tracingMatches)
	h.emitRustDeferredReads(em, hc.tenv, hc.reads)
	h.emitRustDeferredWrites(em, hc.tenv, hc.writes)
	h.emitRustDeferredIndexReads(em, hc.tenv, hc.indexReads)
	h.emitRustDeferredIndexWrites(em, hc.tenv, hc.indexWrites)
}

// ProcessFramework 发射 Rust 框架语义边
// 实现 FrameworkProcessor 接口，在 ProcessRoutes 完成后由 Pipeline 调度
func (h *RustHandler) ProcessFramework(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRustChannelEvents(em, hc.calls)
}

// ProcessClosures 发射 Rust 闭包节点（closure_expression → KindClosure）
func (h *RustHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := h.buildRustFuncRanges(em.Result)
	for _, fr := range funcRanges {
		body := h.findRustFuncBody(fr.id, em.Result, root)
		if body == nil {
			continue
		}
		h.emitRustClosureNodes(fr.id, fr.startLine, body, src, em)
	}
}

// findRustFuncBody 在语法树中查找函数体，按函数行范围精确匹配
func (h *RustHandler) findRustFuncBody(funcID string, result *basetypes.ExtractionResult, root *tsitter.Node) *tsitter.Node {
	if root == nil || funcID == "" {
		return nil
	}
	// 从 result 中查找该 funcID 对应的函数行范围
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
