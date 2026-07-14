package java

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

var javaPubSubMethods = map[string]bool{
	"send": true, "publish": true, "subscribe": true, "produce": true, "consume": true,
}

var javaPubSubPrefixes = []string{"kafkaTemplate", "redisTemplate", "jmsTemplate", "rabbitTemplate",
	"KafkaProducer", "KafkaConsumer", "RabbitTemplate", "JmsTemplate", "natsConnection", "pulsarClient"}

var javaTopicRe = regexp.MustCompile(`"([^"]+)"`)

type javaPubSubEvent struct {
	topic string
	line  int
}

func (h *JavaHandler) ProcessPubSub(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := buildFuncRanges(em.Result)
	var events []javaPubSubEvent
	text := string(src)
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		for _, p := range javaPubSubPrefixes {
			if !strings.Contains(trimmed, p+".") {
				continue
			}
			for method := range javaPubSubMethods {
				if strings.Contains(trimmed, "."+method+"(") {
					if m := javaTopicRe.FindStringSubmatch(trimmed); m != nil {
						events = append(events, javaPubSubEvent{topic: m[1], line: langutils.LineAt(src, strings.Index(text, trimmed))})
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
		topicID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: e.topic, Language: "pubsub", IsResolved: false}.ToNodeID()
		if _, ok := seen[topicID]; !ok {
			seen[topicID] = struct{}{}
			contractID := basetypes.BuildContractID("topic", "pub", e.topic)
			transport := detectJavaTransport(text)
			node := &basetypes.Node{
				ID: topicID, Kind: basetypes.KindEvent, Name: e.topic,
				FilePath: em.FilePath, Language: basetypes.LanguageJava,
				Meta: map[string]any{
					basetypes.MetaEventKind:  "pubsub",
					basetypes.MetaTopic:      e.topic,
					basetypes.MetaTransport:  transport,
					basetypes.MetaContractID: contractID,
				},
			}
			em.AddNodeObj(node)
		}
		em.AddEdgeObj(&basetypes.Edge{
			From: callerID, To: topicID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
		})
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
	return "pubsub"
}
