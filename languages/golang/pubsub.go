package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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
func (h *GoHandler) emitGoPubsubEvents(events []pubsubEvent, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		topicID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: e.topic, Language: "pubsub", IsResolved: false}.ToNodeID()
		if _, ok := seen[topicID]; !ok {
			seen[topicID] = struct{}{}
			meta := map[string]any{
				basetypes.MetaEventKind: "pubsub",
				basetypes.MetaTopic:     e.topic,
				basetypes.MetaRole:      e.role,
				basetypes.MetaMethod:    e.method,
				basetypes.MetaTransport: detectPubSubTransport(e.method),
			}
			contractID := basetypes.BuildContractID("topic", e.method, e.topic)
			meta[basetypes.MetaContractID] = contractID
			node := &basetypes.Node{
				ID: topicID, Kind: basetypes.KindEvent, Name: e.topic,
				FilePath: em.FilePath, Language: basetypes.LanguageGo,
				Meta: meta,
			}
			em.AddNodeObj(node)
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == pubsubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		edge := &basetypes.Edge{
			From: callerID, To: topicID, Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method, basetypes.MetaRole: e.role},
		}
		em.AddEdgeObj(edge)
	}
}

// ProcessPubSub 消息队列事件检测
// 实现 PubSubProcessor 接口
func (h *GoHandler) ProcessPubSub(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoPubsubEvents(state.pubsubEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}

// detectPubSubTransport 从方法名推断消息中间件类型
func detectPubSubTransport(method string) string {
	switch method {
	case "Publish", "Subscribe", "QueueSubscribe", "SubscribeSync", "ChanSubscribe":
		return "nats"
	case "PublishMsg", "PublishRequest":
		return "nats"
	case "WriteMessages", "SendMessage", "SendMessages":
		return "kafka"
	case "Produce":
		return "kafka"
	case "PSubscribe", "psubscribe":
		return "redis"
	case "SubscribeTopics":
		return "rabbitmq"
	}
	return "pubsub"
}
