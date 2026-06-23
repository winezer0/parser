package golang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// transportWebSocket WebSocket 传输标识
const transportWebSocket = "websocket"

// goWebSocketMethods WebSocket 方法名集合
var goWebSocketMethods = map[string]bool{
	"HandleWebSocket": true, "WebSocketHandler": true, "Upgrade": true,
}

// goWSUpgradeRe 匹配服务端 WebSocket 升级调用
var goWSUpgradeRe = regexp.MustCompile(`\.Upgrade\s*\(|\.UpgradeHTTP\s*\(|websocket\.Accept\s*\(`)

// detectGoWebSocket 检测 WebSocket 升级处理器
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

// emitGoWebSocketEvents 发射 WebSocket 事件节点
func emitGoWebSocketEvents(events []goGinEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		wsID := string(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: e.path, QualName: "route::ws", IsResolved: false}.ToNodeID())
		if _, ok := seen[wsID]; !ok {
			seen[wsID] = struct{}{}
			em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
				ID: basetypes.NodeString(wsID), Kind: basetypes.KindEvent, Name: e.path,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: map[string]any{basetypes.MetaEventKind: "websocket", basetypes.MetaPath: e.path},
			})
		}
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(callerID), To: basetypes.NodeString(wsID), Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method, basetypes.MetaFramework: "websocket"},
		})
	}
}

// emitGoWebSocketEdges 扫描源码标记 WebSocket 升级处理器
func emitGoWebSocketEdges(src []byte, em *basetypes.NodeEmitter) {
	s := string(src)
	if !strings.Contains(s, "websocket") && !strings.Contains(s, "gobwas/ws") {
		return
	}
	locs := goWSUpgradeRe.FindAllStringIndex(s, -1)
	if len(locs) == 0 {
		return
	}
	funcRanges := langutils2.BuildFuncRanges(em.Result)
	seenNode := map[string]bool{}
	for _, m := range locs {
		line := langutils2.LineAt(src, m[0])
		callerID := langutils2.FindEnclosingFunc(funcRanges, line)
		if callerID == "" {
			continue
		}
		topic := callerID
		if i := strings.LastIndexAny(topic, ":./"); i >= 0 {
			topic = topic[i+1:]
		}
		nodeID := string(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: topic, Language: "pubsub", QualName: transportWebSocket, IsResolved: false}.ToNodeID())
		if !seenNode[nodeID] {
			seenNode[nodeID] = true
			em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
				ID: basetypes.NodeString(nodeID), Kind: basetypes.KindEvent, Name: topic,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: map[string]any{basetypes.MetaEventKind: "pubsub", basetypes.MetaTransport: transportWebSocket, basetypes.MetaName: topic},
			})
		}
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(callerID), To: basetypes.NodeString(nodeID), Kind: basetypes.EdgeListensOn,
			SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: "upgrade", basetypes.MetaTransport: transportWebSocket},
		})
	}
}
