// Package typescript tRPC route detection (Provider + Consumer)
package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

// tRPC router procedures: .query(), .mutation(), .subscription()
var trpcProcRe = regexp.MustCompile(`\.(query|mutation|subscription)\s*\(\s*(?:async\s*)?\s*[({]`)
var trpcRouterRe = regexp.MustCompile(`createTRPCRouter\s*\(\s*{`)
var trpcConsumerRe = regexp.MustCompile(`trpc\.(\w+)\.(\w+)\.(useQuery|useMutation|useSubscription)\s*\(`)

// emitTRPCRoutes detects tRPC route contracts
func (h *TSHandler) emitTRPCRoutes(src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "createTRPCRouter") && !strings.Contains(text, "trpc.") {
		return
	}
	emitTRPCProviders(text, src, em)
	emitTRPCConsumers(text, src, em)
}

func emitTRPCProviders(text string, src []byte, em *tsemitter.NodeEmitter) {
	router := extractTRPCRouterName(text)
	if router == "" {
		router = "router"
	}
	seen := make(map[string]struct{})
	for _, m := range trpcProcRe.FindAllStringSubmatch(text, -1) {
		proc := m[1]
		line := lineAtByteOffset(src, strings.Index(text, m[0]))
		contractID := graphrelations.BuildContractID("trpc", "RPC", router+"."+proc)
		key := contractID
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		node := &basetypes.Node{
			ID: contractID, Kind: basetypes.KindEvent, Name: proc,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindRoute,
				basetypes.MetaPath:       router + "." + proc,
				basetypes.MetaHTTPMethod: "RPC",
				basetypes.MetaFramework:  basetypes.FrameworkTRPC,
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

func emitTRPCConsumers(text string, src []byte, em *tsemitter.NodeEmitter) {
	seen := make(map[string]struct{})
	for _, m := range trpcConsumerRe.FindAllStringSubmatch(text, -1) {
		router := m[1]
		proc := m[2]
		line := lineAtByteOffset(src, strings.Index(text, m[0]))
		contractID := graphrelations.BuildContractID("trpc", "RPC", router+"."+proc)
		key := contractID
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		node := &basetypes.Node{
			ID: contractID, Kind: basetypes.KindEvent, Name: proc,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
			StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindRoute,
				basetypes.MetaPath:       router + "." + proc,
				basetypes.MetaHTTPMethod: "RPC",
				basetypes.MetaFramework:  basetypes.FrameworkTRPC,
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

func extractTRPCRouterName(text string) string {
	m := trpcRouterRe.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	idx := strings.Index(text, "createTRPCRouter")
	if idx < 0 {
		return ""
	}
	before := text[:idx]
	// look for const/let/var routerName =
	words := strings.Fields(before)
	for i := len(words) - 1; i >= 0; i-- {
		if words[i] == "=" && i > 0 {
			return strings.TrimSpace(words[i-1])
		}
	}
	return ""
}

func lineAtByteOffset(src []byte, offset int) int {
	if offset < 0 || offset > len(src) {
		return 1
	}
	count := 1
	for i := 0; i < offset; i++ {
		if src[i] == '\n' {
			count++
		}
	}
	return count
}
