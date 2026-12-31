package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goLogMethods log method name mapping
var goLogMethods = map[string]string{
	"Debug": "log", "Info": "log", "Warn": "log", "Warning": "log",
	"Error": "log", "Fatal": "log", "Panic": "log", "Trace": "log",
}

// goObservabilityEvent Delayed recording of log call events
type goObservabilityEvent struct {
	method string
	name   string
	line   int
	offset uint32
}

// detectGoLogEvent detects log call events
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

// emitGoObservabilityEvents emits log event nodes and EdgeEmits edges
func (h *GoHandler) emitGoObservabilityEvents(events []goObservabilityEvent, callerLookup func(offset uint32) string, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.offset)
		if callerID == "" {
			continue
		}
		eventID := goEventNodeID(e.name, em)
		if _, ok := seen[eventID]; !ok {
			seen[eventID] = struct{}{}
			em.Result.AddNode(em.Node(tsemitter.NodeSpec{
				OwnedByCurrentModule: true,
				ID:                   eventID, Kind: basetypes.KindEvent, Name: e.name,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				StartLine: e.line, EndLine: e.line,
				Meta: map[string]any{basetypes.MetaEventKind: basetypes.EventKindLog, basetypes.MetaName: e.name},
			}))
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNode{ID: eventID, IsResolved: true}, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method},
		}))
	}
}

// goEventNodeID returns the canonical ID of the event node
func goEventNodeID(name string, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(
		basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: name, Language: "log", IsResolved: true},
	)
}

// ProcessObservability Observability event detection
// Implement the ObservabilityProcessor interface
func (h *GoHandler) ProcessObservability(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	bodies := goCallableBodies(em, ctx)
	h.emitGoObservabilityEvents(state.observabilityEvents,
		func(offset uint32) string { return bodies.FindEnclosingFuncAtByte(offset) }, em)
}
