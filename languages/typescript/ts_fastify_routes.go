// Package typescript Fastify object route detection
package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// Fastify: server.route({ method: 'GET', url: '/path', handler: fn })
// or: fastify.get("/path", fn), fastify.post("/path", fn) - already covered by Express regex

var fastifyMethodRe = regexp.MustCompile(`method\s*:\s*\[?\s*['"]?(\w+)['"]?\s*,?\s*\]?`)
var fastifyURLRe = regexp.MustCompile(`url\s*:\s*['"]([^'"]+)['"]`)
var fastifyHandlerRe = regexp.MustCompile(`handler\s*:\s*([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*)`)

// emitFastifyRoutes scans indexed call expressions for Fastify object route patterns.
func (h *TSHandler) emitFastifyRoutes(index *langutils.SyntaxNodeIndex, src []byte, em *tsemitter.NodeEmitter) {
	text := string(src)
	if !strings.Contains(text, "fastify") {
		return
	}
	seen := make(map[string]struct{})
	for _, call := range index.Nodes("call_expression") {
		object := routeObjectArgument(call, src)
		if object == nil {
			continue
		}
		objectText := object.Content(src)
		urlM := fastifyURLRe.FindStringSubmatch(objectText)
		if urlM == nil {
			continue
		}
		path := urlM[1]
		canonical, paramNames := graphrelations.NormalizeRoutePath(path)

		for _, m := range fastifyMethodRe.FindAllStringSubmatch(objectText, -1) {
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
			if handler := routeHandlerFromLine(objectText, fastifyHandlerRe); handler != "" {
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

// routeObjectArgument returns the first object literal passed to a member route call.
func routeObjectArgument(call *sitter.Node, src []byte) *sitter.Node {
	if call == nil {
		return nil
	}
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != "member_expression" {
		return nil
	}
	property := function.ChildByFieldName("property")
	if property == nil || property.Content(src) != "route" {
		return nil
	}
	arguments := call.ChildByFieldName("arguments")
	if arguments == nil {
		return nil
	}
	for index := 0; index < int(arguments.NamedChildCount()); index++ {
		argument := arguments.NamedChild(index)
		if argument != nil && argument.Type() == "object" {
			return argument
		}
	}
	return nil
}
