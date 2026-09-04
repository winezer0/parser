package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

var tsWSRe = regexp.MustCompile(`\.(ws|websocket|upgrade)\s*\(\s*['"\x60]([^'"\x60]+)['"\x60]`)
var tsEnvRe = regexp.MustCompile(`process\.env\.(\w+)`)

func (h *TSHandler) ProcessWebSocket(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitNestWebSocketRoutes(ctx.GetSyntaxFacts(em.Root), src, em)
	funcRangeIndex := ctx.GetFuncRangeIndex()
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range tsWSRe.FindAllStringSubmatch(text, -1) {
		path := m[2]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := funcRangeIndex.FindEnclosingFunc(line)
		if callerID == "" {
			continue
		}
		node := &basetypes.Node{
			Kind:     basetypes.KindEvent,
			Name:     path,
			FilePath: em.FilePath,
			QualName: "route::ws",
			Language: basetypes.LanguageTypeScript, StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindWebSocket,
				basetypes.MetaPath:       path,
				basetypes.MetaContractID: graphrelations.BuildContractID("ws", "", path),
			},
		}
		em.PrepareNode(node)
		if _, ok := seen[node.ID]; ok {
			continue
		}
		seen[node.ID] = struct{}{}
		em.Result.AddNode(em.PrepareNode(node))
		edge := &basetypes.Edge{
			From: callerID, To: node.ID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

type nestWebSocketGateway struct {
	start     int
	end       int
	namespace string
}

// emitNestWebSocketRoutes extracts NestJS gateway message handlers.
func (h *TSHandler) emitNestWebSocketRoutes(index *basetypes.SyntaxFacts, src []byte, em *tsemitter.NodeEmitter) {
	if index == nil {
		return
	}
	gateways := nestWebSocketGateways(index, src)
	if len(gateways) == 0 {
		return
	}
	seen := make(map[string]struct{})
	for _, decorator := range index.Nodes("decorator") {
		text := decorator.Content(src)
		if !strings.HasPrefix(text, "@SubscribeMessage") {
			continue
		}
		line := int(decorator.StartPoint().Row) + 1
		gateway, ok := nestWebSocketGatewayForLine(gateways, line)
		if !ok {
			continue
		}
		message := strings.Trim(decoratorArgs(text, "SubscribeMessage"), "'\"`")
		if message == "" {
			continue
		}
		path := joinNestWebSocketPath(gateway.namespace, message)
		contractID := graphrelations.BuildContractID("ws", "", path)
		if _, exists := seen[contractID]; exists {
			continue
		}
		seen[contractID] = struct{}{}
		meta := map[string]any{
			basetypes.MetaEventKind:             basetypes.EventKindWebSocket,
			basetypes.MetaPath:                  path,
			basetypes.MetaMessage:               message,
			basetypes.MetaContractID:            contractID,
			basetypes.MetaFramework:             basetypes.FrameworkNestJS,
			basetypes.MetaRouterSymbol:          gateway.namespace,
			basetypes.MetaRouterFrameworkProof:  "nestjs_websocket_gateway",
			basetypes.MetaRouterResolutionState: basetypes.RouterResolutionResolved,
		}
		if handler := tsDecoratorHandlerName(decorator, src); handler != "" {
			meta[basetypes.MetaRouteHandlers] = []string{handler}
		}
		node := &basetypes.Node{Kind: basetypes.KindEvent, Name: path, FilePath: em.FilePath,
			Language: basetypes.LanguageTypeScript, StartLine: line, EndLine: line, Ecosys: "nestjs", Meta: meta}
		em.Result.AddNode(em.PrepareNode(node))
	}
}

func nestWebSocketGateways(index *basetypes.SyntaxFacts, src []byte) []nestWebSocketGateway {
	var gateways []nestWebSocketGateway
	for _, decorator := range index.Nodes("decorator") {
		text := decorator.Content(src)
		if !strings.HasPrefix(text, "@WebSocketGateway") {
			continue
		}
		classNode := decorator.NextNamedSibling()
		if classNode == nil || classNode.Type() != "class_declaration" {
			continue
		}
		namespace := strings.Trim(decoratorArgs(text, "WebSocketGateway"), "'\"`")
		if strings.HasPrefix(namespace, "{") {
			if match := regexp.MustCompile("namespace\\s*:\\s*['\"`]([^'\"`]+)['\"`]").FindStringSubmatch(namespace); len(match) == 2 {
				namespace = match[1]
			} else {
				namespace = ""
			}
		}
		gateways = append(gateways, nestWebSocketGateway{start: int(classNode.StartPoint().Row) + 1, end: int(classNode.EndPoint().Row) + 1, namespace: namespace})
	}
	return gateways
}

func nestWebSocketGatewayForLine(gateways []nestWebSocketGateway, line int) (nestWebSocketGateway, bool) {
	for _, gateway := range gateways {
		if line >= gateway.start && line <= gateway.end {
			return gateway, true
		}
	}
	return nestWebSocketGateway{}, false
}

func joinNestWebSocketPath(namespace, message string) string {
	parts := []string{strings.Trim(namespace, "/"), strings.Trim(message, "/")}
	var nonEmpty []string
	for _, part := range parts {
		if part != "" {
			nonEmpty = append(nonEmpty, part)
		}
	}
	return "/" + strings.Join(nonEmpty, "/")
}

func (h *TSHandler) ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRangeIndex := ctx.GetFuncRangeIndex()
	text := string(src)
	seen := make(map[string]struct{})
	for _, m := range tsEnvRe.FindAllStringSubmatch(text, -1) {
		key := m[1]
		line := langutils.LineAt(src, strings.Index(text, m[0]))
		callerID := funcRangeIndex.FindEnclosingFunc(line)
		if callerID == "" {
			continue
		}
		keyID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: "env", Name: key, IsResolved: true}, em.Context)
		if _, ok := seen[keyID]; ok {
			continue
		}
		seen[keyID] = struct{}{}
		contractID := graphrelations.BuildContractID("env", "read", key)
		node := &basetypes.Node{
			ID: keyID, Kind: basetypes.KindConfigKey, Name: key,
			FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, Ecosys: "env",
			StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaSource:     "env",
				basetypes.MetaKey:        key,
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddNode(em.PrepareNode(node))
		edge := &basetypes.Edge{
			From: callerID, To: keyID, Kind: basetypes.EdgeReadsConfig,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}
