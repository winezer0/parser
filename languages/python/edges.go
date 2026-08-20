package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type pyDeferredCall struct {
	name      string
	receiver  string
	line      int
	isAttr    bool
	isDynamic bool
	key       string
	expr      *sitter.Node
	src       []byte
	argCount  *basetypes.ArityRange
}

func pyCallArgCount(callNode *sitter.Node) *basetypes.ArityRange {
	return langutils.CountFieldArguments(callNode, "arguments")
}

func (h *PyHandler) resolveCallEdges(
	calls []pyDeferredCall, em *tsemitter.NodeEmitter,
	imports map[string]string, tenv typeEnv,
) {
	filePath := em.FilePath
	result := em.Result
	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)
	for _, c := range calls {
		callerID := funcRangeIndex.FindEnclosingFunc(c.line)
		if callerID == "" {
			continue
		}
		switch {
		case c.isDynamic:
			h.resolveDynamicCall(callerID, c, filePath, result)
		case c.isAttr:
			h.resolveAttrCall(callerID, c, filePath, imports, tenv, result)
		default:
			h.resolvePlainCall(callerID, c, filePath, imports, result)
		}
	}
}

func (h *PyHandler) resolveDynamicCall(
	callerID string, c pyDeferredCall, filePath string,
	result *basetypes.ExtractionResult,
) {
	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: "*", Name: "*", ImportType: "", IsResolved: true}
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	edge.Meta = map[string]any{
		basetypes.MetaDynShape:    "subscript",
		basetypes.MetaDynKey:      c.key,
		basetypes.MetaDynReceiver: c.receiver,
	}
	result.AddEdge(edge)
}

func (h *PyHandler) resolveAttrCall(
	callerID string, c pyDeferredCall, filePath string,
	imports map[string]string, tenv typeEnv,
	result *basetypes.ExtractionResult,
) {
	if importPath, ok := lookupPyImport(c.receiver, imports); ok {
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindMethod, Name: c.name, PkgName: importPath,
			Language: basetypes.LanguagePython, IsResolved: true,
		}
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
		edge.Source = basetypes.SourceImport
		edge.Origin = basetypes.OriginASTResolved
		h.stampPyReturnUsage(edge, c.expr, c.src)
		result.AddEdge(edge)
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Name: c.name,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	if recvType, ok := tenv[c.receiver]; ok {
		edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
	}
	chainType := langutils.ResolveChainType(c.receiver, tenv, result)
	if chainType != "" {
		if edge.Meta == nil {
			edge.Meta = map[string]any{}
		}
		edge.Meta[basetypes.MetaChainType] = chainType
	}
	h.stampPyReturnUsage(edge, c.expr, c.src)
	result.AddEdge(edge)
}

func (h *PyHandler) resolvePlainCall(
	callerID string, c pyDeferredCall, filePath string,
	imports map[string]string,
	result *basetypes.ExtractionResult,
) {
	if importPath, ok := lookupPyImport(c.name, imports); ok {
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindMethod, Name: c.name, PkgName: importPath,
			Language: basetypes.LanguagePython, IsResolved: true,
		}
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
		edge.Source = basetypes.SourceImport
		edge.Origin = basetypes.OriginASTResolved
		h.stampPyReturnUsage(edge, c.expr, c.src)
		result.AddEdge(edge)
		if c.name == "Depends" {
			h.emitFastAPIDependsEdge(callerID, c, filePath, result)
		}
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: c.name,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	h.stampPyReturnUsage(edge, c.expr, c.src)
	result.AddEdge(edge)
	if c.name == "Depends" {
		h.emitFastAPIDependsEdge(callerID, c, filePath, result)
	}
}

func (h *PyHandler) emitFastAPIDependsEdge(
	callerID string, c pyDeferredCall, filePath string,
	result *basetypes.ExtractionResult,
) {
	if c.expr == nil {
		return
	}
	arg := pyFirstIdentifierArg(c.expr, c.src)
	if arg == "" {
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: arg,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	toNode.ArgCount = c.argCount
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, filePath, c.line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	edge.Vias = []string{basetypes.ViaFastAPIDepends}
	result.AddEdge(edge)
}

func pyFirstIdentifierArg(callNode *sitter.Node, src []byte) string {
	if callNode == nil {
		return ""
	}
	argList := callNode.ChildByFieldName("arguments")
	if argList == nil {
		return ""
	}
	for i := 0; i < int(argList.NamedChildCount()); i++ {
		arg := argList.NamedChild(i)
		if arg == nil || arg.Type() == "keyword_argument" {
			continue
		}
		if arg.Type() == "identifier" {
			return arg.Content(src)
		}
		if arg.Type() == "attribute" {
			text := arg.Content(src)
			if idx := strings.LastIndexByte(text, '.'); idx >= 0 {
				return text[idx+1:]
			}
			return text
		}
		break
	}
	return ""
}

func (h *PyHandler) stampPyReturnUsage(edge *basetypes.Edge, callNode *sitter.Node, src []byte) {
	if edge == nil || callNode == nil {
		return
	}
	usage := langutils.ClassifyReturnUsage(callNode, src, langutils.PyReturnUsageSpec)
	langutils.StampReturnUsage(edge, usage)
}
