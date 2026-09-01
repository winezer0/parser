package basetypes

// Messaging, events, pub/sub, and routing metadata keys.
const (
	MetaChannel        = "channel"         // Communication channel name such as a Go channel or pubsub channel.
	MetaTopic          = "topic"           // Message topic name.
	MetaTopicNamespace = "topic_namespace" // Optional broker namespace for topic contract matching.
	MetaTransport      = "transport"       // Communication transport such as redis, nats, or kafka.
	MetaMessage        = "message"         // Message identifier.
	MetaSignalName     = "signal_name"     // Signal name, for example a Qt signal.
	MetaBridge         = "bridge"          // Bridge marker such as React Native or cross-platform.

	// Routing and HTTP.
	MetaHTTPMethod    = "http_method"    // HTTP method such as in ASP.NET.
	MetaRouteName     = "route_name"     // Framework route name.
	MetaRouteHandlers = "route_handlers" // Route handler candidate names.
	MetaChildName     = "child_name"     // Child component name in JSX rendering.
)

// Canonical pub/sub roles used by parser facts and contract synthesis.
const (
	PubSubRolePublish   = "publish"
	PubSubRoleSubscribe = "subscribe"
	PubSubRoleUnknown   = "unknown"
)
