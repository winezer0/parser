package rust

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

var rsEnvRe = regexp.MustCompile(`(?:std::env::var|env::var)\s*\(\s*"([^"]+)"`)

func (h *RustHandler) ProcessConfigKeys(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := h.buildRustFuncRanges(em.Result)
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range rsEnvRe.FindAllStringSubmatch(text, -1) {
		key := m[1]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := findEnclosingRustFunc(funcRanges, line)
		if callerID == "" {
			continue
		}
		keyID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: "env", Name: key, IsResolved: true})
		if _, ok := seen[keyID]; ok {
			continue
		}
		seen[keyID] = struct{}{}
		contractID := basetypes.BuildContractID("env", "read", key)
		node := &basetypes.Node{
			ID: keyID, Kind: basetypes.KindConfigKey, Name: key,
			FilePath: em.FilePath, Language: basetypes.LanguageRust, Ecosys: "env",
			Meta: map[string]any{
				basetypes.MetaSource:     "env",
				basetypes.MetaKey:        key,
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddPreparedNode(em.PrepareNodeObj(node))
		edge := &basetypes.Edge{
			From: callerID, To: keyID, Kind: basetypes.EdgeReadsConfig,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
}
