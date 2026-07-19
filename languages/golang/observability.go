package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// goLogMethods 日志方法名映射
var goLogMethods = map[string]string{
	"Debug": "log", "Info": "log", "Warn": "log", "Warning": "log",
	"Error": "log", "Fatal": "log", "Panic": "log", "Trace": "log",
}

// goObservabilityEvent 延迟记录日志调用事件
type goObservabilityEvent struct {
	method string
	name   string
	line   int
}

// detectGoLogEvent 检测日志调用事件
func detectGoLogEvent(callExpr *sitter.Node, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if _, ok := goLogMethods[method]; !ok {
		return "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return "", false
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
			return "", false
		}
		return text, true
	}
	return "", false
}

// emitGoObservabilityEvents 发射日志事件节点和 EdgeEmits 边
func (h *GoHandler) emitGoObservabilityEvents(events []goObservabilityEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		eventID := goEventNodeID(e.name, em.Context)
		if _, ok := seen[eventID]; !ok {
			seen[eventID] = struct{}{}
			node := &basetypes.Node{
				ID: eventID, Kind: basetypes.KindEvent, Name: e.name,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: map[string]any{basetypes.MetaEventKind: "log", basetypes.MetaName: e.name},
			}
			em.Result.AddPreparedNode(em.PrepareNodeObj(node))
		}
		edge := &basetypes.Edge{
			From: callerID, To: eventID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method},
		}
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
}

// goEventNodeID 返回事件节点的规范 ID
func goEventNodeID(name string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: name, Language: "log", IsResolved: false},
		pc,
	)
}

// ProcessObservability 可观测性事件检测
// 实现 ObservabilityProcessor 接口
func (h *GoHandler) ProcessObservability(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoObservabilityEvents(state.observabilityEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}
