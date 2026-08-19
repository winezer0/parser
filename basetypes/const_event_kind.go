package basetypes

// EventKind value constants used as canonical values for Node.Meta[MetaEventKind].
// These classify the type of event or entry point a node represents.
const (
	EventKindRoute      = "route"       // HTTP route entry point.
	EventKindRouterFact = "router_fact" // Single-file router creation, composition, or registration fact.
	EventKindPubSub     = "pubsub"      // Publish/subscribe messaging entry point.
	EventKindWebSocket  = "websocket"   // WebSocket connection entry point.
	EventKindDI         = "di"          // Dependency injection entry point.
	EventKindLog        = "log"         // Logging entry point.
	EventKindTask       = "task"        // Background task entry point such as Celery.
)
