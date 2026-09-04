// Package typescript Hapi object route detection
package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
)

// Hapi: server.route({ method: 'GET', path: '/users/{id}', handler: fn })
// method can be a string or array ["GET", "POST"]

var hapiMethodRe = regexp.MustCompile(`method\s*:\s*\[?\s*['"]?(\w+)['"]?\s*,?\s*\]?`)
var hapiPathRe = regexp.MustCompile(`path\s*:\s*['"]([^'"]+)['"]`)
var hapiHandlerRe = regexp.MustCompile(`handler\s*:\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*)`)

// emitHapiRoutes scans indexed call expressions for Hapi object route patterns.
func (h *TSHandler) emitHapiRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "hapi") && !strings.Contains(text, "@hapi") {
		return
	}
	seen := make(map[string]struct{})
	for _, call := range index.Nodes("call_expression") {
		object := routeObjectArgument(call, src)
		if object == nil {
			continue
		}
		objectText := object.Content(src)
		pathM := hapiPathRe.FindStringSubmatch(objectText)
		if pathM == nil {
			continue
		}
		path := pathM[1]
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)

		for _, m := range hapiMethodRe.FindAllStringSubmatch(objectText, -1) {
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
				basetypes.MetaFramework:  basetypes.FrameworkHapi,
				basetypes.MetaContractID: contractID,
			}
			if handler := routeHandlerFromLine(objectText, hapiHandlerRe); handler != "" {
				meta[basetypes.MetaRouteHandlers] = []string{handler}
			}
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			node := &basetypes.Node{
				ID: contractID, Kind: basetypes.KindEvent, Name: canonical,
				FilePath: em.FilePath, Language: basetypes.LanguageTypeScript,
				StartLine: int(call.StartPoint().Row) + 1, EndLine: int(call.StartPoint().Row) + 1,
				Meta: meta,
			}
			em.Result.AddNode(em.PrepareNode(node))
		}
	}
}
