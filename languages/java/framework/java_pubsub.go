package framework

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var javaPubSubMethods = map[string]string{
	"send": basetypes.PubSubRolePublish, "publish": basetypes.PubSubRolePublish,
	"produce": basetypes.PubSubRolePublish, "subscribe": basetypes.PubSubRoleSubscribe,
	"consume": basetypes.PubSubRoleSubscribe,
}

var javaPubSubPrefixes = []string{"kafkaTemplate", "redisTemplate", "jmsTemplate", "rabbitTemplate",
	"KafkaProducer", "KafkaConsumer", "RabbitTemplate", "JmsTemplate", "natsConnection", "pulsarClient"}

type javaPubSubEvent struct {
	topic     string
	method    string
	role      string
	transport string
	line      int
	column    int
	callerID  string
}

// EmitPubSub emits topic facts using caller identities supplied by the composition root.
func EmitPubSub(src []byte, em *tsemitter.NodeEmitter, owners map[uintptr]string) {
	var events []javaPubSubEvent
	javasyntax.Walk(em.Root, func(call *sitter.Node) bool {
		if call.Type() != "method_invocation" {
			return true
		}
		object := call.ChildByFieldName("object")
		name := call.ChildByFieldName("name")
		args := call.ChildByFieldName("arguments")
		if object == nil || name == nil || args == nil || args.NamedChildCount() == 0 {
			return true
		}
		method := name.Content(src)
		role := javaPubSubMethods[method]
		if role == "" {
			return true
		}
		first := args.NamedChild(0)
		if first == nil || first.Type() != "string_literal" {
			return true
		}
		receiver := object.Content(src)
		callerID := ""
		for parent := call.Parent(); parent != nil; parent = parent.Parent() {
			if javasyntax.IsFunctionDeclaration(parent) {
				callerID = owners[parent.Id()]
				break
			}
		}
		if callerID == "" {
			return true
		}
		for _, prefix := range javaPubSubPrefixes {
			if receiver == prefix || strings.HasSuffix(receiver, "."+prefix) {
				events = append(events, javaPubSubEvent{topic: javasyntax.StringLiteralText(first, src), method: method, role: role, transport: detectJavaTransport(prefix), line: int(call.StartPoint().Row) + 1, column: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), callerID: callerID})
				break
			}
		}
		return true
	})
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		transport := graphrelations.NormalizeTopicTransport(e.transport)
		contractID := graphrelations.BuildTopicContractID(transport, "", e.topic)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindEvent, Name: e.topic, FilePath: em.FilePath,
			Language: basetypes.LanguageJava, StartLine: e.line, EndLine: e.line, StartCol: e.column,
			Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindPubSub, basetypes.MetaTopic: e.topic,
				basetypes.MetaTransport: transport, basetypes.MetaRole: basetypes.PubSubRoleUnknown,
				basetypes.MetaContractID: contractID,
			},
		})
		if _, ok := seen[node.ID]; !ok {
			seen[node.ID] = struct{}{}
			em.Result.AddNode(node)
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == basetypes.PubSubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: e.callerID, To: basetypes.ToNodeFromID(node.ID), Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaTransport: transport, basetypes.MetaRole: e.role, basetypes.MetaMethod: e.method},
		}))
	}
}

// detectJavaTransport identifies a supported topic transport.
func detectJavaTransport(text string) string {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "kafka"):
		return "kafka"
	case strings.Contains(lower, "redis"):
		return "redis"
	case strings.Contains(lower, "rabbit"):
		return "rabbitmq"
	case strings.Contains(lower, "nats"):
		return "nats"
	case strings.Contains(lower, "pulsar"):
		return "pulsar"
	}
	return "unknown"
}
