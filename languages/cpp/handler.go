package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/cpp"
)

// cppHandlerContext 跨方法共享的提取状态
type cppHandlerContext struct {
	calls []cppDeferredCall
	nsMap cppNamespaceMap
}

const cppCtxKey = "cppHandlerContext"

// CppHandler C++ 语言 NodeHandler 实现
// 实现 NodeHandler + DataflowProcessor + FrameworkProcessor + ClosureProcessor + CallProcessor
type CppHandler struct {
	qAll *prequery.PreparedQuery
}

// NewCppHandler 创建 C++ 语言 handler，预编译 tree-sitter 查询
func NewCppHandler() *CppHandler {
	lang := cpp.GetLanguage()
	return &CppHandler{qAll: prequery.MustPreparedQuery(qCppAll, lang)}
}

// Language 返回语言名称
func (h *CppHandler) Language() string { return basetypes.LanguageCpp }

// Extensions 返回支持的文件扩展名
func (h *CppHandler) Extensions() []string {
	return []string{".cpp", ".cc", ".cxx", ".hpp", ".hxx"}
}

// Grammar 返回 tree-sitter 语法对象
func (h *CppHandler) Grammar() *tsitter.Language { return cpp.GetLanguage() }

// ExtractNodes 从 C++ 源文件中提取图节点和边
func (h *CppHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = findOutermostCppNamespace(root, src)

	var calls []cppDeferredCall

	prequery.EachMatch(h.qAll, root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["ns.def"] != nil:
			h.emitNamespace(m, em)
		case m.Captures["class.def"] != nil:
			h.emitClass(m, em, src)
		case m.Captures["struct.def"] != nil:
			h.emitStruct(m, em, src)
		case m.Captures["enum.def"] != nil:
			h.emitEnum(m, em)
		case m.Captures["func.def"] != nil:
			if h.isCppClassMethod(m, src) {
				h.emitClassMethod(m, em, src)
			} else {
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
				line:     expr.StartLine + 1,
				isMember: true,
				node:     expr.Node,
				argCount: cppCallArgCount(expr.Node),
			})
		case m.Captures["callq.expr"] != nil:
			expr := m.Captures["callq.expr"]
			calls = append(calls, cppDeferredCall{
				receiver: cppQualifiedCallReceiverText(expr.Node, src),
				name:     m.Captures["callq.method"].Text,
				line:     expr.StartLine + 1,
				isMember: true,
				node:     expr.Node,
				argCount: cppCallArgCount(expr.Node),
			})
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			calls = append(calls, cppDeferredCall{
				name:     m.Captures["call.name"].Text,
				line:     expr.StartLine + 1,
				node:     expr.Node,
				argCount: cppCallArgCount(expr.Node),
			})
		case m.Captures["new.expr"] != nil:
			expr := m.Captures["new.expr"]
			calls = append(calls, cppDeferredCall{
				name:     m.Captures["new.type"].Text,
				line:     expr.StartLine + 1,
				node:     expr.Node,
				isNew:    true,
				argCount: cppNewArgCount(expr.Node),
			})
		case m.Captures["op.def"] != nil:
			h.emitOperator(m, em, src)
		}
	})

	nsMap := buildCppNamespaceMap(root, src)
	ctx.Set(cppCtxKey, &cppHandlerContext{calls: calls, nsMap: nsMap})

	// 为直接构造的节点补充 PkgName 和 QualName（C++ 全部手动构造，不经过 em.AddNode）
	if em.PkgName != "" {
		for _, n := range em.Result.Nodes {
			if n.PkgName == "" {
				n.PkgName = em.PkgName
			}
			if n.QualName == "" {
				n.UpdateQualName(n.Name, n.Kind)
			}
		}
	}
}

// ProcessDataflow 发射调用边、读写边、数据流边
func (h *CppHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	emitCppReads(em, root, src, hc.nsMap)
	emitCppWrites(em, root, src, hc.nsMap)
	emitCppDataflow(em, root, src, hc.nsMap)
}

// ProcessFramework 发射 C++ 框架语义边（Qt 信号/槽等）
func (h *CppHandler) ProcessFramework(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	emitCppFrameworkEdges(root, src, em)
}

// ProcessClosures 遍历函数/方法体发射闭包捕获节点与边
func (h *CppHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := cppFuncBody(n, root, src)
		if body != nil {
			emitCppClosureNodes(n.ID, n.StartLine, body, src, em.FilePath, em.Result)
		}
	}
}
