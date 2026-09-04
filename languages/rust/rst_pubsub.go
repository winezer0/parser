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
var rsPubSubMethodRe = regexp.MustCompile(`\.\s*([A-Za-z_][A-Za-z0-9_]*)\s*\(`)

func (h *RustHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	text := string(src)
	funcRanges := h.buildRustFuncRanges(em.Result)
	var events []struct {
		topic  string
		method string
		role   string
		line   int
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		for _, p := range rsPubSubPrefixes {
			if !strings.Contains(trimmed, p) {
				continue
			}
			methodMatch := rsPubSubMethodRe.FindStringSubmatch(trimmed)
			if len(methodMatch) < 2 {
				continue
			}
			if m := rsTopicRe.FindStringSubmatch(trimmed); m != nil {
				method := methodMatch[1]
				topic := m[1]
				events = append(events, struct {
					topic  string
					method string
					role   string
					line   int
				}{topic: topic, method: method, role: graphrelations.PubSubRoleForMethod(method), line: langutils.LineAt(src, strings.Index(text, trimmed))})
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
		transport := graphrelations.NormalizeTopicTransport(detectRustTransport(text))
		if _, ok := seen[topicID]; !ok {
			seen[topicID] = struct{}{}
			contractID := graphrelations.BuildTopicContractID(transport, "", e.topic)
			node := em.Node(tsemitter.NodeSpec{
				ID: topicID, Kind: basetypes.KindEvent, Name: e.topic,
				FilePath: em.FilePath, Language: basetypes.LanguageRust, Ecosys: "pubsub",
				StartLine: e.line, EndLine: e.line,
				Meta: map[string]any{
					basetypes.MetaEventKind:  basetypes.EventKindPubSub,
					basetypes.MetaTopic:      e.topic,
					basetypes.MetaTransport:  transport,
					basetypes.MetaRole:       basetypes.PubSubRoleUnknown,
					basetypes.MetaContractID: contractID,
				},
			})
			em.Result.AddNode(em.PrepareNode(node))
		}
		if e.role == basetypes.PubSubRoleUnknown {
			continue
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == basetypes.PubSubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNode{ID: topicID, IsResolved: true}, Kind: edgeKind,
			Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaTransport: transport, basetypes.MetaRole: e.role, basetypes.MetaMethod: e.method},
		}))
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
	return "unknown"
}
