package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// pubsubMethods TS message queue method/function names
var tsPubSubMethods = map[string]string{
	"publish": basetypes.PubSubRolePublish, "subscribe": basetypes.PubSubRoleSubscribe,
	"emit": basetypes.PubSubRolePublish, "on": basetypes.PubSubRoleSubscribe,
	"send": basetypes.PubSubRolePublish, "produce": basetypes.PubSubRolePublish,
	"consume": basetypes.PubSubRoleSubscribe, "pub": basetypes.PubSubRolePublish,
	"sub": basetypes.PubSubRoleSubscribe, "push": basetypes.PubSubRolePublish,
}

// message queue library/object prefixes
var tsPubSubPrefixes = []string{"redis", "kafka", "nats", "amqp", "rabbit", "mqtt", "pubsub", "eventEmitter", "ee.", "emitter."}

// tsPubSubEvent TS pub/sub event
type tsPubSubEvent struct {
	topic  string
	method string
	role   string
	line   int
}

var tsTopicStrRe = regexp.MustCompile(`['"\x60]([^'"\x60]+)['"\x60]`)

// ProcessPubSub message queue event detection
func (h *TSHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRangeIndex := ctx.GetFuncRangeIndex()
	var events []tsPubSubEvent
	text := string(src)
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		hasPrefix := false
		for _, p := range tsPubSubPrefixes {
			if strings.Contains(trimmed, p+".") {
				hasPrefix = true
				break
			}
		}
		if !hasPrefix {
			continue
		}
		// check if a pub/sub method is called
		for method, role := range tsPubSubMethods {
			if strings.Contains(trimmed, "."+method+"(") {
				if m := tsTopicStrRe.FindStringSubmatch(trimmed); m != nil {
					topic := m[1]
					lineNum := langutils.LineAt(src, strings.Index(text, trimmed))
					events = append(events, tsPubSubEvent{topic: topic, method: method, role: role, line: lineNum})
					break
				}
			}
		}
	}
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := funcRangeIndex.FindEnclosingFunc(e.line)
		if callerID == "" {
			continue
		}
		transport := graphrelations.NormalizeTopicTransport(detectTSTransport(text, e.line))
		topicID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: e.topic, Ecosys: "pubsub", IsResolved: true}, em.Context)
		if _, ok := seen[topicID]; !ok {
			seen[topicID] = struct{}{}
			contractID := graphrelations.BuildTopicContractID(transport, "", e.topic)
			node := &basetypes.Node{
				ID: topicID, Kind: basetypes.KindEvent, Name: e.topic,
				FilePath: em.FilePath, Language: basetypes.LanguageTypeScript, Ecosys: "pubsub",
				StartLine: e.line, EndLine: e.line,
				Meta: map[string]any{
					basetypes.MetaEventKind:  basetypes.EventKindPubSub,
					basetypes.MetaTopic:      e.topic,
					basetypes.MetaTransport:  transport,
					basetypes.MetaRole:       basetypes.PubSubRoleUnknown,
					basetypes.MetaContractID: contractID,
				},
			}
			em.Result.AddNode(em.PrepareNode(node))
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == basetypes.PubSubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		edge := &basetypes.Edge{
			From: callerID, To: topicID, Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaTransport: transport, basetypes.MetaRole: e.role, basetypes.MetaMethod: e.method},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func detectTSTransport(text string, line int) string {
	lower := strings.ToLower(text)
	for _, p := range tsPubSubPrefixes {
		if strings.Contains(lower, p) {
			switch p {
			case "redis":
				return "redis"
			case "kafka":
				return "kafka"
			case "nats":
				return "nats"
			case "rabbit", "amqp":
				return "rabbitmq"
			case "mqtt":
				return "mqtt"
			}
		}
	}
	return "unknown"
}
