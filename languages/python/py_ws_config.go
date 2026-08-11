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
var pyEnvRe = regexp.MustCompile(`os\.(?:getenv|environ(?:\.get|\[))\s*\(\s*['"]([^'"]+)['"]`)

func (h *PyHandler) ProcessWebSocket(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := langutils.BuildFuncRanges(em.Result)
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range pyWSRe.FindAllStringSubmatch(text, -1) {
		path := m[1]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := langutils.FindEnclosingFunc(funcRanges, line)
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

func (h *PyHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := langutils.BuildFuncRanges(em.Result)
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range pyEnvRe.FindAllStringSubmatch(text, -1) {
		key := m[1]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := langutils.FindEnclosingFunc(funcRanges, line)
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
