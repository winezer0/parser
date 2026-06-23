package typescript

import (
	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射延迟采集的调用边和顶层变量节点
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *TSHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if !ok {
		return
	}

	rnVars := langutils2.RNNativeModuleVars(src)
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	for _, c := range hc.calls {
		callerID := langutils2.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if c.isNew {
			toNode := langutils2.BuildSymbolToNode(c.name, basetypes.LanguageTypeScript, basetypes.KindType)
			toNode.ArgCount = c.argCount
			edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			em.Result.Edges = append(em.Result.Edges, edge)
			continue
		}
		if !c.isMember {
			toNode := langutils2.BuildSymbolToNode(c.name, basetypes.LanguageTypeScript, basetypes.KindFunction)
			toNode.ArgCount = c.argCount
			em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line))
			continue
		}
		if module := langutils2.DetectRNNativeModule(c.receiver, rnVars); module != "" {
			edge := basetypes.MakeEdge(basetypes.NodeString(callerID), basetypes.ToNode{Name: c.method, TypeName: module, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount, Meta: map[string]any{basetypes.MetaBridge: "rn"}}, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{"via": langutils2.RNNativeVia, basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.method}
			em.Result.Edges = append(em.Result.Edges, edge)
			continue
		}
		if importPath, ok := hc.imports[c.receiver]; ok {
			em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(basetypes.NodeString(callerID), basetypes.ToNode{Name: c.method, ImportPath: importPath, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}, basetypes.EdgeCalls, em.FilePath, c.line))
			continue
		}
		toNode := langutils2.BuildMemberToNode("*", c.method, basetypes.LanguageTypeScript)
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		if recvType, ok := hc.tenv[c.receiver]; ok {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		em.Result.Edges = append(em.Result.Edges, edge)
	}

	for _, v := range hc.vars {
		if hc.arrowNames[v.name] || v.defNode == nil {
			continue
		}
		parent := v.defNode.Parent()
		if parent != nil && parent.Type() == "export_statement" {
			parent = parent.Parent()
		}
		if parent == nil || parent.Type() != "program" {
			continue
		}
		if !em.TryAdd(em.DupeKey(v.name)) {
			continue
		}
		em.AddNodeAndDefines(basetypes.KindVariable, v.name, v.startLn+1, v.endLn+1, nil, nil)
	}
}
