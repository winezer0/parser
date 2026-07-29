package basetypes

// Event, messaging, documentation, and collaboration domain node kinds.
const (
	// KindEvent represents logs, metrics, trace fragments, full-trace names,
	// and also queue topics, channels, or subscription topics emitted by code.
	// Observability event ID convention: `event::<type>::<name>`.
	// Pub/sub-style topic ID convention: `event::pubsub::<transport>::<name>`.
	// Metadata `event_kind` may be log, metric, trace, span, or pubsub.
	// For messaging events, metadata `transport` may be nats, kafka, rabbitmq, redis,
	// socketio, eventemitter, or unknown.
	// Publishers bind through EdgeEmits, and subscribers bind through EdgeListensOn.
	KindEvent NodeKind = "event"

	// KindTopic represents a middleware topic, subscription target, channel, or exchange.
	// In Kafka, RabbitMQ, NATS, or Redis pub/sub scenarios, it is the contract-layer relation node.
	// Node ID convention: `topic::<middleware-kind>::<name>`.
	// Supported middleware values include kafka, rabbitmq, nats, and redis.
	// Metadata records the middleware type and the original topic, channel, or exchange name.
	// Producers bind through EdgeProducesTopic, and consumers bind through EdgeConsumesTopic.
	// Cross-service event flow becomes a two-step chain:
	// producer --produces_topic--> topic node <--consumes_topic-- consumer.
	// This kind differs from KindEvent even though both can be derived from publish/subscribe code.
	// KindEvent is inferred from code call sites and is more heuristic.
	// KindTopic is emitted by the contract matcher as a structured post-AST node.
	KindTopic NodeKind = "topic"

	// KindString represents string literals that need first-class tracking,
	// such as Datadog or Prometheus metric names, errors.New or fmt.Errorf messages,
	// and native HTTP route paths. It may later include HTML class names and IDs.
	// Node ID convention: `string::<usage-scenario>::<string-content-or-hash>`.
	// Example scenarios include metric, error_msg, route, html_class, and html_id.
	// EdgeEmits binds the owning function or method to the string node, consistent with KindEvent semantics.
	// In multi-repository scenarios, applyPkgName prefixes all node IDs with a repository identifier
	// to prevent collisions between identical strings from different repositories.
	KindString NodeKind = "string"

	// KindFixture represents a test-data file or golden file.
	// Node ID convention: `fixture::<file-path>`.
	// Test functions reference these files through EdgeReferences.
	KindFixture NodeKind = "fixture"

	// KindTodo represents comment markers such as TODO, FIXME, HACK, XXX, or NOTE.
	// Node ID convention: `todo::<file-path>:<line>`.
	// Metadata records the marker type, owner, due time, linked work item, and captured comment text.
	KindTodo NodeKind = "todo"

	// KindTeam represents a team or individual declared in ownership configuration such as CODEOWNERS.
	// Node ID convention: `team::<name>`.
	// Metadata field `kind` is `team` or `person` to distinguish the two.
	KindTeam NodeKind = "team"

	// KindRelease represents a release tag or version boundary.
	// Node ID convention: `release::<tag-name>`.
	// It is typically used as a query filter through node metadata like `added_in`
	// and is generally not used as an endpoint for relationship edges.
	KindRelease NodeKind = "release"

	// KindLicense represents an SPDX license identifier.
	// Node ID convention: `license::<spdx-id>`.
	// Files bind to the corresponding license through EdgeLicensedAs.
	KindLicense NodeKind = "license"

	// KindArtifact represents a non-code knowledge file listed under `artifacts` in `.gortex.yaml`.
	// This includes schema files such as SQL, Prisma, or dbt; interface specs such as OpenAPI,
	// GraphQL, or protobuf; infrastructure files such as Terraform, Kustomize, or Helm;
	// and architecture-design documents such as ADR-style Markdown files.
	// Node ID convention: `artifact::<repo-relative-path>`.
	// Metadata includes `artifact_kind` with values such as schema, api, infra, or doc;
	// `content_hash` as the file SHA256; the document title; and file size.
	// The node connects through EdgeReferences to all code symbols mentioned in the document,
	// making it easier to query architecture, interface, and configuration context from code.
	KindArtifact NodeKind = "artifact"

	// KindDoc represents a section of a Markdown document split by headings.
	// The node name is the hierarchical heading path, for example `README.md > Environment Setup > Build`.
	// Metadata `section_text` stores the section text after Markdown formatting is stripped.
	// That text is indexed into BM25 search so text queries can match the correct section precisely.
	// Node ID convention: `<file-path>::doc:<heading-path-alias>`.
	// The ID is derived from the heading path rather than the line number,
	// so local document edits and incremental reindexing keep the section ID stable.
	// The owning document file binds to the section through EdgeDefines.
	KindDoc NodeKind = "doc"

	// KindAgent represents an online coding agent in a multi-agent collaboration session.
	// It is a queryable standalone entity, distinct from ordinary transport conversations.
	// Node ID convention: `agent::<unique-id>`.
	// Metadata may include the current cursor, runtime status, pinned path, and last online timestamp.
	// Online state is transient and stored only in the in-memory registry rather than persisted into the code graph.
	// This node kind exists so tool output and query filtering can recognize and use the entity consistently.
	KindAgent NodeKind = "agent"

	// KindContractBridge represents a matched set of contract objects that links providers and consumers.
	// Supported objects include HTTP routes, gRPC or Thrift methods, and publish/subscribe topics.
	// A single node of this kind can identify one contract relationship across multiple repositories.
	// Node ID convention: `bridge::<canonical-contract-id>`.
	// Contract IDs use the standard canonical format, for example
	// `http::GET::/v1/users`, `grpc::Users::GetUser`, or `topic::kafka::orders`.
	// The bridge node can be located across the entire workspace using only that identifier.
	// Metadata includes the contract type, canonical contract key, the sorted list of participating repositories,
	// provider count, consumer count, and a cross-repository marker.
	// EdgeBridges binds the bridge node to every participating contract node.
	// Contract-bridge nodes are regenerated during each contract sync and always use the virtual file path `contracts://bridges`.
	// The system can clean all old bridge nodes in one file-scope cleanup operation before recreating them.
	KindContractBridge NodeKind = "contract_bridge"
)
