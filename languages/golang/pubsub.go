package golang

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/functions"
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
	node   *sitter.Node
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
		line: int(callExpr.StartPoint().Row) + 1, node: callExpr,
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
	if args.NamedChildCount() == 0 {
		return ""
	}
	argument := args.NamedChild(0)
	if argument == nil || argument.Type() != "interpreted_string_literal" && argument.Type() != "raw_string_literal" {
		return ""
	}
	topic, err := strconv.Unquote(argument.Content(src))
	if err != nil {
		return ""
	}
	return topic
}

// emitGoPubsubEvents emits pub/sub event nodes and edges
func (h *GoHandler) emitGoPubsubEvents(events []pubsubEvent, owners *functions.FunctionBodyIndex, em *tsemitter.NodeEmitter) {
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := goConfigOwner(e.node, owners, em.Result)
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
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindEvent, Name: e.topic, QualName: transport + "." + e.topic,
			FilePath: em.FilePath, Language: basetypes.LanguageGo,
			StartLine: e.line, EndLine: e.line, Meta: meta,
		})
		if _, ok := seen[node.ID]; !ok {
			seen[node.ID] = struct{}{}
			em.Result.AddNode(node)
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == pubsubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		col := basetypes.SourceColumnFromTreeSitterColumn(e.node.StartPoint().Column)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNodeFromID(node.ID), Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, SourceCol: col, SourceNode: e.node, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaMethod: e.method, basetypes.MetaRole: e.role, basetypes.MetaTransport: transport},
		}))
	}
}

// ProcessPubSub message queue event detection
// Implement the PubSubProcessor interface
func (h *GoHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	owners, _ := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	h.emitGoPubsubEvents(state.pubsubEvents, owners, em)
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
