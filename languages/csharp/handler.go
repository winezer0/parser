package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/csharp"
)

// csharpDeferredCall 延迟处理的函数调用
type csharpDeferredCall struct {
	name     string
	receiver string
	line     int
	isMember bool
	node     *tsitter.Node
	argCount *int
}

// typeEnv 类型环境
type typeEnv = map[string]string

// csharpHandlerContext 跨方法共享的提取状态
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

// CSharpHandler C# 语言 NodeHandler 实现
// 实现 NodeHandler + DataflowProcessor + FrameworkProcessor + ClosureProcessor + CallProcessor
type CSharpHandler struct {
	qAll *prequery.PreparedQuery
}

// NewCSharpHandler 创建 C# 语言 handler，预编译 tree-sitter 查询
func NewCSharpHandler() *CSharpHandler {
	lang := csharp.GetLanguage()
	return &CSharpHandler{qAll: prequery.MustPreparedQuery(qCSharpAll, lang)}
}

// Language 返回语言名称
func (h *CSharpHandler) Language() string { return basetypes.LanguageCSharp }

// Extensions 返回支持的文件扩展名
func (h *CSharpHandler) Extensions() []string { return []string{".cs"} }

// Grammar 返回 tree-sitter 语法对象
func (h *CSharpHandler) Grammar() *tsitter.Language { return csharp.GetLanguage() }

// ExtractNodes 从 C# 源文件中提取图节点和边
// 内部运行两遍 EachMatch：第一遍提取节点，第二遍推断局部变量类型
func (h *CSharpHandler) ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, root, src)

	seenCalls := make(map[string]bool)
	tenv := make(typeEnv)
	aliases := make(csharpAliasMap)
	var calls []csharpDeferredCall
	var events []csharpEventDecl
	var indexers []csharpIndexerDecl

	// 第 1 遍：节点提取 + 调用采集
	prequery.EachMatch(h.qAll, root, src, func(m prequery.QueryResult) {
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

	// 第 2 遍：局部变量类型推断
	funcRanges := buildFuncRanges(em.Result)
	methodIndex := buildCSharpMethodIndex(em.Result)
	methodInfoIndex := buildCSharpMethodInfoIndex(em.Result)
	prequery.EachMatch(h.qAll, root, src, func(m prequery.QueryResult) {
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

// ProcessDataflow 发射读写边、数据流边、事件/indexer 边
func (h *CSharpHandler) ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[csharpHandlerContext](ctx, csharpCtxKey)
	if !ok {
		return
	}
	h.emitCSDataflow(root, em.FilePath, src, em)
	h.emitCSharpReads(em.FilePath, src, root, em.Result, hc.tenv, hc.aliases)
	h.emitCSharpWrites(em.FilePath, src, root, em.Result, hc.tenv, hc.aliases)
	h.emitCSharpEvents(em.FilePath, em.Result, hc.events)
	h.emitCSharpIndexers(em.FilePath, em.Result, hc.indexers)
}

// ProcessFramework 发射 C# 框架语义边（AspNet/EFCore）
func (h *CSharpHandler) ProcessFramework(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitAspNetEdges(root, src, em.FilePath, em.Result)
	h.emitEFCoreEdges(root, src, em.FilePath, em.Result)
}

// ProcessClosures 发射 C# 闭包节点（lambda_expression → KindClosure）
func (h *CSharpHandler) ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := buildFuncRanges(em.Result)
	for _, fr := range funcRanges {
		body := findCSharpFuncBody(fr.ID, em.Result, root)
		if body == nil {
			continue
		}
		h.emitCSharpClosureNodes(fr.ID, fr.StartLine, body, src, em)
	}
}

// findCSharpFuncBody 在语法树中查找函数体，按函数行范围精确匹配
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
