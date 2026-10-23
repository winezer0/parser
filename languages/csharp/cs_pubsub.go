package csharp

import (
	"github.com/winezer0/parser/languages/csharp/syntax"
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var csPubSubPrefixes = []string{"KafkaProducer", "KafkaConsumer", "Redis", "RabbitMQ", "NATS", "ServiceBus", "EventHub"}

// ProcessPubSub emits only complete static topic arguments from AST calls.
func (h *CSharpHandler) ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := buildFuncRanges(em.Result)
	owners := buildCSharpFunctionBodyIndex(em.Root, funcRanges, em.Result, src)
	eventIDs := make(map[string]string)
	syntax.Walk(em.Root, func(call *sitter.Node) bool {
		if call.Type() != "invocation_expression" {
			return true
		}
		topic, method, transport := csPubSubCall(call, src)
		role := graphrelations.PubSubRoleForMethod(method)
		callerID := csharpOwnerIDAt(call, owners, funcRanges)
		if topic == "" || role == basetypes.PubSubRoleUnknown || callerID == "" {
			return true
		}
		line := int(call.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
		eventKey := transport + "\x00" + topic
		topicID := eventIDs[eventKey]
		if topicID == "" {
			contractID := graphrelations.BuildTopicContractID(transport, "", topic)
			node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
				Kind: basetypes.KindEvent, Name: topic, Language: basetypes.LanguageCSharp, Ecosys: "pubsub", PkgName: transport,
				StartLine: line, EndLine: line,
				Meta: map[string]any{
					basetypes.MetaEventKind:  basetypes.EventKindPubSub,
					basetypes.MetaTopic:      topic,
					basetypes.MetaTransport:  transport,
					basetypes.MetaRole:       basetypes.PubSubRoleUnknown,
					basetypes.MetaContractID: contractID,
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
		return true
	})
}

// csPubSubCall recognizes a transport receiver and one literal topic argument.
func csPubSubCall(call *sitter.Node, src []byte) (string, string, string) {
	function := call.ChildByFieldName("function")
	args := call.ChildByFieldName("arguments")
	if function == nil || function.Type() != "member_access_expression" || args == nil || args.NamedChildCount() == 0 {
		return "", "", ""
	}
	receiver := function.ChildByFieldName("expression")
	methodNode := function.ChildByFieldName("name")
	if receiver == nil || methodNode == nil || receiver.Type() != "identifier" && receiver.Type() != "member_access_expression" {
		return "", "", ""
	}
	receiverText := receiver.Content(src)
	known := false
	for _, prefix := range csPubSubPrefixes {
		if receiverText == prefix || strings.HasSuffix(receiverText, "."+prefix) {
			known = true
			break
		}
	}
	if !known {
		return "", "", ""
	}
	arg := csArgumentExpression(args.NamedChild(0))
	if arg == nil || arg.Type() != "string_literal" {
		return "", "", ""
	}
	topic, err := strconv.Unquote(arg.Content(src))
	if err != nil || topic == "" {
		return "", "", ""
	}
	return topic, methodNode.Content(src), graphrelations.NormalizeTopicTransport(detectCSTransport(receiverText))
}

func detectCSTransport(text string) string {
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
	case strings.Contains(lower, "servicebus"), strings.Contains(lower, "eventhub"):
		return "azure"
	}
	return "unknown"
}
