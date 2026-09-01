package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type pubsubClassification struct {
	role string // publish, subscribe
	weak bool   // Weak methods require import gating.
	hint string // Transport hint; infer it from imports when empty.
}

// pubsubEvent describes a detected publish or subscribe event.
type pubsubEvent struct {
	transport string // nats, kafka, rabbitmq, redis, generic
	role      string // publish, subscribe
	topic     string // Topic or queue name.
	method    string // Original method name.
}

// pyPubsubKeywordKeys lists keyword argument names that may carry the topic name, ordered by priority.
var pyPubsubKeywordKeys = []string{
	"routing_key", "queue", "subject", "topic", "event",
	"channel", "exchange",
}

// pyPubsubMethods maps method names to publish or subscribe classifications.
var pyPubsubMethods = map[string]pubsubClassification{
	// Generic EventDispatcher methods: weak methods requiring import gating.
	"emit":                 {"publish", true, ""},
	"on":                   {"subscribe", true, ""},
	"once":                 {"subscribe", true, ""},
	"add_listener":         {"subscribe", true, ""},
	"remove_listener":      {"subscribe", true, ""},
	basetypes.MetaDispatch: {"publish", true, ""},
	// NATS
	"Publish":        {"publish", true, ""},
	"publish":        {"publish", true, ""},
	"PublishMsg":     {"publish", false, "nats"},
	"PublishRequest": {"publish", false, "nats"},
	"QueueSubscribe": {"subscribe", false, "nats"},
	"Subscribe":      {"subscribe", true, ""},
	"subscribe":      {"subscribe", true, ""},
	"ChanSubscribe":  {"subscribe", false, "nats"},
	"Flush":          {"publish", false, "nats"},
	// Kafka (confluent-kafka / aiokafka / kafka-python)
	"produce": {"publish", false, "kafka"},
	"poll":    {"subscribe", false, "kafka"},
	"consume": {"subscribe", false, "kafka"},
	"send":    {"publish", true, ""},
	// RabbitMQ (pika / aio-pika)
	"basic_publish":    {"publish", false, "rabbitmq"},
	"basic_consume":    {"subscribe", false, "rabbitmq"},
	"queue_declare":    {"subscribe", false, "rabbitmq"},
	"exchange_declare": {"publish", false, "rabbitmq"},
	// Redis (redis-py / aioredis)
	"psubscribe": {"subscribe", false, "redis"},
	"lpush":      {"publish", false, "redis"},
	"rpush":      {"publish", false, "redis"},
	"blpop":      {"subscribe", false, "redis"},
	"brpop":      {"subscribe", false, "redis"},
	"xadd":       {"publish", false, "redis"},
	"xread":      {"subscribe", false, "redis"},
}

// pyPubsubLibraries maps Python PubSub library import path substrings to transport types.
var pyPubsubLibraries = []struct {
	substr    string
	transport string
}{
	{"nats-py", "nats"},
	{"nats", "nats"},
	{"confluent_kafka", "kafka"},
	{"confluent-kafka", "kafka"},
	{"aiokafka", "kafka"},
	{"kafka-python", "kafka"},
	{"kafka", "kafka"},
	{"pika", "rabbitmq"},
	{"aio-pika", "rabbitmq"},
	{"redis", "redis"},
	{"aioredis", "redis"},
}

