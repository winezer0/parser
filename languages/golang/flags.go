package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goFlagMethods flag check method name mapping
var goFlagMethods = map[string]string{
	"BoolVariation": "launchdarkly", "StringVariation": "launchdarkly",
	"IntVariation": "launchdarkly", "FloatVariation": "launchdarkly",
	"JSONVariation": "launchdarkly",
	"IsOn":          "growthbook", "Feature": "growthbook",
	"IsEnabled": "unleash",
}

// goFlagOpByMethod returns the operation type
func goFlagOpByMethod(method string) string {
	_ = method
	return "read"
}

// goFlagEvent Delayed logged flag check event
type goFlagEvent struct {
	provider string
	method   string
	name     string
	line     int
	offset   uint32
}

// detectGoFlagCheck detects function flag calls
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
	key := args.NamedChild(0)
	if key == nil || (key.Type() != "interpreted_string_literal" && key.Type() != "raw_string_literal") {
		return "", "", false
	}
	name = strings.Trim(key.Content(src), "\"`")
	if name == "" {
		return "", "", false
	}
	return provider, name, true
}

// emitGoFlagChecks emit function flags nodes and edges
func (h *GoHandler) emitGoFlagChecks(events []goFlagEvent, callerLookup func(offset uint32) string, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.offset)
		if callerID == "" {
			continue
		}
		flagID := goFlagNodeID(e.provider, e.name, em)
		if _, ok := seen[flagID]; !ok {
			seen[flagID] = struct{}{}
			em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				ID: flagID, Kind: basetypes.KindFlag, Name: e.name,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				StartLine: e.line, EndLine: e.line,
				Meta: map[string]any{basetypes.MetaProvider: e.provider, basetypes.MetaName: e.name},
			}))
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNode{ID: flagID, IsResolved: true}, Kind: basetypes.EdgeTogglesFlag,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaOp: goFlagOpByMethod(e.method), basetypes.MetaMethod: e.method},
		}))
	}
}

// goFlagNodeID returns the canonical ID of the flag node
func goFlagNodeID(provider, name string, em *tsemitter.NodeEmitter) string {
	if provider == "" {
		provider = "internal"
	}
	return em.ToNodeID(
		basetypes.ToNode{NodeKind: basetypes.KindFlag, Language: provider, Name: name, IsResolved: true},
	)
}

// ProcessFlags feature flag detection
// Implement FlagProcessor interface
func (h *GoHandler) ProcessFlags(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	bodies := goCallableBodies(em, ctx)
	h.emitGoFlagChecks(state.flagEvents,
		func(offset uint32) string { return bodies.FindEnclosingFuncAtByte(offset) }, em)
}
