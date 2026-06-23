package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// pubsubMethods 发布/订阅方法名映射
var pubsubMethods = map[string]bool{
	"Publish": true, "publish": true, "PublishMsg": true, "PublishRequest": true,
	"Subscribe": true, "subscribe": true, "QueueSubscribe": true,
	"SubscribeSync": true, "ChanSubscribe": true,
	"PSubscribe": true, "psubscribe": true,
	"WriteMessages": true, "SendMessage": true, "SendMessages": true,
	"SubscribeTopics": true, "Produce": true,
}

// pubsubRole 角色常量
const (
	pubsubRolePublish   = "publish"
	pubsubRoleSubscribe = "subscribe"
)

// pubsubEvent 延迟记录的 pub/sub 事件
type pubsubEvent struct {
	method string
	topic  string
	role   string
	line   int
}

// detectGoPubsubCall 检测 pub/sub 调用
func detectGoPubsubCall(callExpr *sitter.Node, method string, src []byte) (pubsubEvent, bool) {
	if callExpr == nil {
		return pubsubEvent{}, false
	}
	if _, ok := pubsubMethods[method]; !ok {
		return pubsubEvent{}, false
	}
	topic := firstGoStringLiteralArg(callExpr, src)
	if topic == "" {
		return pubsubEvent{}, false
	}
	role := pubsubRolePublish
	if isSubscribeMethod(method) {
		role = pubsubRoleSubscribe
	}
	return pubsubEvent{
		method: method, topic: topic, role: role,
		line: int(callExpr.StartPoint().Row) + 1,
	}, true
}

// isSubscribeMethod 判断是否为订阅方法
func isSubscribeMethod(method string) bool {
	switch method {
	case "Subscribe", "subscribe", "QueueSubscribe", "SubscribeSync",
		"ChanSubscribe", "PSubscribe", "psubscribe", "SubscribeTopics":
		return true
	}
	return false
}

// firstGoStringLiteralArg 获取调用的第一个字符串字面量参数
func firstGoStringLiteralArg(callExpr *sitter.Node, src []byte) string {
	args := callExpr.ChildByFieldName("arguments")
	if args == nil {
		return ""
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() != "interpreted_string_literal" && c.Type() != "raw_string_literal" {
			continue
		}
		text := strings.Trim(c.Content(src), "\"`")
		if text == "" {
			continue
		}
		return text
	}
	return ""
}

// emitGoPubsubEvents 发射 pub/sub 事件节点和边
func emitGoPubsubEvents(events []pubsubEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		topicID := string(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: e.topic, Language: "pubsub", IsResolved: false}.ToNodeID())
		if _, ok := seen[topicID]; !ok {
			seen[topicID] = struct{}{}
			em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
				ID: basetypes.NodeString(topicID), Kind: basetypes.KindEvent, Name: e.topic,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: map[string]any{basetypes.MetaEventKind: "pubsub", basetypes.MetaTopic: e.topic, basetypes.MetaRole: e.role},
			})
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == pubsubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(callerID), To: basetypes.NodeString(topicID), Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method, basetypes.MetaRole: e.role},
		})
	}
}
