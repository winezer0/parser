package java

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

var javaPubSubMethods = map[string]string{
	"send": basetypes.PubSubRolePublish, "publish": basetypes.PubSubRolePublish,
	"produce": basetypes.PubSubRolePublish, "subscribe": basetypes.PubSubRoleSubscribe,
	"consume": basetypes.PubSubRoleSubscribe,
}

var javaPubSubPrefixes = []string{"kafkaTemplate", "redisTemplate", "jmsTemplate", "rabbitTemplate",
	"KafkaProducer", "KafkaConsumer", "RabbitTemplate", "JmsTemplate", "natsConnection", "pulsarClient"}

var javaTopicRe = regexp.MustCompile(`"([^"]+)"`)

type javaPubSubEvent struct {
	topic  string
	method string
	role   string
	line   int
}

func (h *JavaHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := buildFuncRanges(em.Result)
	var events []javaPubSubEvent
	text := string(src)
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		for _, p := range javaPubSubPrefixes {
			if !strings.Contains(trimmed, p+".") {
				continue
			}
			for method, role := range javaPubSubMethods {
				if strings.Contains(trimmed, "."+method+"(") {
					if m := javaTopicRe.FindStringSubmatch(trimmed); m != nil {
						events = append(events, javaPubSubEvent{topic: m[1], method: method, role: role, line: srcutils.LineAt(src, strings.Index(text, trimmed))})
						break
					}
				}
			}
		}
	}
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := findEnclosingFunc(funcRanges, e.line)
		if callerID == "" {
			continue
		}
		transport := graphrelations.NormalizeTopicTransport(detectJavaTransport(text))
		contractID := graphrelations.BuildTopicContractID(transport, "", e.topic)
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindEvent, Name: e.topic, FilePath: em.FilePath,
			Language: basetypes.LanguageJava, StartLine: e.line, EndLine: e.line,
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
			From: callerID, To: basetypes.ToNodeFromID(node.ID), Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaTransport: transport, basetypes.MetaRole: e.role, basetypes.MetaMethod: e.method},
		}))
	}
}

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
