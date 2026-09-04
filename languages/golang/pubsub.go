package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// pubsubMethods publish/subscribe method name mapping
var pubsubMethods = map[string]bool{
	"Publish": true, "publish": true, "PublishMsg": true, "PublishRequest": true,
	"Subscribe": true, "subscribe": true, "QueueSubscribe": true,
	"SubscribeSync": true, "ChanSubscribe": true,
	"PSubscribe": true, "psubscribe": true,
	"WriteMessages": true, "SendMessage": true, "SendMessages": true,
	"SubscribeTopics": true, "Produce": true,
}

// pubsubRole role constants
const (
	pubsubRolePublish   = basetypes.PubSubRolePublish
	pubsubRoleSubscribe = basetypes.PubSubRoleSubscribe
)

// pubsubEvent Delayed logging of pub/sub events
type pubsubEvent struct {
	method string
	topic  string
	role   string
	line   int
}

// detectGoPubsubCall detects pub/sub calls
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

// isSubscribeMethod determines whether it is a subscription method
func isSubscribeMethod(method string) bool {
	switch method {
	case "Subscribe", "subscribe", "QueueSubscribe", "SubscribeSync",
		"ChanSubscribe", "PSubscribe", "psubscribe", "SubscribeTopics":
		return true
	}
	return false
}

// firstGoStringLiteralArg gets the first string literal parameter of the call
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

// emitGoPubsubEvents emits pub/sub event nodes and edges
func (h *GoHandler) emitGoPubsubEvents(events []pubsubEvent, callerLookup func(line int) string, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := callerLookup(e.line)
		if callerID == "" {
			continue
		}
		transport := graphrelations.NormalizeTopicTransport(detectPubSubTransport(e.method))
		meta := map[string]any{
			basetypes.MetaEventKind: basetypes.EventKindPubSub,
			basetypes.MetaTopic:     e.topic,
			basetypes.MetaRole:      basetypes.PubSubRoleUnknown,
			basetypes.MetaTransport: transport,
		}
		contractID := graphrelations.BuildTopicContractID(transport, "", e.topic)
		meta[basetypes.MetaContractID] = contractID
		node := &basetypes.Node{
			Kind:     basetypes.KindEvent,
			Name:     e.topic,
			FilePath: em.FilePath, Language: basetypes.LanguageGo,
			StartLine: e.line, EndLine: e.line,
			Meta: meta,
		}
		em.PrepareNode(node)
		if _, ok := seen[node.ID]; !ok {
			seen[node.ID] = struct{}{}
			em.Result.AddNode(em.PrepareNode(node))
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == pubsubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		edge := &basetypes.Edge{
			From: callerID, To: node.ID, Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method, basetypes.MetaRole: e.role, basetypes.MetaTransport: transport},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// ProcessPubSub message queue event detection
// Implement the PubSubProcessor interface
func (h *GoHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	funcRangeIndex := ctx.GetFuncRangeIndex()
	h.emitGoPubsubEvents(state.pubsubEvents,
		func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
}

// detectPubSubTransport infers message middleware type from method name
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
	return "unknown"
}
