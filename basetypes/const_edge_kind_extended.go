package basetypes

const (
	// EdgeCaptures links a closure node to an external variable or identifier it captures.
	EdgeCaptures EdgeKind = "captures"

	// EdgeSpawns marks an edge generated when a function starts an asynchronous task.
	// It applies to goroutines, async functions, promises, worker pools, and similar patterns.
	// It is generated separately from EdgeCalls so queries can filter by call type.
	// Metadata mode values include goroutine, async, promise, and worker_pool.
	EdgeSpawns EdgeKind = "spawns"

	// EdgeSends and EdgeRecvs represent send and receive relations between code and channel-like variables.
	// The actual channel type can be queried through the variable's EdgeTypedAs edge.
	EdgeSends EdgeKind = "sends"
	EdgeRecvs EdgeKind = "recvs"

	// EdgeQueries links code to the database table it queries.
	// Parsing priority: string SQL literals using basic text matching, then ORM models using structured parsing.
	EdgeQueries EdgeKind = "queries"

	// EdgeReadsCol and EdgeWritesCol capture reads and writes at the database column level.
	// If a concrete column cannot be parsed, the relation falls back to the table-level EdgeQueries edge.
	EdgeReadsCol  EdgeKind = "reads_col"
	EdgeWritesCol EdgeKind = "writes_col"

	// EdgeReadsConfig and EdgeWritesConfig capture read and write relations between code and configuration items.
	// This includes environment variables, Viper config, K8s config maps, secrets, and struct-tag-based configuration.
	EdgeReadsConfig  EdgeKind = "reads_config"
	EdgeWritesConfig EdgeKind = "writes_config"

	// Capability edges are higher-level semantic edges synthesized from existing relations to model business capabilities uniformly.
	// They do not require per-language adaptation and can be queried directly by capability dimension.

	// EdgeReadsEnv links a function or method to the environment variables it reads.
	// The target node is a standard environment variable node of type KindConfigKey with ID `cfg::env::<name>`.
	// That same node is also referenced by infrastructure-side EdgeUsesEnv edges.
	// Reverse traversal of this edge quickly finds all code that reads a given environment variable.
	// Any EdgeReadsConfig edge targeting an environment variable node also generates this edge.
	EdgeReadsEnv EdgeKind = "reads_env"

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

	// EdgeTogglesFlag links a function to the feature flags it reads, modifies, or registers.
	// Metadata op values are read, write, and register.
	EdgeTogglesFlag EdgeKind = "toggles_flag"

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

	// EdgeGeneratedBy links a generated file to its source definition file.
	// Supported contract-source types include proto, GraphQL, and OpenAPI.
	// Detection uses code-generation comments, directory ownership rules, and Go `go:generate` directives.
	EdgeGeneratedBy EdgeKind = "generated_by"

	// EdgeDependsOnModule links a file, package, or import statement to its module node.
	// Each import statement generates one such edge, enabling aggregation by package dimension.
	EdgeDependsOnModule EdgeKind = "depends_on_module"

	// EdgePackageWorkspaceMember links a package-manager workspace root node to each child package beneath it.
	// A package workspace is a project layout where one root config manages multiple child packages:
	// npm or yarn workspaces in root package.json,
	// pnpm package lists in pnpm-workspace.yaml,
	// and Cargo [workspace] members in root Cargo.toml all belong to this category.
	// The source node is a virtual workspace root node in the format `pkgws::<ecosystem>::<root dir>`.
	// The target node is the child package manifest file node.
	// During indexing, wildcard paths such as packages/* are expanded against the filesystem,
	// and a separate edge is generated for each actual child directory.
	//
	// This workspace concept belongs to the package manager itself and is independent of the graph-level Node.WorkspaceID.
	// The relation is derived statically from config files with confidence ast_resolved.
	EdgePackageWorkspaceMember EdgeKind = "package_workspace_member"

	// EdgeOwns links a team to the files or directories it owns, based on CODEOWNERS data.
	// Directory-level ownership is automatically expanded into per-file relations.
	EdgeOwns EdgeKind = "owns"

	// EdgeAuthored links a person or team to the code node they last modified.
	// Edge metadata includes the commit hash and timestamp.
	// Person nodes use KindTeam and are marked as person via metadata MetaKind.
	EdgeAuthored EdgeKind = "authored"

	// EdgeCoveredBy links a function or method to its corresponding test case, with coverage recorded in metadata.
	// This is the reverse relation of EdgeTests and is distinguished by coverage metrics.
	EdgeCoveredBy EdgeKind = "covered_by"

	// EdgeAliases links a type alias to its original base type.
	// It is different from EdgeExtends, which represents new types or inheritance.
	// Tools can use this distinction to calculate impact precisely.
	EdgeAliases EdgeKind = "aliases"

	// EdgeComposes links a type to other types it embeds, composes, or mixes in.
	// Examples include Go struct embedding, Rust trait constraints, and Python multiple inheritance.
	// Its semantics are independent from EdgeExtends, which represents new-type definitions, class inheritance, or interface extension.
	EdgeComposes EdgeKind = "composes"

	// EdgeOverrides links a subclass or implementation method to the parent or interface method it overrides.
	// This is a **method-level** relation, distinct from interface implementation (EdgeImplements)
	// and type-level inheritance hierarchy (EdgeExtends).
	// When a subclass declares a method with the same signature as its parent,
	// this edge is generated alongside EdgeExtends or EdgeImplements.
	// Confidence tiers:
	// lsp_resolved: confirmed by the language server;
	// ast_resolved: parent and child are in the same compilation unit and can be resolved statically;
	// ast_inferred: inferred only from method names without confirmed parent information.
	EdgeOverrides EdgeKind = "overrides"

	// EdgeLicensedAs links a file to its corresponding SPDX open-source license.
	// It first reads license markers from the file header and otherwise falls back to the repository root LICENSE declaration.
	EdgeLicensedAs EdgeKind = "licensed_as"

	// Lightweight code property graph data-flow base relations.
	// These edges build a data dependency layer on top of the call graph,
	// allowing agents to trace data flow through graph traversal without line-by-line source inspection.
	//
	// Local variable ID rules:
	// data-flow extraction does not create a standalone graph node for every local variable.
	// Instead, it uses a virtual target ID with the format:
	//
	//   <ownerID>#local:<name>@+<offsetFromOwnerStartLine>
	//   <owning object ID>#local:<variable name>@+<relative line offset>
	//
	// The owning object ID is the node ID of the function, method, or closure containing the variable.
	// Offset = local variable line number (1-based) - owning code object's start line number, and `+` marks relative offset.
	// This keeps local variable IDs stable when the whole function moves as a block.
	// The ID changes only when edits occur above the variable definition line inside the function body.
	//
	// The system also generates a KindLocal node for each such virtual ID,
	// and links it to the owning code object with EdgeMemberOf.
	// Search indexing filters local nodes to avoid polluting normal name queries.
	// These virtual IDs are valid edge endpoints and support BFS traversal,
	// while avoiding redundant extra nodes for temporary function-local variables.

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

	// EdgeModelsTable links an ORM model type or class to the persistent table node (KindTable) it maps to.
	// Language-specific recognition rules:
	// Go: structs with gorm tags or a TableName() method
	// Python: SQLAlchemy or Django models with __tablename__ or class Meta: db_table
	// Ruby: classes extending ApplicationRecord or ActiveRecord::Base, including custom table names
	// Java: entity classes annotated with @Entity, including @Table table names
	// TypeScript: TypeORM entity classes using @Entity with an explicit table name
	//
	// This edge enables direct graph queries between models and their tables
	// without indirect inference through migrations or raw SQL.
	EdgeModelsTable EdgeKind = "models_table"

	// EdgeRendersChild links a parent component to the child component rendered in its template.
	// It supports frontend template syntaxes such as JSX, TSX, Vue, and Svelte.
	// This edge can reconstruct the component dependency tree without a global component-name search,
	// enabling quick queries such as "where is this component used" and "which child components does this page render".
	//
	// Detection is heuristic: in JSX-like syntax, capitalized tags are treated as custom components and resolved by name.
	// Lowercase tags are treated as native HTML or SVG tags and do not generate this edge, avoiding redundant noise.
	EdgeRendersChild EdgeKind = "renders_child"

	// EdgeValueFlow links a value-producing location to a value-consuming location inside the same function, method, or closure.
	// It captures internal program data dependencies such as:
	// assignment left-hand sides versus right-hand sides, range sources versus induction variables, and return values versus function symbols.
	// Because both endpoints are inside the same enclosing function, this dependency is fully resolved during extraction.
	// Source classification is ast_resolved by construction.
	EdgeValueFlow EdgeKind = "value_flow"

	// EdgeArgOf links an argument expression at a call site to the corresponding parameter of the target function.
	// It models cross-function parameter binding, with data flowing from caller argument to callee parameter.
	// The initial parsing logic matches EdgeCalls and first points to the target function.
	// In a later indexing phase, metadata arg_position is used to rewrite the destination
	// from the function ID to the concrete parameter node ID.
	EdgeArgOf EdgeKind = "arg_of"

	// EdgeReturnsTo links a called function to the variable that receives its return value at the call site.
	// For example, `x := f(...)` generates data flow from the called function to the left-hand variable of the assignment.
	// The parser first stores the owning caller ID and placeholders in metadata such as returns_to_call and call_line.
	// A later indexing phase combines this with same-caller, same-line EdgeCalls edges to rewrite the source
	// to the resolved called-function ID.
	EdgeReturnsTo EdgeKind = "returns_to"

	// Infrastructure-graph edges are generated by Kubernetes manifest, Kustomize, and Dockerfile parsers.

	// EdgeConfigures links a workload resource to a referenced ConfigMap or Secret.
	// When a Pod, Deployment, StatefulSet, DaemonSet, Job, or CronJob references config through envFrom or valueFrom,
	// this edge is generated.
	// Direction: consumer workload -> provider ConfigMap or Secret.
	// The relation is derived statically from config files with confidence ast_resolved.
	EdgeConfigures EdgeKind = "configures"

	// EdgeMounts links a K8s workload resource to the backing source of a mounted volume.
	// Volume sources include ConfigMaps, Secrets, and PersistentVolumeClaims, inferred from spec.volumes.
	// Direction: workload -> storage volume resource.
	// Unlike EdgeConfigures, this edge models filesystem-level mount relations rather than environment-variable usage.
	// The relation is derived statically from config files with confidence ast_resolved.
	EdgeMounts EdgeKind = "mounts"

	// EdgeExposes links a resource or container image to a port it exposes externally.
	// Parsed sources include:
	// K8s Service spec.ports,
	// Deployment or Pod containerPorts,
	// Ingress routing rules, and Dockerfile EXPOSE instructions.
	// The target is a virtual port node with ID:
	// port::<protocol>::<port number>
	// Supported protocols are tcp, udp, http, https, and grpc.
	// The relation is derived statically from config files with confidence ast_resolved.
	EdgeExposes EdgeKind = "exposes"

	// EdgeDependsOn records runtime and build-time dependency relations among infrastructure entities.
	// Examples include Ingress -> backend Service, Service -> selected Pod by labels,
	// Kustomize child config -> base config, Docker multi-stage builds -> parent stages or external base images,
	// and resources -> container images.
	// Direction: dependent -> dependency. The relation is derived statically from configuration with confidence ast_resolved.
	//
	// This edge is also used by dbt and SQLMesh transformation graphs to represent data-model lineage:
	// dbt models may reference other models, base data, or snapshots through ref(), and data sources through source();
	// SQLMesh models may read other models via FROM and JOIN clauses.
	// Direction remains dependent -> dependency in both cases.
	// Traversing this edge supports unified DAG analysis across infrastructure and data transformation graphs.
	// Metadata link distinguishes dependency types such as ref, source, and from.
	EdgeDependsOn EdgeKind = "depends_on"

	// EdgeUsesEnv links a K8s workload resource or Docker build stage to the environment variable config key nodes it depends on at runtime.
	// Direction: container instance -> environment variable config key.
	// Environment variable node IDs always use `cfg::env::<variable name>`,
	// matching the IDs generated by language parsers in Go, Python, Node, and others when reading environment variables.
	// This shared node ID automatically connects infrastructure-side declaration to code-side reads.
	// The relation is derived statically from config files with confidence ast_resolved.
	EdgeUsesEnv EdgeKind = "uses_env"

	// EdgeSimilarTo links two function or method nodes whose content is highly similar, marking clone or duplicated code.
	// The edge is generated by the global clone-detection pipeline:
	// each function body receives a 64-bit MinHash signature stored in node metadata clone_sig,
	// LSH is then used to screen candidate pairs, and a final Jaccard threshold keeps only true duplicates.
	//
	// This is a bidirectional symmetric relation, so both fA->fB and fB->fA are generated.
	// Traversing one side is sufficient to find all similar copies of a target node.
	// Metadata similarity stores the Jaccard similarity score in the range 0..1, and confidence follows that value.
	//
	// The relation is ast_inferred because it is based on normalized code-token statistics rather than structural facts.
	// Combined with dead-code analysis, it can identify redundant clones of active business logic.
	EdgeSimilarTo EdgeKind = "similar_to"

	// EdgeSemanticallyRelated links functions or methods that are semantically related but not near-duplicate clones.
	// EdgeSimilarTo detects direct token overlap, while this edge is generated afterward by graph diffusion smoothing:
	// if nodes A and C share a similar node B, the system combines similarity(A,B) and similarity(B,C)
	// to compute a propagated similarity.
	// This relation captures transitive semantic links such as A~B and B~C implying A~C,
	// even when the direct Jaccard score between A and C is below the clone threshold.
	// It is also symmetric and generates both fA->fB and fB->fA.
	// Metadata similarity stores the propagated similarity score in the range 0..1, and confidence follows that value.
	// Confidence is ast_inferred because the relation is statistical and smoothed over the similarity graph rather than native code structure.
	// If two nodes already have a direct EdgeSimilarTo relation, this edge is not generated again.
	EdgeSemanticallyRelated EdgeKind = "semantically_related"

	// EdgeCoChange links file nodes (KindFile) that show logical coupling in Git history.
	// The relation is inferred when files are frequently modified together in the same commit.
	// It can reveal hidden couplings that are not visible in the import graph,
	// such as handlers and tests, structs and serializers, or table definitions and migration scripts.
	// Even without direct code imports, these files can still be identified as coupled.
	// The edge is generated by the co-change analysis flow, either proactively or on demand:
	// the system parses `git log --name-only`, counts co-occurrence frequencies, and computes coupling strength with a cosine-style metric.
	// This is a bidirectional symmetric relation, so both fA->fB and fB->fA are generated.
	// Metadata count stores how many commits modified both files; score and confidence store the coupling strength in the range 0..1.
	// Confidence is ast_inferred because the relation is based on Git history statistics rather than source-code structure.
	EdgeCoChange EdgeKind = "co_change"

	// EdgeCrossRepoCalls is a cross-repository specialized edge generated by the parser's cross-repository relation detection flow.
	// When the two endpoints of a base edge such as call, implementation, or inheritance belong to different repositories,
	// the system keeps the original base edge and also generates a parallel cross-repository edge of the corresponding specialized type,
	// while enabling the original edge's CrossRepo marker.
	// This specialized type supports direct traversal of cross-repository calls and inheritance topology
	// without inspecting repository prefixes on each endpoint.
	// Start and end nodes, file path, line numbers, parse source, confidence, and other attributes remain aligned with the base edge.
	// Resolution tier is inherited as well: LSP-confirmed calls keep lsp_resolved, and structure-level implementations or inheritance keep ast_resolved.
	// The generation logic is idempotent, de-duplicating new edges by identity.
	// It also supports incremental indexing, removing all corresponding edges from both endpoint nodes when a file is cleaned,
	// ensuring no stale cross-repository edge data remains after re-indexing.
	EdgeCrossRepoCalls EdgeKind = "cross_repo_calls"

	// EdgeCrossRepoImplements is the cross-repository implementation edge.
	EdgeCrossRepoImplements EdgeKind = "cross_repo_implements"

	// EdgeCrossRepoExtends is the cross-repository inheritance edge.
	EdgeCrossRepoExtends EdgeKind = "cross_repo_extends"
)
