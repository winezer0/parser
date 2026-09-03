package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

var pyWSRe = regexp.MustCompile(`(?:websocket|WebSocket|ws_connect|websocket_connect)\s*\(\s*['"]([^'"]+)['"]`)
var pyFastAPIWebSocketRe = regexp.MustCompile(`(?ms)@([A-Za-z_]\w*)\.websocket\s*\(\s*['"]([^'"]+)['"]\s*\)\s*(?:async\s+)?def\s+([A-Za-z_]\w*)`)
var pyFastAPIWebSocketDecoratorRe = regexp.MustCompile(`@[A-Za-z_]\w*\.websocket\s*\(`)
var pyEnvRe = regexp.MustCompile(`os\.(?:getenv|environ(?:\.get|\[))\s*\(\s*['"]([^'"]+)['"]`)

func (h *PyHandler) ProcessWebSocket(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRangeIndex := ctx.GetFuncRangeIndex()
	text := string(src)
	seen := make(map[string]struct{})
	for _, match := range pyFastAPIWebSocketRe.FindAllStringSubmatchIndex(text, -1) {
		if len(match) != 8 {
			continue
		}
		path := text[match[4]:match[5]]
		handler := text[match[6]:match[7]]
		line := langutils.LineAt(src, match[0])
		callerID := funcRangeIndex.FindEnclosingFunc(line)
		if callerID == "" {
			callerID = em.FileID
		}
		contractID := graphrelations.BuildContractID("ws", "", path)
		wsNode := &basetypes.Node{Kind: basetypes.KindEvent, Name: path, FilePath: em.FilePath,
			Language: basetypes.LanguagePython, StartLine: line, EndLine: line, Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindWebSocket, basetypes.MetaPath: path,
				basetypes.MetaContractID: contractID, basetypes.MetaFramework: basetypes.FrameworkFastAPI,
				basetypes.MetaRouteHandlers: []string{handler}, basetypes.MetaRouterSymbol: matchString(text, match, 1),
				basetypes.MetaRouterFrameworkProof:  "fastapi_websocket_decorator",
				basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
			}}
		em.PrepareNode(wsNode)
		if _, ok := seen[wsNode.ID]; ok {
			continue
		}
		seen[wsNode.ID] = struct{}{}
		em.Result.AddNode(em.PrepareNode(wsNode))
		edgeKind := basetypes.EdgeEmits
		if callerID == em.FileID {
			edgeKind = basetypes.EdgeDefines
		}
		em.Result.AddEdge(em.PrepareEdge(&basetypes.Edge{From: callerID, To: wsNode.ID, Kind: edgeKind,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTResolved}))
	}
	for _, match := range pyWSRe.FindAllStringSubmatchIndex(text, -1) {
		if len(match) != 4 {
			continue
		}
		if pyFastAPIWebSocketDecoratorRe.MatchString(linePrefix(text, match[0])) {
			continue
		}
		path := text[match[2]:match[3]]
		line := langutils.LineAt(src, match[0])
		callerID := funcRangeIndex.FindEnclosingFunc(line)
		if callerID == "" {
			continue
		}
		contractID := graphrelations.BuildContractID("ws", "", path)
		wsNode := &basetypes.Node{
			Kind:     basetypes.KindEvent,
			Name:     path,
			FilePath: em.FilePath,
			Language: basetypes.LanguagePython,
			QualName: "route::ws",
			Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindWebSocket,
				basetypes.MetaPath:       path,
				basetypes.MetaContractID: contractID,
			},
		}
		em.PrepareNode(wsNode)
		if _, ok := seen[wsNode.ID]; ok {
			continue
		}
		seen[wsNode.ID] = struct{}{}
		em.Result.AddNode(em.PrepareNode(wsNode))
		edge := &basetypes.Edge{
			From: callerID, To: wsNode.ID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func linePrefix(source string, offset int) string {
	if offset < 0 || offset > len(source) {
		return ""
	}
	start := strings.LastIndexByte(source[:offset], '\n') + 1
	return source[start:offset]
}

func matchString(source string, indexes []int, group int) string {
	if group < 0 || 2*group+1 >= len(indexes) {
		return ""
	}
	return source[indexes[2*group]:indexes[2*group+1]]
}

func (h *PyHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRangeIndex := ctx.GetFuncRangeIndex()
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range pyEnvRe.FindAllStringSubmatch(text, -1) {
		key := m[1]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := funcRangeIndex.FindEnclosingFunc(line)
		if callerID == "" {
			continue
		}
		contractID := graphrelations.BuildContractID("env", "read", key)
		configNode := &basetypes.Node{
			Kind:     basetypes.KindConfigKey,
			Name:     key,
			FilePath: em.FilePath,
			Language: basetypes.LanguagePython,
			Meta: map[string]any{
				basetypes.MetaSource:     "env",
				basetypes.MetaKey:        key,
				basetypes.MetaContractID: contractID,
			},
		}
		em.PrepareNode(configNode)
		if _, ok := seen[configNode.ID]; ok {
			continue
		}
		seen[configNode.ID] = struct{}{}
		em.Result.AddNode(em.PrepareNode(configNode))
		edge := &basetypes.Edge{
			From: callerID, To: configNode.ID, Kind: basetypes.EdgeReadsConfig,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}
