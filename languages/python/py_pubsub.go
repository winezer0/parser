package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var pyPubSubMethods = map[string]string{
	"publish": basetypes.PubSubRolePublish, "subscribe": basetypes.PubSubRoleSubscribe,
	"send": basetypes.PubSubRolePublish, "emit": basetypes.PubSubRolePublish,
	"produce": basetypes.PubSubRolePublish, "consume": basetypes.PubSubRoleSubscribe,
	"pub": basetypes.PubSubRolePublish, "sub": basetypes.PubSubRoleSubscribe,
}

var pyPubSubPrefixes = []string{"redis", "kafka", "nats", "pika", "pulsar", "mqtt", "celery"}

type pyPubSubEvent struct {
	topic     string
	method    string
	role      string
	line      int
	offset    uint32
	transport string
}

// ProcessPubSub detects Python message queue events.
func (h *PyHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	bodies := h.pyCallableBodies(em, ctx)
	var events []pyPubSubEvent
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "call" {
			fn := node.ChildByFieldName("function")
			if fn != nil && fn.Type() == "attribute" {
				callee := fn.Content(src)
				if dot := strings.LastIndexByte(callee, '.'); dot >= 0 {
					method := callee[dot+1:]
					if role, ok := pyPubSubMethods[method]; ok {
						receiver := callee[:dot]
						for _, prefix := range pyPubSubPrefixes {
							if receiver == prefix || strings.HasPrefix(receiver, prefix+".") {
								topic := firstPyPubsubTopicArg(node, src)
								if topic != "" {
									events = append(events, pyPubSubEvent{topic: topic, method: method, role: role, line: int(node.StartPoint().Row) + 1, offset: node.StartByte(), transport: detectPyTransport(receiver)})
								}
								break
							}
						}
					}
				}
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(em.Root)
	if len(events) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(events))
	for _, e := range events {
		callerID := bodies.FindEnclosingFuncAtByte(e.offset)
		if callerID == "" {
			continue
		}
		transport := graphrelations.NormalizeTopicTransport(e.transport)
		contractID := graphrelations.BuildTopicContractID(transport, "", e.topic)
		topicNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindEvent, Name: e.topic, FilePath: em.FilePath,
			Language: basetypes.LanguagePython, StartLine: e.line, EndLine: e.line,
			Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindPubSub, basetypes.MetaTopic: e.topic,
				basetypes.MetaTransport: transport, basetypes.MetaRole: basetypes.PubSubRoleUnknown,
				basetypes.MetaContractID: contractID,
			},
		})
		if _, ok := seen[topicNode.ID]; !ok {
			seen[topicNode.ID] = struct{}{}
			em.Result.AddNode(topicNode)
		}
		edgeKind := basetypes.EdgeEmits
		if e.role == basetypes.PubSubRoleSubscribe {
			edgeKind = basetypes.EdgeListensOn
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNodeFromID(topicNode.ID), Kind: edgeKind,
			SourceFile: em.FilePath, Line: e.line, Origin: basetypes.OriginASTInferred,
			Meta: map[string]any{basetypes.MetaTransport: transport, basetypes.MetaRole: e.role, basetypes.MetaMethod: e.method},
		}))
	}
}

func detectPyTransport(text string) string {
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
