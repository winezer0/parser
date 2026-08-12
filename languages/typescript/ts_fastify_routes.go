// Package typescript Fastify object route detection
package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

// Fastify: server.route({ method: 'GET', url: '/path', handler: fn })
// or: fastify.get("/path", fn), fastify.post("/path", fn) - already covered by Express regex

var fastifyMethodRe = regexp.MustCompile(`method\s*:\s*\[?\s*['"]?(\w+)['"]?\s*,?\s*\]?`)
var fastifyURLRe = regexp.MustCompile(`url\s*:\s*['"]([^'"]+)['"]`)
var fastifyHandlerRe = regexp.MustCompile(`handler\s*:\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*)`)

// emitFastifyRoutes scans source code for Fastify object route patterns
func (h *TSHandler) emitFastifyRoutes(src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "fastify") {
		return
	}
	seen := make(map[string]struct{})
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.Contains(trimmed, "method") || !strings.Contains(trimmed, "url") {
			continue
		}
		urlM := fastifyURLRe.FindStringSubmatch(trimmed)
		if urlM == nil {
			continue
		}
		path := urlM[1]
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)

		for _, m := range fastifyMethodRe.FindAllStringSubmatch(trimmed, -1) {
			method := strings.ToUpper(m[1])
			if method == "ALL" {
				method = "ANY"
			}
			contractID := graphrelations.BuildContractID("http", method, canonical)
			routeKey := contractID
			if _, ok := seen[routeKey]; ok {
				continue
			}
			seen[routeKey] = struct{}{}
			meta := map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindRoute,
				basetypes.MetaPath:       canonical,
				basetypes.MetaHTTPMethod: method,
				basetypes.MetaFramework:  basetypes.FrameworkFastify,
				basetypes.MetaContractID: contractID,
			}
			if handler := routeHandlerFromLine(trimmed, fastifyHandlerRe); handler != "" {
				meta[basetypes.MetaRouteHandlers] = []string{handler}
			}
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			node := &basetypes.Node{
				ID: contractID, Kind: basetypes.KindEvent, Name: canonical,
				FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, Meta: meta,
			}
			em.Result.AddNode(em.PrepareNode(node))
		}
	}
}
