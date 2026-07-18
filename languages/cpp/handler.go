package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/cpp"
)

// cppHandlerContext 璺ㄦ柟娉曞叡浜殑鎻愬彇鐘舵€?
type cppHandlerContext struct {
	calls []cppDeferredCall
	nsMap cppNamespaceMap
}

const cppCtxKey = "cppHandlerContext"

// CppHandler C++ 璇█ NodeHandler 瀹炵幇
// 瀹炵幇 NodeHandler + DataflowProcessor + FrameworkProcessor + ClosureProcessor + CallProcessor
type CppHandler struct {
	qAll *prequery.PreparedQuery
}

// NewCppHandler 鍒涘缓 C++ 璇█ handler锛岄缂栬瘧 tree-sitter 鏌ヨ
func NewCppHandler() *CppHandler {
	lang := cpp.GetLanguage()
	return &CppHandler{qAll: prequery.MustPreparedQuery(qCppAll, lang)}
}

// Language 杩斿洖璇█鍚嶇О
func (h *CppHandler) Language() string { return basetypes.LanguageCpp }

// Extensions 杩斿洖鏀寔鐨勬枃浠舵墿灞曞悕
func (h *CppHandler) Extensions() []string {
	return []string{".cpp", ".cc", ".cxx", ".hpp", ".hxx"}
}

// Grammar 杩斿洖 tree-sitter 璇硶瀵硅薄
func (h *CppHandler) Grammar() *tsitter.Language { return cpp.GetLanguage() }

// ExtractNodes 浠?C++ 婧愭枃浠朵腑鎻愬彇鍥捐妭鐐瑰拰杈?
func (h *CppHandler) ExtractNodes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, em.Root, src)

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

	nsMap := buildCppNamespaceMap(em.Root, src)
	ctx.Set(cppCtxKey, &cppHandlerContext{calls: calls, nsMap: nsMap})

	// PkgName/QualName 鍚庡鐞嗗凡缁熶竴鐢?ExtractPipeline.Run() 鍦?P2 涔嬪悗鎵ц
}

// ProcessDataflow 鍙戝皠璋冪敤杈广€佽鍐欒竟銆佹暟鎹祦杈?
func (h *CppHandler) ProcessDataflow(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	h.emitCppReads(em, src, hc.nsMap)
	h.emitCppWrites(em, src, hc.nsMap)
	h.emitCppDataflow(em, src, hc.nsMap)
}

// ProcessFramework 鍙戝皠 C++ 妗嗘灦璇箟杈癸紙Qt 淇″彿/妲界瓑锛?
func (h *CppHandler) ProcessFramework(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitCppFrameworkEdges(src, em)
}

// ProcessClosures 閬嶅巻鍑芥暟/鏂规硶浣撳彂灏勯棴鍖呮崟鑾疯妭鐐逛笌杈?
func (h *CppHandler) ProcessClosures(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := cppFuncBody(n, em.Root, src)
		if body != nil {
			h.emitCppClosureNodes(n.ID, body, src, em.FilePath, em.Result)
		}
	}
}
