package java

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

var javaEnvRe = regexp.MustCompile(`System\.getenv\s*\(\s*"([^"]+)"`)

func (h *JavaHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	functionBodies := h.javaFunctionBodies(em, ctx)
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range javaEnvRe.FindAllStringSubmatchIndex(text, -1) {
		key := text[m[2]:m[3]]
		line := srcutils.LineAt(src, m[0])
		callerID := javaOwnerIDAtByte(uint32(m[0]), functionBodies)
		if callerID == "" {
			continue
		}
		contractID := graphrelations.BuildContractID("env", "read", key)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindConfigKey, Name: key, Language: basetypes.LanguageJava,
			StartLine: line, EndLine: line, Meta: map[string]any{
				basetypes.MetaSource:     "env",
				basetypes.MetaKey:        key,
				basetypes.MetaContractID: contractID,
			},
		})
		if _, ok := seen[node.ID]; ok {
			continue
		}
		seen[node.ID] = struct{}{}
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeReadsConfig,
			Line: line, Origin: basetypes.OriginASTInferred,
		}))
	}
}
