package rust

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

var rsPubSubPrefixes = []string{"kafka", "redis", "nats", "amqp", "lapin", "rdkafka", "pulsar"}
var rsTopicRe = regexp.MustCompile(`"([^"]+)"`)

func (h *RustHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	text := string(src)
	funcRanges := h.buildRustFuncRanges(em.Result)
	var events []struct {
		topic string
		line  int
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		for _, p := range rsPubSubPrefixes {
			if !strings.Contains(trimmed, p) {
				continue
			}
			if m := rsTopicRe.FindStringSubmatch(trimmed); m != nil {
				topic := m[1]
				events = append(events, struct {
					topic string
					line  int
				}{topic: topic, line: langutils.LineAt(src, strings.Index(text, trimmed))})
				break
			}
		}
	}
	seen := make(map[string]struct{})
	for _, e := range events {
		callerID := findEnclosingRustFunc(funcRanges, e.line)
		if callerID == "" {
			continue
		}
		topicID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: e.topic, Ecosys: "pubsub", IsResolved: true}, em.Context)
		if _, ok := seen[topicID]; ok {
			continue
		}
		seen[topicID] = struct{}{}
		contractID := graphrelations.BuildContractID("topic", "pub", e.topic)
		transport := detectRustTransport(text)
		node := &basetypes.Node{
			ID: topicID, Kind: basetypes.KindEvent, Name: e.topic,
			FilePath: em.FilePath, Language: basetypes.LanguageRust, Ecosys: "pubsub",
			Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindPubSub,
				basetypes.MetaTopic:      e.topic,
				basetypes.MetaTransport:  transport,
				basetypes.MetaContractID: contractID,
			},
		}
		em.Result.AddNode(em.PrepareNode(node))
		edge := &basetypes.Edge{
			From: callerID, To: topicID, Kind: basetypes.EdgeEmits,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func detectRustTransport(text string) string {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "kafka"), strings.Contains(lower, "rdkafka"):
		return "kafka"
	case strings.Contains(lower, "redis"):
		return "redis"
	case strings.Contains(lower, "nats"):
		return "nats"
	case strings.Contains(lower, "lapin"), strings.Contains(lower, "amqp"):
		return "rabbitmq"
	case strings.Contains(lower, "pulsar"):
		return "pulsar"
	}
	return "pubsub"
}
