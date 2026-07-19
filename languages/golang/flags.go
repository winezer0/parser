package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// goFlagMethods 标志检查方法名映射
var goFlagMethods = map[string]string{
	"BoolVariation": "launchdarkly", "StringVariation": "launchdarkly",
	"IntVariation": "launchdarkly", "FloatVariation": "launchdarkly",
	"JSONVariation": "launchdarkly",
	"IsOn":          "growthbook", "Feature": "growthbook",
	"IsEnabled": "unleash",
}

// goFlagOpByMethod 返回操作类型
func goFlagOpByMethod(method string) string {
	_ = method
	return "read"
}

// goFlagEvent 延迟记录的标志检查事件
type goFlagEvent struct {
	provider string
	method   string
	name     string
	line     int
}

// detectGoFlagCheck 检测功能标志调用
func detectGoFlagCheck(callExpr *sitter.Node, method string, src []byte) (provider, name string, ok bool) {
	if callExpr == nil {
		return "", "", false
	}
	provider, ok = goFlagMethods[method]
	if !ok {
		return "", "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return "", "", false
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() != "interpreted_string_literal" && c.Type() != "raw_string_literal" {
			continue
		}
		text := strings.Trim(c.Content(src), "\"`")
		if text == "" {
			return "", "", false
		}
		return provider, text, true
	}
	return "", "", false
}

// emitGoFlagChecks 发射功能标志节点和边
func (h *GoHandler) emitGoFlagChecks(events []goFlagEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		flagID := goFlagNodeID(e.provider, e.name, em.Context)
		if _, ok := seen[flagID]; !ok {
			seen[flagID] = struct{}{}
			node := &basetypes.Node{
				ID: flagID, Kind: basetypes.KindFlag, Name: e.name,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: map[string]any{basetypes.MetaProvider: e.provider, basetypes.MetaName: e.name},
			}
			em.Result.AddPreparedNode(em.PrepareNodeObj(node))
		}
		edge := &basetypes.Edge{
			From: callerID, To: flagID, Kind: basetypes.EdgeTogglesFlag,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaOp: goFlagOpByMethod(e.method), basetypes.MetaMethod: e.method},
		}
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
}

// goFlagNodeID 返回标志节点的规范 ID
func goFlagNodeID(provider, name string, pc *basetypes.ParserContext) string {
	if provider == "" {
		provider = "internal"
	}
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindFlag, Language: provider, Name: name, IsResolved: true},
		pc,
	)
}

// ProcessFlags 功能标志检测
// 实现 FlagProcessor 接口
func (h *GoHandler) ProcessFlags(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoFlagChecks(state.flagEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}