// detectPyPubsubCall detects Python publish and subscribe calls.
// importPaths is used for weak-method import gating.
func (h *PyHandler) detectPyPubsubCall(
	callNode *sitter.Node, methodName string, src []byte,
	em *tsemitter.NodeEmitter, line int,
	callerID string,
	importPaths []string,
) {
	filePath := em.FilePath
	result := em.Result
	info, ok := pyPubsubMethods[methodName]
	if !ok {
		return
	}
	if info.weak && !hasPyPubsubImport(importPaths) {
		return
	}
	transport := info.hint
	if transport == "" {
		if t, ok := inferPyPubsubTransport(importPaths); ok {
			transport = t
		} else {
			transport = "unknown"
		}
	}
	transport = graphrelations.NormalizeTopicTransport(transport)
	topic := firstPyPubsubTopicArg(callNode, src)
	if topic == "" {
		return
	}
	node := &basetypes.Node{
		Kind:      basetypes.KindEvent,
		Name:      topic,
		FilePath:  filePath,
		StartLine: line,
		EndLine:   line,
		Language:  basetypes.LanguagePython,
		Meta: map[string]any{
			basetypes.MetaEventKind:  basetypes.EventKindPubSub,
			basetypes.MetaTopic:      topic,
			basetypes.MetaTransport:  transport,
			basetypes.MetaRole:       basetypes.PubSubRoleUnknown,
			basetypes.MetaContractID: graphrelations.BuildTopicContractID(transport, "", topic),
		},
	}
	node = em.PrepareNode(node)
	result.AddNode(node)
	edgeKind := basetypes.EdgeEmits
	if info.role == "subscribe" {
		edgeKind = basetypes.EdgeListensOn
	}
	edge := &basetypes.Edge{
		From: callerID, To: node.ID,
		Kind: edgeKind, SourceFile: filePath, Line: line,
		Origin: basetypes.OriginASTInferred,
		Meta: map[string]any{
			basetypes.MetaTransport: transport,
			basetypes.MetaRole:      info.role,
			basetypes.MetaTopic:     topic,
			basetypes.MetaMethod:    methodName,
		},
	}
	result.AddEdge(em.PrepareEdge(edge))
}

// hasPyPubsubImport checks whether the file imports include a known publish or subscribe library.
func hasPyPubsubImport(importPaths []string) bool {
	_, ok := inferPyPubsubTransport(importPaths)
	return ok
}

// inferPyPubsubTransport infers the transport type from import paths.
func inferPyPubsubTransport(importPaths []string) (string, bool) {
	for _, path := range importPaths {
		lp := strings.ToLower(strings.TrimSpace(path))
		for _, lib := range pyPubsubLibraries {
			if strings.Contains(lp, lib.substr) {
				return lib.transport, true
			}
		}
	}
	return "", false
}

// firstPyPubsubTopicArg extracts the first topic or queue name from call arguments.
func firstPyPubsubTopicArg(callNode *sitter.Node, src []byte) string {
	argList := callNode.ChildByFieldName("arguments")
	if argList == nil {
		return ""
	}
	kwArgs := make(map[string]string)
	for i := 0; i < int(argList.NamedChildCount()); i++ {
		arg := argList.NamedChild(i)
		if arg == nil || arg.Type() != "keyword_argument" {
			continue
		}
		nameNode := arg.ChildByFieldName("name")
		valueNode := arg.ChildByFieldName("value")
		if nameNode != nil && valueNode != nil {
			kwArgs[nameNode.Content(src)] = pyStringLiteralContent(valueNode, src)
		}
	}
	for _, key := range pyPubsubKeywordKeys {
		if val, ok := kwArgs[key]; ok && val != "" {
			return val
		}
	}
	for i := 0; i < int(argList.NamedChildCount()); i++ {
		arg := argList.NamedChild(i)
		if arg != nil && arg.Type() != "keyword_argument" && i == 0 {
			return pyStringLiteralContent(arg, src)
		}
	}
	return ""
}

// pyStringLiteralContent extracts content from a Python string node.
func pyStringLiteralContent(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	t := node.Type()
	if t == "concatenated_string" || t == "parenthesized_string" {
		return ""
	}
	if t != "string" {
		return ""
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "string_content" {
			return child.Content(src)
		}
	}
	text := node.Content(src)
	text = strings.TrimSpace(text)
	for len(text) > 0 && (text[0] == 'r' || text[0] == 'b' || text[0] == 'f' || text[0] == 'u') {
		if len(text) > 1 && (text[1] == '"' || text[1] == '\'') {
			text = text[1:]
		} else {
			break
		}
	}
	if len(text) >= 2 {
		if (text[0] == '"' && text[len(text)-1] == '"') ||
			(text[0] == '\'' && text[len(text)-1] == '\'') {
			return text[1 : len(text)-1]
		}
	}
	return ""
}
