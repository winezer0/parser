package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/php"
)

// phpHandlerContext 跨方法共享的提取状态
type phpHandlerContext struct {
	calls     []phpDeferredCall
	propExprs []phpDeferredPropExpr
}

const phpCtxKey = "phpHandlerContext"

// PhpHandler PHP 处理器，实现 NodeHandler + DataflowProcessor + FrameworkProcessor + ClosureProcessor + CallProcessor + RouteProcessor
type PhpHandler struct {
	qAll *prequery.PreparedQuery
}

// NewPhpHandler 创建新的 PHP 处理器，预编译 tree-sitter 查询
func NewPhpHandler() *PhpHandler {
	lang := php.GetLanguage()
	return &PhpHandler{qAll: prequery.MustPreparedQuery(qPhpAll, lang)}
}

// Language 返回语言名称
func (h *PhpHandler) Language() string { return basetypes.LanguagePHP }

// Extensions 返回支持的文件扩展名
func (h *PhpHandler) Extensions() []string { return []string{".php"} }

// Grammar 返回 tree-sitter 语法对象
func (h *PhpHandler) Grammar() *tsitter.Language { return php.GetLanguage() }

// ExtractNodes 从 PHP AST 中提取节点和边（P0）
func (h *PhpHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, root, src)
	var calls []phpDeferredCall
	var propExprs []phpDeferredPropExpr

	prequery.EachMatch(h.qAll, root, src, func(m prequery.QueryResult) {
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
		case m.Captures["callm.expr"] != nil:
			expr := m.Captures["callm.expr"]
			calls = append(calls, phpCaptureMemberCall(expr.Node, src))
		case m.Captures["calls.expr"] != nil:
			expr := m.Captures["calls.expr"]
			calls = append(calls, phpCaptureScopedCall(expr.Node, src))
		case m.Captures["new.expr"] != nil:
			expr := m.Captures["new.expr"]
			calls = append(calls, phpCaptureNewExpression(expr.Node, src))
		case m.Captures["prop.expr"] != nil:
			expr := m.Captures["prop.expr"]
			propExprs = append(propExprs, phpCapturePropExpr(expr.Node, src))
		}
	})

	ctx.Set(phpCtxKey, &phpHandlerContext{calls: calls, propExprs: propExprs})
}

// ProcessDataflow 发射数据流边和字段读写边（P2）
func (h *PhpHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[phpHandlerContext](ctx, phpCtxKey)
	if !ok {
		return
	}
	h.emitPhpDataflow(root, em.FilePath, src, em.Result)

	tenv := phpBuildTypeEnv(root, src)
	h.phpEmitFieldReads(em.FilePath, em.Result, hc.propExprs, tenv)
	h.phpEmitFieldWrites(em.FilePath, em.Result, hc.propExprs, tenv)
}

// ProcessFramework 处理 Symfony Doctrine 实体框架语义
func (h *PhpHandler) ProcessFramework(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitSymfonyDoctrineEntities(root, src, em.FilePath, em.Result)
}

// ProcessClosures 遍历函数/方法体发射闭包捕获节点与边
func (h *PhpHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := phpFuncBody(n, root, src)
		if body != nil {
			h.emitPhpClosureNodes(n.ID, n.StartLine, body, src, em.FilePath, em.Result)
		}
	}
}

// extractClassQuery 使用 query 捕获的结果提取类（替代旧的 walkNode 方式）
func (h *PhpHandler) extractClassQuery(m prequery.QueryResult, src []byte, em *basetypes.NodeEmitter) {
	node := m.Captures["class.def"].Node
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: "public", basetypes.MetaKind: "class"}
	id := em.AddNodeAndDefines(basetypes.KindType, name, int(node.StartPoint().Row)+1, int(node.StartPoint().Column), int(node.EndPoint().Row)+1, int(node.EndPoint().Column), "", meta, nil)
	attrs := collectPHPAttributes(node, src)
	h.emitPHPAttributeEdges(attrs, id, em.FilePath, em.Result)
	h.emitPHPAttributeSemanticEdges(attrs, id, em.FilePath, em.Result)
	h.extractPhpExtends(node, src, em.FilePath, id, em.Result)
	h.extractPhpImplements(node, src, em.FilePath, id, em.Result)
	var methodNodes map[string]*tsitter.Node
	if body := h.findChildByType(node, "declaration_list"); body != nil {
		methodNodes = h.extractPhpMembers(body, src, em, name, id)
	}
	h.emitLaravelMiddleware(methodNodes, src, em.FilePath, name, em.Result)
	h.emitLaravelBindings(methodNodes, src, em.FilePath, id, em.Result)
}

// extractFunctionNode 使用 query 捕获的结果提取函数（替代旧的 walkNode 方式）
func (h *PhpHandler) extractFunctionNode(node *tsitter.Node, src []byte, em *basetypes.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	startLine := int(node.StartPoint().Row) + 1
	endLine := int(node.EndPoint().Row) + 1
	id := em.AddNode(basetypes.KindFunction, name, startLine, int(node.StartPoint().Column), endLine, int(node.EndPoint().Column), "", nil, nil)
	funcNode := em.Result.Nodes[len(em.Result.Nodes)-1]
	h.emitPHPFunctionShape(node, src, funcNode)
	h.emitPHPDocCallableTypeEdges(node, src, em.FilePath, id, em.Result)
	em.AddDefinesEdge(id, startLine)
	h.emitPHPFunctionShapeSubGraph(id, node, src, em.FilePath, startLine, em.Result)
}
