package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

var tsWSRe = regexp.MustCompile(`\.(ws|websocket|upgrade)\s*\(\s*['"\x60]([^'"\x60]+)['"\x60]`)
var tsEnvRe = regexp.MustCompile(`process\.env\.(\w+)`)

func (h *TSHandler) ProcessWebSocket(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := langutils.BuildFuncRanges(em.Result)
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range tsWSRe.FindAllStringSubmatch(text, -1) {
		path := m[2]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := langutils.FindEnclosingFunc(funcRanges, line)
		if callerID == "" {
			continue
		}
		wsID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: path, QualName: "route::ws", IsResolved: false}.ToNodeID()
		if _, ok := seen[wsID]; ok {
			continue
		}
		seen[wsID] = struct{}{}
		contractID := basetypes.BuildContractID("ws", "", path)
		em.AddNodeObj(&basetypes.Node{
			ID: wsID, Kind: basetypes.KindEvent, Name: path,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			Meta: map[string]any{
				basetypes.MetaEventKind:  "websocket",
				basetypes.MetaPath:       path,
				basetypes.MetaContractID: contractID,
			},
		})
		em.AddEdgeObj(&basetypes.Edge{
			From: callerID, To: wsID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
		})
	}
}

func (h *TSHandler) ProcessConfigKeys(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := langutils.BuildFuncRanges(em.Result)
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range tsEnvRe.FindAllStringSubmatch(text, -1) {
		key := m[1]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := langutils.FindEnclosingFunc(funcRanges, line)
		if callerID == "" {
			continue
		}
		keyID := basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Language: "env", Name: key, IsResolved: true}.ToNodeID()
		if _, ok := seen[keyID]; ok {
			continue
		}
		seen[keyID] = struct{}{}
		contractID := basetypes.BuildContractID("env", "read", key)
		em.AddNodeObj(&basetypes.Node{
			ID: keyID, Kind: basetypes.KindConfigKey, Name: key,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			Meta: map[string]any{
				basetypes.MetaSource:     "env",
				basetypes.MetaKey:        key,
				basetypes.MetaContractID: contractID,
			},
		})
		em.AddEdgeObj(&basetypes.Edge{
			From: callerID, To: keyID, Kind: basetypes.EdgeReadsConfig,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
		})
	}
}
