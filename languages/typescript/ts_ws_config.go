package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *TSHandler) ProcessWebSocket(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.emitNestWebSocketRoutes(index, src, em)
	hc, _ := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	seen := make(map[string]struct{})
	for _, call := range index.Nodes("call_expression") {
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Type() != "member_expression" {
			continue
		}
		property := fn.ChildByFieldName("property")
		if property == nil {
			continue
		}
		switch property.Content(src) {
		case "ws", "websocket", "upgrade":
		default:
			continue
		}
		args := call.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() == 0 {
			continue
		}
		path := tsWSStaticPath(args.NamedChild(0), src)
		if path == "" {
			continue
		}
		line := int(call.StartPoint().Row) + 1
		callerID := tsCallOwner(hc, em.Result, call)
		if callerID == "" {
			continue
		}
		// A method name alone does not prove that this module defines the endpoint.
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindEvent, Name: path, FilePath: em.FilePath,
			QualName: "route::ws", Language: basetypes.LanguageTypeScript,
			StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), EndLine: line,
			Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindWebSocket, basetypes.MetaPath: path,
				basetypes.MetaContractID: graphrelations.BuildContractID("ws", "", path),
			},
		})
		if _, ok := seen[node.ID]; ok {
			continue
		}
		seen[node.ID] = struct{}{}
		em.Result.AddNode(node)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNodeFromID(node.ID), Kind: basetypes.EdgeEmits,
			SourceNode: call, SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTResolved,
		}))
	}
}

// tsWSStaticPath accepts only complete string or interpolation-free template literals.
func tsWSStaticPath(node *sitter.Node, src []byte) string {
	if node == nil || (node.Type() != "string" && node.Type() != "template_string") {
		return ""
	}
	if node.Type() == "string" {
		return tsStaticStringArg(node, src)
	}
	raw := node.Content(src)
	if len(raw) < 2 || (raw[0] != '\'' && raw[0] != '"' && raw[0] != '`') || raw[len(raw)-1] != raw[0] || strings.Contains(raw, "${") || strings.Contains(raw, "\\") {
		return ""
	}
	return raw[1 : len(raw)-1]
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
	gateways := nestWebSocketGateways(index, src, em.Result)
	if len(gateways) == 0 {
		return
	}
	for _, decorator := range index.Nodes("decorator") {
		if !tsNestDecoratorImported(decorator, "SubscribeMessage", "@nestjs/websockets", src, em.Result) {
			continue
		}
		line := int(decorator.StartPoint().Row) + 1
		gateway, ok := nestWebSocketGatewayForLine(gateways, line)
		if !ok {
			continue
		}
		message := tsWSStaticPath(tsNestDecoratorArgument(decorator), src)
		if message == "" {
			continue
		}
		path := joinNestWebSocketPath(gateway.namespace, message)
		contractID := graphrelations.BuildContractID("ws", "", path)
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
		em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindEvent, Name: path, FilePath: em.FilePath,
			Language: basetypes.LanguageTypeScript, StartLine: line, EndLine: line,
			Ecosys: "nestjs", Meta: meta,
		}))
	}
}

func nestWebSocketGateways(index *basetypes.SyntaxFacts, src []byte, result *basetypes.ExtractionResult) []nestWebSocketGateway {
	var gateways []nestWebSocketGateway
	for _, decorator := range index.Nodes("decorator") {
		if !tsNestDecoratorImported(decorator, "WebSocketGateway", "@nestjs/websockets", src, result) {
			continue
		}
		classNode := decorator.NextNamedSibling()
		if classNode == nil || classNode.Type() != "class_declaration" {
			continue
		}
		namespace, ok := tsNestGatewayNamespace(tsNestDecoratorArgument(decorator), src)
		if !ok {
			continue
		}
		gateways = append(gateways, nestWebSocketGateway{start: int(classNode.StartPoint().Row) + 1, end: int(classNode.EndPoint().Row) + 1, namespace: namespace})
	}
	return gateways
}

func tsNestGatewayNamespace(arg *sitter.Node, src []byte) (string, bool) {
	if arg == nil {
		return "", true
	}
	if arg.Type() != "object" {
		path := tsWSStaticPath(arg, src)
		return path, path != ""
	}
	if value := tsRouteObjectField(arg, src, "namespace"); value != nil {
		path := tsWSStaticPath(value, src)
		return path, path != ""
	}
	for i := 0; i < int(arg.NamedChildCount()); i++ {
		field := arg.NamedChild(i)
		if field == nil {
			continue
		}
		if field.Type() == "spread_element" {
			return "", false
		}
		if field.Type() == "shorthand_property_identifier" && field.Content(src) == "namespace" {
			return "", false
		}
		if field.Type() != "pair" && field.Type() != "property_name_value_pair" {
			continue
		}
		key := field.ChildByFieldName("key")
		if key != nil && (key.Type() == "computed_property_name" || strings.Trim(key.Content(src), "'\"`") == "namespace") {
			return "", false
		}
	}
	return "", true
}

func tsNestDecoratorArgument(decorator *sitter.Node) *sitter.Node {
	call := nestDecoratorCall(decorator)
	if call == nil {
		return nil
	}
	args := call.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() == 0 {
		return nil
	}
	return args.NamedChild(0)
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
	index := ctx.GetSyntaxFacts(em.Root)
	hc, _ := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	seen := make(map[string]struct{})
	for _, member := range index.Nodes("member_expression") {
		object := member.ChildByFieldName("object")
		property := member.ChildByFieldName("property")
		if object == nil || property == nil || object.Content(src) != "process.env" || property.Type() != "property_identifier" || !tsRuntimeNameVisibleAtCall(member, "process", src) {
			continue
		}
		key := property.Content(src)
		line := int(member.StartPoint().Row) + 1
		callerID := tsCallOwner(hc, em.Result, member)
		if callerID == "" {
			continue
		}
		keyID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConfigKey, Ecosys: "env", Name: key, IsResolved: true})
		contractID := graphrelations.BuildContractID("env", "read", key)
		if _, ok := seen[keyID]; !ok {
			seen[keyID] = struct{}{}
			em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
				ID: keyID, Kind: basetypes.KindConfigKey, Name: key,
				FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, Ecosys: "env",
				StartLine: line, EndLine: line,
				Meta: map[string]any{
					basetypes.MetaSource: "env", basetypes.MetaKey: key, basetypes.MetaContractID: contractID,
				},
			}))
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNodeFromID(keyID), Kind: basetypes.EdgeReadsConfig,
			SourceNode: member, SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTResolved,
		}))
	}
}
