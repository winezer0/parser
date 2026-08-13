package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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

// emitGoFlagChecks emit function flags nodes and edges
func (h *GoHandler) emitGoFlagChecks(events []goFlagEvent, callerLookup func(line int) string, em *tsemitter.NodeEmitter) {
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
			em.Result.AddNode(em.PrepareNode(node))
		}
		edge := &basetypes.Edge{
			From: callerID, To: flagID, Kind: basetypes.EdgeTogglesFlag,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaOp: goFlagOpByMethod(e.method), basetypes.MetaMethod: e.method},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// goFlagNodeID returns the canonical ID of the flag node
func goFlagNodeID(provider, name string, pc *basetypes.ParserContext) string {
	if provider == "" {
		provider = "internal"
	}
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindFlag, Language: provider, Name: name, IsResolved: true},
		pc,
	)
}

// ProcessFlags feature flag detection
// Implement FlagProcessor interface
func (h *GoHandler) ProcessFlags(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoFlagChecks(state.flagEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}
