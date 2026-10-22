package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// tsPubSubMethods maps known message operations to graph roles.
var tsPubSubMethods = map[string]string{
	"publish": basetypes.PubSubRolePublish, "subscribe": basetypes.PubSubRoleSubscribe,
	"emit": basetypes.PubSubRolePublish, "on": basetypes.PubSubRoleSubscribe,
	"send": basetypes.PubSubRolePublish, "produce": basetypes.PubSubRolePublish,
	"consume": basetypes.PubSubRoleSubscribe, "pub": basetypes.PubSubRolePublish,
	"sub": basetypes.PubSubRoleSubscribe, "push": basetypes.PubSubRolePublish,
}

// ProcessPubSub emits only calls with a known receiver and static topic.
func (h *TSHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	hc, _ := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	seen := make(map[string]bool)
	for _, call := range index.Nodes("call_expression") {
		method, receiver := tsPubSubCallParts(call, src)
		role := tsPubSubMethods[method]
		transport, known := tsPubSubTransport(receiver)
		if role == "" || !known {
			continue
		}
		args := call.ChildByFieldName("arguments")
		if args == nil || args.NamedChildCount() == 0 {
			continue
		}
		topic := tsWSStaticPath(args.NamedChild(0), src)
		ownerID := tsCallOwner(hc, em.Result, call)
		if topic == "" || ownerID == "" {
			continue
		}
		line := int(call.StartPoint().Row) + 1
		topicID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: transport + ":" + topic, Ecosys: "pubsub", IsResolved: true})
		if !seen[topicID] {
			seen[topicID] = true
			contractID := graphrelations.BuildTopicContractID(transport, "", topic)
			em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
				ID: topicID, Kind: basetypes.KindEvent, Name: topic,
				FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, Ecosys: "pubsub",
				StartLine: line, EndLine: line,
				Meta: map[string]any{
					basetypes.MetaEventKind: basetypes.EventKindPubSub, basetypes.MetaTopic: topic,
					basetypes.MetaTransport: transport, basetypes.MetaRole: basetypes.PubSubRoleUnknown,
					basetypes.MetaContractID: contractID,
				},
			}))
		}
		edgeKind := basetypes.EdgeEmits
		if role == basetypes.PubSubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: ownerID, To: basetypes.ToNodeFromID(topicID), Kind: edgeKind,
			SourceNode: call, SourceFile: em.FilePath, Line: line, Origin: basetypes.OriginASTResolved,
			Meta: map[string]any{basetypes.MetaTransport: transport, basetypes.MetaRole: role, basetypes.MetaMethod: method},
		}))
	}
}

// tsPubSubCallParts returns the called member and receiver text.
func tsPubSubCallParts(call *sitter.Node, src []byte) (string, string) {
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Type() != "member_expression" {
		return "", ""
	}
	property := fn.ChildByFieldName("property")
	object := fn.ChildByFieldName("object")
	if property == nil || object == nil {
		return "", ""
	}
	return property.Content(src), object.Content(src)
}

// tsPubSubTransport accepts a known queue or event emitter receiver.
func tsPubSubTransport(receiver string) (string, bool) {
	receiver = strings.ToLower(strings.TrimSpace(receiver))
	for _, segment := range strings.Split(receiver, ".") {
		switch segment {
		case "redis", "kafka", "nats", "mqtt":
			return segment, true
		case "amqp", "rabbit":
			return "rabbitmq", true
		case "pubsub", "eventemitter", "ee", "emitter":
			return "unknown", true
		}
	}
	return "", false
}
