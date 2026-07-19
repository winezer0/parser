// Package typescript Fastify 对象路由检测
package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// Fastify: server.route({ method: 'GET', url: '/path', handler: fn })
// 或: fastify.get('/path', fn), fastify.post('/path', fn) — 已由 Express regex 覆盖

var fastifyMethodRe = regexp.MustCompile(`method\s*:\s*\[?\s*['"]?(\w+)['"]?\s*,?\s*\]?`)
var fastifyURLRe = regexp.MustCompile(`url\s*:\s*['"]([^'"]+)['"]`)

// emitFastifyRoutes 从源码扫描 Fastify 对象路由模式
func (h *TSHandler) emitFastifyRoutes(src []byte, em *basetypes.NodeEmitter) {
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
		canonical, paramNames := basetypes.NormalizeRoutePath(path)

		for _, m := range fastifyMethodRe.FindAllStringSubmatch(trimmed, -1) {
			method := strings.ToUpper(m[1])
			if method == "ALL" {
				method = "ANY"
			}
			contractID := basetypes.BuildContractID("http", method, canonical)
			routeKey := contractID
			if _, ok := seen[routeKey]; ok {
				continue
			}
			seen[routeKey] = struct{}{}
			meta := map[string]any{
				basetypes.MetaEventKind:  "route",
				basetypes.MetaPath:       canonical,
				basetypes.MetaHTTPMethod: method,
				basetypes.MetaFramework:  "fastify",
				basetypes.MetaContractID: contractID,
			}
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			node := &basetypes.Node{
				ID: contractID, Kind: basetypes.KindEvent, Name: canonical,
				FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, Meta: meta,
			}
			em.Result.AddPreparedNode(em.PrepareNodeObj(node))
		}
	}
}
