package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射延迟采集的调用边和顶层变量节点
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *TSHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if !ok {
		return
	}

	rnVars := langutils.RNNativeModuleVars(src)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	for _, c := range hc.calls {
		callerID := langutils.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if c.isNew {
			toNode := basetypes.MakeToNodeSymbol(c.name, basetypes.LanguageTypeScript, basetypes.KindType)
			toNode.ArgCount = c.argCount
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			em.Result.AddEdge(edge)
			continue
		}
		if !c.isMember {
			toNode := basetypes.MakeToNodeSymbol(c.name, basetypes.LanguageTypeScript, basetypes.KindFunction)
			toNode.ArgCount = c.argCount
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			em.Result.AddEdge(edge)
			continue
		}
		if module := langutils.DetectRNNativeModule(c.receiver, rnVars); module != "" {
			toNode := basetypes.ToNode{Name: c.method, TypeName: module, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaVia: langutils.RNNativeVia, basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.method, basetypes.MetaBridge: "rn"}
			em.Result.AddEdge(edge)
			continue
		}
		if importPath, ok := hc.imports[c.receiver]; ok {
			toNode := basetypes.ToNode{Name: c.method,
				PkgName:    importPath,
				ImportType: basetypes.ImportTypeModule,
				Language:   basetypes.LanguageTypeScript,
				NodeKind:   basetypes.KindMethod,
				IsResolved: false,
				ArgCount:   c.argCount,
			}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			em.Result.AddEdge(edge)
			continue
		}
		toNode := basetypes.MakeToNodeMember("*", c.method, basetypes.LanguageTypeScript)
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		if recvType, ok := hc.tenv[c.receiver]; ok {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		em.Result.AddEdge(edge)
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
		em.AddNodeAndDefines(basetypes.KindVariable, v.name, v.startLn+1, 0, v.endLn+1, 0, "", nil, nil)
	}
}
