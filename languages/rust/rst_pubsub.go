package rust

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessPubSub emits messaging facts from individual Rust AST calls.
func (h *RustHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, _ := ctx.Get(rustCtxKey).(*rustHandlerContext)
	if hc == nil || hc.functionBodies == nil {
		return
	}
	eventIDs := make(map[string]string)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "call_expression" {
			h.emitRustPubSubCall(node, src, em, hc, eventIDs)
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(em.Root)
}

// rustPubSubCall returns a static topic, method, and transport for one call.
func rustPubSubCall(call *sitter.Node, src []byte) (string, string, string) {
	function := call.ChildByFieldName("function")
	args := call.ChildByFieldName("arguments")
	if function == nil || function.Type() != "field_expression" || args == nil || args.NamedChildCount() == 0 {
		return "", "", ""
	}
	receiver := function.ChildByFieldName("value")
	field := function.ChildByFieldName("field")
	if receiver == nil || field == nil || receiver.Type() != "identifier" && receiver.Type() != "scoped_identifier" {
		return "", "", ""
	}
	transport := detectRustTransport(receiver.Content(src))
	if transport == "unknown" {
		return "", "", ""
	}
	argument := args.NamedChild(0)
	if argument == nil || argument.Type() != "string_literal" {
		return "", "", ""
	}
	topic, err := strconv.Unquote(argument.Content(src))
	if err != nil || topic == "" {
		return "", "", ""
	}
	return topic, field.Content(src), graphrelations.NormalizeTopicTransport(transport)
}

// emitRustPubSubCall emits one occurrence after validating its owner and role.
func (h *RustHandler) emitRustPubSubCall(call *sitter.Node, src []byte, em *tsemitter.NodeEmitter, hc *rustHandlerContext, eventIDs map[string]string) {
	topic, method, transport := rustPubSubCall(call, src)
	role := graphrelations.PubSubRoleForMethod(method)
	if topic == "" || role == basetypes.PubSubRoleUnknown {
		return
	}
	callerID := rustConfigOwner(call, hc.functionBodies, em.Result)
	if callerID == "" {
		return
	}
	line := int(call.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	eventKey := transport + "\x00" + topic
	topicID := eventIDs[eventKey]
	if topicID == "" {
		contractID := graphrelations.BuildTopicContractID(transport, "", topic)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindEvent, Name: topic, Language: basetypes.LanguageRust, Ecosys: "pubsub", PkgName: transport,
			StartLine: line, EndLine: line,
			Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindPubSub,
				basetypes.MetaTopic:     topic, basetypes.MetaTransport: transport,
				basetypes.MetaRole: basetypes.PubSubRoleUnknown, basetypes.MetaContractID: contractID,
			},
		})
		em.Result.AddNode(node)
		topicID = node.ID
		eventIDs[eventKey] = topicID
	}
	edgeKind := basetypes.EdgeEmits
	if role == basetypes.PubSubRoleSubscribe {
		edgeKind = basetypes.EdgeListensOn
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: callerID, To: basetypes.ToNode{ID: topicID, IsResolved: true}, Kind: edgeKind,
		Line: line, SourceCol: col, SourceNode: call, Origin: basetypes.OriginASTInferred,
		Meta: map[string]any{basetypes.MetaTransport: transport, basetypes.MetaRole: role, basetypes.MetaMethod: method},
	}))
}

// detectRustTransport recognizes an explicit Rust transport receiver.
func detectRustTransport(receiver string) string {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(receiver)), "::")
	name := parts[len(parts)-1]
	switch name {
	case "kafka", "rdkafka":
		return "kafka"
	case "redis":
		return "redis"
	case "nats":
		return "nats"
	case "lapin", "amqp":
		return "rabbitmq"
	case "pulsar":
		return "pulsar"
	}
	return "unknown"
}
