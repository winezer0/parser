package basetypes

// Capability edges are higher-level semantic edges synthesized from existing relations to model business capabilities uniformly.
// They do not require per-language adaptation and can be queried directly by capability dimension.
const (
	// EdgeExecutesProcess links a function or method to the external process it launches.
	// It covers os/exec, subprocess, Runtime.exec, and similar process APIs.
	// The target is a process-style node of type KindString with ID `string::process::<call kind>`.
	// This supports auditing all code paths that execute external commands.
	// The edge is synthesized automatically from process-call EdgeCalls relations.
	EdgeExecutesProcess EdgeKind = "executes_process"

	// EdgeAccessesField links a function or method to the struct fields or class properties it reads or writes.
	// It is synthesized by merging EdgeReads and EdgeWrites whose targets are field nodes, providing a unified field-access capability.
	// Metadata access is either read or write to distinguish the operation.
	EdgeAccessesField EdgeKind = "accesses_field"

	// EdgeEmits links a function to logs, metrics, or tracing events it emits externally.
	// Metadata records log level, metric units, and label keys.
	//
	// This edge also represents message publishing in pub/sub scenarios.
	// When a function publishes to NATS, Kafka, RabbitMQ, Redis, or in-process channels such as EventEmitter or Socket.IO,
	// the edge points to a KindEvent node whose metadata event_kind is pubsub.
	// Subscription listeners are represented by EdgeListensOn.
	// Edge metadata includes the communication component type and original method name,
	// so pub/sub analysis can group directly by middleware type without another parsing pass.
	EdgeEmits EdgeKind = "emits"

	// EdgeListensOn links a subscriber or consumer function to the event or topic node (KindEvent) it listens on.
	// It is the consumption-side pair of EdgeEmits in the event publish-subscribe layer.
	// It applies to middleware subscriptions such as NATS, Kafka, RabbitMQ, and Redis,
	// as well as in-process listener registration such as EventEmitter.on and Socket.IO listener APIs.
	// The target node metadata event_kind is fixed to pubsub.
	// The edge itself records the communication component type and method name.
	// This relation is identified heuristically from method names and string topic names,
	// so it is a syntactic inference rather than a strict type-checked conclusion.
	// It uses the same observable-data confidence tier as EdgeEmits.
	EdgeListensOn EdgeKind = "listens_on"

	// EdgeHandlesRoute links a request handler to the corresponding route contract node.
	// For HTTP, gRPC, WebSocket, GraphQL, and message-topic contracts, this edge is generated alongside EdgeProvides.
	// It specifically supports queries such as "which code implements route /v1/users/:id".
	// As a route-specific edge type, route analysis can traverse only this relation
	// without loading the broader EdgeProvides graph, which also includes env vars, OpenAPI specs, migration scripts, and DI markers.
	// The confidence follows the underlying parser and typically uses ast_resolved.
	EdgeHandlesRoute EdgeKind = "handles_route"

	// EdgeProducesTopic links a message producer function to the target topic node (KindTopic).
	// It is the messaging counterpart of EdgeHandlesRoute in middleware scenarios.
	// During contract matching, if a Kafka, RabbitMQ, NATS, or Redis topic contract matches at least one consumer in the current workspace,
	// this edge is generated; topics with only producers and no consumers remain isolated records.
	// As a specialized edge, architecture analysis can traverse it directly without loading the broader EdgeProvides graph.
	// The target topic node records middleware type and topic name, so graph traversal does not need to parse virtual node IDs again.
	// The relation is generated statically from contract matching with confidence ast_resolved.
	EdgeProducesTopic EdgeKind = "produces_topic"

	// EdgeConsumesTopic is the consumption-side counterpart of EdgeProducesTopic.
	// It links a consumer function or method to the topic node (KindTopic) it subscribes to.
	// Supported middleware kinds, contract matching flow, and static confidence level ast_resolved all match EdgeProducesTopic.
	// Broadcast fan-out is handled naturally: if one topic has one producer and N consumers,
	// the graph contains one EdgeProducesTopic edge and N EdgeConsumesTopic edges,
	// all pointing to the same topic node.
	EdgeConsumesTopic EdgeKind = "consumes_topic"

	// EdgeRendersChild links a parent component to the child component rendered in its template.
	// It supports frontend template syntaxes such as JSX, TSX, Vue, and Svelte.
	// This edge can reconstruct the component dependency tree without a global component-name search,
	// enabling quick queries such as "where is this component used" and "which child components does this page render".
	//
	// Detection is heuristic: in JSX-like syntax, capitalized tags are treated as custom components and resolved by name.
	// Lowercase tags are treated as native HTML or SVG tags and do not generate this edge, avoiding redundant noise.
	EdgeRendersChild EdgeKind = "renders_child"

	// EdgeGeneratedBy links a generated file to its source definition file.
	// Supported contract-source types include proto, GraphQL, and OpenAPI.
	// Detection uses code-generation comments, directory ownership rules, and Go `go:generate` directives.
	EdgeGeneratedBy EdgeKind = "generated_by"
)
