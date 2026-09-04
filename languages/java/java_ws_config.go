package java

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

var javaEnvRe = regexp.MustCompile(`System\.getenv\s*\(\s*"([^"]+)"`)

func (h *JavaHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := buildFuncRanges(em.Result)
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range javaEnvRe.FindAllStringSubmatch(text, -1) {
		key := m[1]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := findEnclosingFunc(funcRanges, line)
		if callerID == "" {
			continue
		}
		contractID := graphrelations.BuildContractID("env", "read", key)
		node := &basetypes.Node{
			Kind:     basetypes.KindConfigKey,
			Name:     key,
			FilePath: em.FilePath, Language: basetypes.LanguageJava,
			StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaSource:     "env",
				basetypes.MetaKey:        key,
				basetypes.MetaContractID: contractID,
			},
		}
		em.PrepareNode(node)
		if _, ok := seen[node.ID]; ok {
			continue
		}
		seen[node.ID] = struct{}{}
		em.Result.AddNode(em.PrepareNode(node))
		edge := &basetypes.Edge{
			From: callerID, To: node.ID, Kind: basetypes.EdgeReadsConfig,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}
