package golang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// transportWebSocket WebSocket transport identifier
const transportWebSocket = "websocket"

// goWebSocketMethods WebSocket method name collection
var goWebSocketMethods = map[string]bool{
	"HandleWebSocket": true, "WebSocketHandler": true, "Upgrade": true,
}

// goWSUpgradeRe matches server-side WebSocket upgrade calls
var goWSUpgradeRe = regexp.MustCompile(`\.Upgrade\s*\(|\.UpgradeHTTP\s*\(|websocket\.Accept\s*\(`)

// detectGoWebSocket detects WebSocket upgrade handler
func detectGoWebSocket(callExpr *sitter.Node, receiver, method string, src []byte) (string, bool) {
	if callExpr == nil {
		return "", false
	}
	if !goWebSocketMethods[method] {
		return "", false
	}
	args := callExpr.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() == 0 {
		return "", false
	}
	firstArg := args.NamedChild(0)
	if firstArg == nil {
		return "", false
	}
	if firstArg.Type() != "interpreted_string_literal" && firstArg.Type() != "raw_string_literal" {
		return "", false
	}
	path := strings.Trim(firstArg.Content(src), "\"`")
	if path == "" {
		return "", false
	}
	return path, true
}

// emitGoWebSocketEvents emits WebSocket event nodes
func (h *GoHandler) emitGoWebSocketEvents(events []goGinEvent, callerLookup func(offset uint32) string, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.offset)
		if callerID == "" {
			continue
		}
		contractID := graphrelations.BuildContractID("ws", "", e.path)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindEvent, Name: e.path,
			FilePath: em.FilePath, Language: basetypes.LanguageGo,
			StartLine: e.line, EndLine: e.line,
			Meta: map[string]any{
				basetypes.MetaRole:       basetypes.ContractRoleProvider,
				basetypes.MetaEventKind:  basetypes.EventKindWebSocket,
				basetypes.MetaPath:       e.path,
				basetypes.MetaContractID: contractID,
			},
		})
		if _, ok := seen[node.ID]; !ok {
			seen[node.ID] = struct{}{}
			em.Result.AddNode(node)
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: node.IdentityTarget(), Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method, basetypes.MetaFramework: basetypes.FrameworkWebSocket},
		}))
	}
}

// ProcessWebSocket WebSocket event detection + upgrade edge scanning
// Implement the WebSocketProcessor interface
func (h *GoHandler) ProcessWebSocket(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	bodies := goCallableBodies(em, ctx)
	h.emitGoWebSocketEvents(state.wsEvents,
		func(offset uint32) string { return bodies.FindEnclosingFuncAtByte(offset) }, em)
	h.emitGoWebSocketEdges(src, em, ctx)
}

// emitGoWebSocketEdges scan source code mark WebSocket upgrade processor
func (h *GoHandler) emitGoWebSocketEdges(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	s := string(src)
	if !strings.Contains(s, "websocket") && !strings.Contains(s, "gobwas/ws") {
		return
	}
	locs := goWSUpgradeRe.FindAllStringIndex(s, -1)
	if len(locs) == 0 {
		return
	}
	bodies := goCallableBodies(em, ctx)
	seenNode := map[string]bool{}
	for _, m := range locs {
		line := srcutils.LineAt(src, m[0])
		callerID := bodies.FindEnclosingFuncAtByte(uint32(m[0]))
		if callerID == "" {
			continue
		}
		caller := em.Result.NodeByID(callerID)
		if caller == nil {
			continue
		}
		topic := caller.Name
		nodeID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: topic, Ecosys: "pubsub", QualName: transportWebSocket, IsResolved: true})
		if !seenNode[nodeID] {
			seenNode[nodeID] = true
			em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				ID: nodeID, Kind: basetypes.KindEvent, Name: topic,
				FilePath: em.FilePath, Language: basetypes.LanguageGo, Ecosys: "pubsub",
				StartLine: line, EndLine: line,
				Meta: map[string]any{basetypes.MetaEventKind: basetypes.EventKindPubSub, basetypes.MetaTransport: transportWebSocket, basetypes.MetaName: topic},
			}))
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNode{ID: nodeID, IsResolved: true}, Kind: basetypes.EdgeListensOn,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: "upgrade", basetypes.MetaTransport: transportWebSocket},
		}))
	}
}
