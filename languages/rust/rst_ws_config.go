package rust

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

var rsEnvRe = regexp.MustCompile(`(?:std::env::var|env::var)\s*\(\s*"([^"]+)"`)

func (h *RustHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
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
		keyID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: "env", Name: key, IsResolved: true}, em.Context)
		if _, ok := seen[keyID]; ok {
			continue
		}
		seen[keyID] = struct{}{}
		contractID := graphrelations.BuildContractID("env", "read", key)
		node := em.Node(tsemitter.NodeSpec{
			ID: keyID, Kind: basetypes.KindConfigKey, Name: key,
			FilePath: em.FilePath, Language: basetypes.LanguageRust, Ecosys: "env",
			StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaSource:     "env",
				basetypes.MetaKey:        key,
				basetypes.MetaContractID: contractID,
			},
		})
		em.Result.AddNode(em.PrepareNode(node))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNode{ID: keyID, IsResolved: true},
			Kind: basetypes.EdgeReadsConfig, Line: line, Origin: basetypes.OriginASTInferred,
		}))
	}
}
