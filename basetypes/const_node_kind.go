package basetypes

type NodeKind string

const (
	KindFile      NodeKind = "file"
	KindPackage   NodeKind = "package"
	KindFunction  NodeKind = "function"
	KindMethod    NodeKind = "method"
	KindType      NodeKind = "type"
	KindInterface NodeKind = "interface"
	KindVariable  NodeKind = "variable"
	KindImport    NodeKind = "import"
	KindContract  NodeKind = "contract"

	KindGRPC NodeKind = "grpc"

	// KindField represents a struct field, class property, or record member.
	// In other words, it covers members that can be accessed as `owner.field`.
	// Node ID convention: `<file>::<owner>.<field>`.
	// EdgeMemberOf binds the field to its owning type.
	// For backward compatibility, languages that historically classified class properties as KindVariable
	// such as TypeScript and PHP keep their existing behavior.
	// KindField is used specifically by languages such as Go, Rust, Java, and C#,
	// which previously emitted only type-reference relationships from fields.
	KindField NodeKind = "field"
	// Coverage kinds: node kinds related to coverage-style extraction.
	// Whether each kind is emitted is controlled independently by
	// `.gortex.yaml` under `index.coverage.<domain>.enabled`.
	// The parser registers a kind when it is first used; the registration
	// rules are intentionally permissive because all defined kinds are valid.
	// If a domain is disabled, the system simply stops emitting that node kind
	// instead of breaking the extraction pipeline.
	// KindParam represents a single function or method parameter.
	// Node ID convention: `<function-id>#param:<param-name>`.
	// EdgeParamOf binds the parameter node to its owning function.
	// EdgeTypedAs binds the parameter to its declared type.
	// This kind is only emitted when `index.function_shape.enabled` is enabled.
	KindParam NodeKind = "param"

	// KindClosure represents an anonymous function or lambda defined inside an outer function.
	// Node ID convention: `<file>::<outer-function>#closure@<line>`.
	// Calls, reads, and writes inside the closure belong to the closure node
	// rather than to the outer function.
	// EdgeMemberOf points to the outer function that owns the closure.
	// EdgeCaptures lists the outer variables captured by the closure.
	KindClosure NodeKind = "closure"

	// KindLocal represents a local variable inside a function body.
	// This includes variables declared by `x := ...`, `var x = ...`,
	// range clauses, type-switch clauses, and `for` initializer statements.
	// Node ID convention: `<owner-id>#local:<name>@+<relative-line-offset>`.
	// The `+` prefix means the number is a relative line offset, which keeps
	// the ID stable even if the outer function moves in the file.
	// EdgeMemberOf binds the local variable to its owning function or method.
	// Based on the shouldIndexForSearch rules, KindLocal nodes are excluded
	// from the BM25 search index to avoid flooding name searches with common
	// locals like `err`, `data`, `n`, or `i`.
	// Data-flow analysis such as `flow_between` or `taint_paths` still uses
	// edges like EdgeValueFlow, EdgeArgOf, and EdgeReturnsTo that point to
	// local-variable nodes. Callers that need locals can filter by node kind.
	KindLocal NodeKind = "local"

	// KindBuiltin represents a language builtin, such as a builtin function, type, or constant.
	KindBuiltin NodeKind = "builtin"

	// KindConstant distinguishes constants, iota, top-level immutable bindings,
	// and language-specific constant declarations from the older KindVariable bucket.
	// Existing variable nodes are reclassified on the next indexing pass while
	// preserving their node IDs.
	KindConstant NodeKind = "constant"

	// KindEnumMember represents a single member inside an enum type.
	// Node ID convention: `<file>::<enum-type>.<member-name>`.
	// EdgeMemberOf points to the enum type that owns the member.
	KindEnumMember NodeKind = "enum_member"

	// KindGenericParam represents a type parameter declared by a function or type.
	// Node ID convention: `<owner-id>#tparam:<param-name>`.
	KindGenericParam NodeKind = "generic_param"

	// KindConfigKey represents a configuration key such as an env var, viper
	// path, CLI flag, struct-tag-driven field, or k8s ConfigMap entry.
	// ID convention: `cfg::<source>::<dotted.path>`. Source:
	// env|viper|flags|k8s_cm|k8s_secret|struct_tag.

	// KindModule represents an external dependency module identified uniquely
	// by the triple `(ecosystem, name, version)`.
	// Multiple imports of the same module reuse the same node.
	// Node ID convention: `module::<ecosystem>::<module-name>@<version>`.
	// Supported ecosystems include go, npm, pypi, cargo, maven, composer, gem, hex, and nuget.
	KindModule NodeKind = "module"

	// KindTable represents a database table.
	// The node ID uses the unified ToNode format, with PkgName storing the SQL dialect
	// and QualName storing `schema.table`.
	// Data sources are prioritized as migration scripts, ORM models, then SQL strings.
	KindTable NodeKind = "table"

	// KindColumn represents a database table column.
	// The node ID uses the unified ToNode format, with PkgName storing the SQL dialect,
	// TypeName storing the owning table, and QualName storing `schema.table.column`.
	// EdgeMemberOf points to the table that owns the column.
	KindColumn NodeKind = "column"

	// KindConfigKey represents a configuration key name, including environment variables,
	// Viper configuration paths, CLI arguments, struct-tag-mapped fields,
	// and K8s configuration entries.
	// Node ID convention: `cfg::<source>::<hierarchical-path>`.
	// Supported source values are env, viper, flags, k8s_cm, k8s_secret, and struct_tag.
	KindConfigKey NodeKind = "config_key"

	// KindFlag represents a feature flag or rollout/experiment identifier.
	// Node ID convention: `flag::<provider>::<name>`.
	// Supported providers include growthbook, launchdarkly, unleash, internal, and env.
	KindFlag NodeKind = "flag"

	// KindEvent represents logs, metrics, trace fragments, full-trace names,
	// and also queue topics, channels, or subscription topics emitted by code.
	// Observability event ID convention: `event::<type>::<name>`.
	// Pub/sub-style topic ID convention: `event::pubsub::<transport>::<name>`.
	// Metadata `event_kind` may be log, metric, trace, span, or pubsub.
	// For messaging events, metadata `transport` may be nats, kafka, rabbitmq, redis,
	// socketio, eventemitter, or unknown.
	// Publishers bind through EdgeEmits, and subscribers bind through EdgeListensOn.
	KindEvent NodeKind = "event"

	// KindMigration represents a database migration unit.
	// Node ID convention: `migration::<dialect>::<version>`.
	// The node records the tables and columns it creates and also references related database objects.
	KindMigration NodeKind = "migration"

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

	// KindString represents string literals that need first-class tracking,
	// such as Datadog or Prometheus metric names, errors.New or fmt.Errorf messages,
	// and native HTTP route paths. It may later include HTML class names and IDs.
	// Node ID convention: `string::<usage-scenario>::<string-content-or-hash>`.
	// Example scenarios include metric, error_msg, route, html_class, and html_id.
	// EdgeEmits binds the owning function or method to the string node, consistent with KindEvent semantics.
	// In multi-repository scenarios, applyPkgName prefixes all node IDs with a repository identifier
	// to prevent collisions between identical strings from different repositories.
	KindString NodeKind = "string"

	// KindResource represents a Kubernetes resource object.
	// This includes deployments, services, config maps, secrets, routes,
	// cron jobs, stateful sets, daemon sets, jobs, replica sets,
	// service accounts, roles, role bindings, cluster roles,
	// cluster role bindings, namespaces, persistent volumes, and persistent volume claims.
	// Node ID convention: `k8s::<resource-kind>::<namespace>::<resource-name>`.
	// If the manifest omits a namespace, the underscore `_` is used as the default placeholder.
	// Metadata includes API version, namespace, and captured label information.
	// These nodes are extracted by the YAML parser based on `apiVersion` and `kind`.
	KindResource NodeKind = "resource"

	// KindKustomization represents a Kustomize overlay.
	// Each `kustomization.yaml` or `kustomization.yml` file in the repository maps to one node of this kind.
	// Node ID convention: `kustomize::<directory-path>`, where the path is relative to the repository root.
	// Resources, bases, components, and patch files connect through relationship edges:
	// EdgeDependsOn describes overlay-to-base dependencies, and EdgeReferences describes referenced resource files.
	KindKustomization NodeKind = "kustomization"

	// KindImage represents either a container image or an image asset.
	// The two cases are distinguished by ID prefix and metadata.
	// Container images come from Dockerfile `FROM` instructions, including external base images
	// and multi-stage build stages, as well as Kubernetes container configuration.
	// Image assets are emitted by multimodal parsers that read image files.
	// Node ID conventions:
	//   external or registry image: `image::<image-name>:<tag>`, defaulting to `latest` when omitted
	//   Dockerfile build stage image: `image::stage::<file-path>::<stage-name>`
	//   image asset file: `image::asset::<file-path>`
	// Container-image metadata includes repository, digest, and runtime platform.
	// Asset-file metadata includes format, width, height, file size, and hash,
	// and marks `asset_kind` as `image`.
	KindImage NodeKind = "image"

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

	// KindMacro represents a C/C++ preprocessor macro defined with `#define`.
	// It covers both object-like macros such as `#define PI 3.14`
	// and function-like macros such as `#define SQ(x) ((x)*(x))`.
	// Node ID convention: `<file-path>::<macro-name>`.
	// Metadata `macro_kind` is `object` or `function`.
	// Function-like macros also record `params` and `replacement` in metadata.
	// EdgeDefines points to the source file that defines the macro.
	// Function-like macros also use EdgeCalls to bind symbols referenced inside
	// the replacement text so hidden call relationships can be reconstructed after expansion.
	// For example, `SQ(2)` links to the macro node, and analysis can continue through the calls inside the macro body.
	KindMacro NodeKind = "macro"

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
