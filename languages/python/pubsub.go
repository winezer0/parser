package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type pubsubClassification struct {
	role string // publish, subscribe
	weak bool   // 弱方法需要导入门控
	hint string // 传输层提示，空时从导入推断
}

// pubsubEvent 描述一个检测到的发布/订阅事件
type pubsubEvent struct {
	transport string // nats, kafka, rabbitmq, redis, generic
	role      string // publish, subscribe
	topic     string // 主题/队列名
	method    string // 原始方法名
}

// pyPubsubKeywordKeys 是携带主题名的关键字参数名（按优先级排列）
var pyPubsubKeywordKeys = []string{
	"routing_key", "queue", "subject", "topic", "event",
	"channel", "exchange",
}

// pyPubsubMethods 映射方法名到发布/订阅分类
var pyPubsubMethods = map[string]pubsubClassification{
	// 通用 EventDispatcher — 弱方法，需要导入门控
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

// pyPubsubLibraries Python 发布/订阅库的导入路径子串 → 传输层映射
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

// detectPyPubsubCall 检测 Python 发布/订阅调用
// importPaths 用于弱方法导入门控
func detectPyPubsubCall(
	callNode *sitter.Node, methodName string, src []byte,
	filePath string, line int,
	result *basetypes.ExtractionResult,
	callerID string,
	importPaths []string,
) {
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
			transport = "generic"
		}
	}
	topic := firstPyPubsubTopicArg(callNode, src)
	if topic == "" {
		return
	}
	eventID := basetypes.MakeToNodeEVENT("pubsub", topic).ToString()
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString(eventID), Kind: basetypes.KindEvent, Name: topic,
		FilePath: filePath, StartLine: line, EndLine: line,
		Language: basetypes.LanguagePython,
		Meta: map[string]any{
			basetypes.MetaTransport: transport,
			basetypes.MetaRole:      info.role,
			basetypes.MetaMethod:    methodName,
		},
	})
	edgeKind := basetypes.EdgeEmits
	if info.role == "subscribe" {
		edgeKind = basetypes.EdgeListensOn
	}
	edge := &basetypes.Edge{
		From: basetypes.NodeString(callerID), To: basetypes.NodeString(eventID),
		Kind: edgeKind, SourceFile: filePath, Line: line,
		Origin: basetypes.OriginASTInferred,
		Meta: map[string]any{
			basetypes.MetaTransport: transport,
			basetypes.MetaRole:      info.role,
			basetypes.MetaTopic:     topic,
		},
	}
	result.Edges = append(result.Edges, edge)
}

// hasPyPubsubImport 检查文件导入中是否包含已知的发布/订阅库
func hasPyPubsubImport(importPaths []string) bool {
	_, ok := inferPyPubsubTransport(importPaths)
	return ok
}

// inferPyPubsubTransport 从导入路径推断传输层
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

// firstPyPubsubTopicArg 从调用参数中提取第一个主题/队列名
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

// pyStringLiteralContent 从 Python 字符串节点中提取内容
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
