package graphrelations

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// paramPatterns matches common route-parameter styles and normalizes them to {param}.
// Supported forms: :param, <type:param>, {param}
var paramPatterns = regexp.MustCompile(`:(\w+)|<(\w+(?::\w+)?)>|\{(\w+)\}`)

// tplBasePrefix matches the placeholder prefix of a JS/TS template literal.
var tplBasePrefix = regexp.MustCompile(`^/?\$\{[^}]+\}`)

// tplInlineParam matches inline template placeholders inside a route segment.
var tplInlineParam = regexp.MustCompile(`\$\{([^}]+)\}|\$([a-zA-Z_][a-zA-Z0-9_]*)`)

// NormalizeRouteOwnerID validates a route registration owner without choosing
// the caller's fallback policy. Unresolved function and method IDs remain valid.
func NormalizeRouteOwnerID(candidate string) (string, bool) {
	if candidate == "" {
		return "", false
	}
	parsed := basetypes.ToNodeFromID(candidate)
	if parsed.NodeKind == "" || parsed.ToNodeID() != candidate {
		return "", false
	}
	kind := parsed.NodeKind
	switch kind {
	case basetypes.KindFile, basetypes.KindFunction, basetypes.KindMethod, basetypes.KindClosure:
		return candidate, true
	default:
		return "", false
	}
}

// NormalizeRoutePath normalizes route parameters from different frameworks into the {p1}, {p2}, ... form.
// Parameter rawPath: original route path, such as "/users/:id", "/users/<int:id>", or "/users/{id}".
// Returns canonical: normalized path, such as "/users/{p1}".
// Returns paramNames: original parameter names in declaration order.
func NormalizeRoutePath(rawPath string) (canonical string, paramNames []string) {
	path := strings.Trim(rawPath, " \t\"'`")

	// Remove scheme and authority.
	if idx := strings.Index(path, "://"); idx >= 0 {
		rest := path[idx+3:]
		if slash := strings.Index(rest, "/"); slash >= 0 {
			path = rest[slash:]
		} else {
			path = "/"
		}
	}

	// Remove the template-literal prefix, such as ${API_URL}.
	path = tplBasePrefix.ReplaceAllString(path, "")

	// Convert inline template placeholders to {name}.
	path = tplInlineParam.ReplaceAllStringFunc(path, func(m string) string {
		sub := tplInlineParam.FindStringSubmatch(m)
		name := sub[1]
		if name == "" {
			name = sub[2]
		}
		return "{" + name + "}"
	})

	// Normalize parameter placeholders to {p1}, {p2}, ...
	var counter int
	path = paramPatterns.ReplaceAllStringFunc(path, func(m string) string {
		counter++
		sub := paramPatterns.FindStringSubmatch(m)
		var name string
		for i := 1; i < len(sub); i++ {
			if sub[i] != "" {
				name = sub[i]
				break
			}
		}
		// Remove the type qualifier prefix, such as the int: in <int:id>.
		if idx := strings.Index(name, ":"); idx >= 0 {
			name = name[idx+1:]
		}
		paramNames = append(paramNames, name)
		return fmt.Sprintf("{p%d}", counter)
	})

	// Ensure a leading slash.
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// Remove a trailing slash while preserving the root path.
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}

	return path, paramNames
}

// BuildContractID builds a canonical contract ID.
// Format: <type>::<method>::<canonicalPath>
// Example: BuildContractID("http", "GET", "/api/users/{p1}") -> "http::GET::/api/users/{p1}"
func BuildContractID(typ, method, canonicalPath string) string {
	if method == "" {
		return fmt.Sprintf("%s::%s", typ, canonicalPath)
	}
	return fmt.Sprintf("%s::%s::%s", typ, method, canonicalPath)
}

// NormalizeTopicTransport canonicalizes transport aliases used by topic contracts.
func NormalizeTopicTransport(transport string) string {
	switch strings.ToLower(strings.TrimSpace(transport)) {
	case "", "generic", "pubsub", "unknown":
		return "unknown"
	case "amqp", "lapin", "rabbit", "rabbit-mq", "rabbitmq":
		return "rabbitmq"
	case "rdkafka", "kafka":
		return "kafka"
	case "servicebus", "service-bus", "azure", "azure-service-bus":
		return "azure-service-bus"
	default:
		return strings.ToLower(strings.TrimSpace(transport))
	}
}

// NormalizeTopicName removes source-literal decoration while preserving broker-sensitive casing.
func NormalizeTopicName(topic string) string {
	return strings.Trim(strings.TrimSpace(topic), "\"'`")
}

// BuildTopicContractID builds the canonical matching key for a topic contract.
func BuildTopicContractID(transport, namespace, topic string) string {
	parts := []string{"topic", NormalizeTopicTransport(transport)}
	if namespace = strings.TrimSpace(namespace); namespace != "" {
		parts = append(parts, namespace)
	}
	parts = append(parts, NormalizeTopicName(topic))
	return strings.Join(parts, "::")
}

// PubSubRoleForMethod classifies a transport-gated messaging method.
func PubSubRoleForMethod(method string) string {
	normalized := strings.ToLower(strings.TrimSpace(method))
	normalized = strings.TrimSuffix(normalized, "async")
	normalized = strings.TrimSuffix(normalized, "sync")
	switch normalized {
	case "publish", "publishmsg", "publishrequest", "produce", "send", "sendmessage",
		"sendmessages", "writemessages", "emit", "dispatch", "basic_publish", "lpush",
		"rpush", "xadd", "push", "pub":
		return basetypes.PubSubRolePublish
	case "subscribe", "queuesubscribe", "chansubscribe", "psubscribe", "subscribetopics",
		"consume", "basic_consume", "receive", "recv", "poll", "on", "once",
		"add_listener", "blpop", "brpop", "xread", "sub":
		return basetypes.PubSubRoleSubscribe
	default:
		return basetypes.PubSubRoleUnknown
	}
}
