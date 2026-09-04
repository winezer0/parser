package python

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

var pyPubSubMethods = map[string]string{
	"publish": basetypes.PubSubRolePublish, "subscribe": basetypes.PubSubRoleSubscribe,
	"send": basetypes.PubSubRolePublish, "emit": basetypes.PubSubRolePublish,
	"produce": basetypes.PubSubRolePublish, "consume": basetypes.PubSubRoleSubscribe,
	"pub": basetypes.PubSubRolePublish, "sub": basetypes.PubSubRoleSubscribe,
}

var pyPubSubPrefixes = []string{"redis", "kafka", "nats", "pika", "pulsar", "mqtt", "celery"}

var pyTopicRe = regexp.MustCompile(`['"]([^'"]+)['"]`)

type pyPubSubEvent struct {
	topic  string
	method string
	role   string
	line   int
}

// ProcessPubSub detects Python message queue events.
func (h *PyHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRangeIndex := ctx.GetFuncRangeIndex()
	var events []pyPubSubEvent
	text := string(src)
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		hasPrefix := false
		for _, p := range pyPubSubPrefixes {
			if strings.Contains(trimmed, p+".") {
				hasPrefix = true
				break
			}
		}
		if !hasPrefix {
			continue
		}
		for method, role := range pyPubSubMethods {
			if strings.Contains(trimmed, "."+method+"(") {
				if m := pyTopicRe.FindStringSubmatch(trimmed); m != nil {
					topic := m[1]
					lineNum := langutils.LineAt(src, strings.Index(text, trimmed))
					events = append(events, pyPubSubEvent{topic: topic, method: method, role: role, line: lineNum})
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
		transport := graphrelations.NormalizeTopicTransport(detectPyTransport(text, e.line))
		contractID := graphrelations.BuildTopicContractID(transport, "", e.topic)
		topicNode := &basetypes.Node{
			Kind:      basetypes.KindEvent,
			Name:      e.topic,
			FilePath:  em.FilePath,
			Language:  basetypes.LanguagePython,
			StartLine: e.line, EndLine: e.line,
			Meta: map[string]any{
				basetypes.MetaEventKind:  basetypes.EventKindPubSub,
				basetypes.MetaTopic:      e.topic,
				basetypes.MetaTransport:  transport,
				basetypes.MetaRole:       basetypes.PubSubRoleUnknown,
				basetypes.MetaContractID: contractID,
			},
		}
		em.PrepareNode(topicNode)
		if _, ok := seen[topicNode.ID]; !ok {
			seen[topicNode.ID] = struct{}{}
			em.Result.AddNode(em.PrepareNode(topicNode))
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == basetypes.PubSubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		edge := &basetypes.Edge{
			From: callerID, To: topicNode.ID, Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaTransport: transport, basetypes.MetaRole: e.role, basetypes.MetaMethod: e.method},
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

func detectPyTransport(text string, line int) string {
	lower := strings.ToLower(text)
	for _, p := range pyPubSubPrefixes {
		if strings.Contains(lower, p) {
			switch p {
			case "redis":
				return "redis"
			case "kafka":
				return "kafka"
			case "nats":
				return "nats"
			case "pika", "rabbitmq":
				return "rabbitmq"
			case "pulsar":
				return "pulsar"
			case "mqtt":
				return "mqtt"
			case "celery":
				return "celery"
			}
		}
	}
	return "unknown"
}
