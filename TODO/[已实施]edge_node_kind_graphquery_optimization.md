# EdgeKind, NodeKind, and GraphQuery Optimization Plan

> RouteDispatches note: `route_dispatches` is a query-time projection derived from `provides`; it is not persisted by parser or codeindex.

## Scope

This document records the parser and graphquery design after reviewing the
current parser contracts, language emitters, graph store, projections, and
query tests. Parser-owned classification and contract work is now implemented
incrementally; GraphQuery engine changes remain a separate follow-up.

## Implementation status

Completed in the parser package:

- `basetypes.RelationFamily` and the centralized `EdgeKind` primary-family
  table, including deterministic family expansion and coverage tests.
- Non-serialized `NodeKind` classification helpers for callable, type-like,
  value-like, member, scope, resource, and contract roles.
- A relation-neutral semantic contract matrix covering non-call relations and
  unresolved `ToNode` targets.
- Existing `testdata-parser` fixture audits continue to validate endpoint
  direction, physical path separators, canonical endpoints, duplicate edges,
  and semantic contracts for every emitted edge.

Still pending outside this parser-only change:

- Add `AllowedFamilies` to the sibling GraphQuery policy and apply it to
  forward, reverse, projected, and bidirectional traversal.
- Generalize seed relation matching and exact relation-site matching while
  keeping calls as the default behavior.
- Add structured non-execution relation context to GraphQuery results.
- Measure broad family-query fanout, state count, unresolved traversal, and
  memory impact before enabling it by default.

Parser-scope phase status:

- Completed: freeze/table-test the edge contract and relation-family mapping.
- Completed: add non-serialized NodeKind and EdgeKind classification helpers.
- Completed: audit language emitters, update semantic edge sites, and add
  testdata/parser integration coverage.
- Pending: GraphQuery policy, traversal, relation-context, and performance work
  listed below; those changes belong to the sibling GraphQuery module.

详细实施步骤、兼容策略、测试矩阵和性能验收见：
`TODO/GraphQuery模块详细实施方案.md`。

## Current assessment

### EdgeKind

`EdgeKind` already contains useful atomic semantics. It must not be collapsed
into one generic relation or into a small set of language-specific values.
Different edges have different direction, endpoint, confidence, and traversal
meaning. In particular:

- `calls` is execution dispatch.
- `instantiates` is object/type creation.
- `reads` and `writes` are access facts.
- `extends`, `implements`, `composes`, and `aliases` are type relations.
- `defines`, `contains`, `member_of`, and `param_of` are structural relations.
- `value_flow`, `arg_of`, and `returns_to` are data-flow relations.
- `provides`, `consumes`, `emits`, `listens_on`, and route/topic relations are
  contract or event relations.
- imports, database, configuration, infrastructure, ownership, coverage, and
  history relations are domain-specific facts.

The parser should therefore converge on semantic meaning, not on one edge
name. Language differences should be represented by endpoint kind, metadata,
confidence, and origin rather than by inventing alternate names for the same
fact.

### NodeKind

`NodeKind` currently mixes several independent dimensions: source symbols,
scope objects, external resources, contracts, infrastructure objects, and
observability or audit objects. Removing these kinds would lose useful graph
information. The main problem is that callers repeatedly hard-code groups such
as `function/method` or `type/interface`.

The preferred direction is to retain stable atomic `NodeKind` values and add
classification helpers or metadata for:

- domain: code, data, contract, configuration, infrastructure, history;
- role: carrier, callable, type, member, value, resource, document;
- scope: repository, package, file, type, callable, local;
- resolution: resolved, unresolved, synthetic, virtual;
- searchability: normal symbol, auxiliary object, hidden implementation node.

These dimensions must not be encoded by changing the node kind string.

## Proposed semantic contract

Every parser-produced edge should satisfy a machine-checkable contract:

| Field | Required rule |
| --- | --- |
| Direction | Document the subject and object, never infer it from language syntax later. |
| From | Must be the node that owns or performs the relation. |
| To | Must be produced by a complete `ToNode`; unresolved targets retain their semantic kind. |
| Endpoint kinds | Define allowed source and target families for each edge kind. |
| Origin | Distinguish AST fact, semantic resolution, LSP, generated projection, and heuristic inference. |
| Confidence | Reflect evidence quality; it must not be used to encode relation type. |
| Metadata | Store positions, aliases, argument positions, subtype, and language-specific evidence. |
| Duplication | The same logical relation must have one canonical persisted edge. |

Examples:

- `implements`: implementation type -> interface; unresolved target remains
  `KindInterface`.
- `extends`: derived type -> base type; unresolved target remains `KindType`.
- `member_of`: member -> owner; it is not interchangeable with `defines`.
- `instantiates`: caller -> instantiated type. If a constructor symbol is
  known, an additional `calls` edge to the constructor is allowed.
- `reads`/`writes`: executable owner -> value, field, column, or config node;
  assignment direction must not be represented as a generic reference.

## Relation families

Add a derived classification API in `parser/basetypes`; do not add a second
serialized edge vocabulary:

```go
type RelationFamily string

const (
    RelationStructural   RelationFamily = "structural"
    RelationExecution    RelationFamily = "execution"
    RelationAccess       RelationFamily = "access"
    RelationType         RelationFamily = "type"
    RelationDataFlow     RelationFamily = "data_flow"
    RelationContract     RelationFamily = "contract"
    RelationConfiguration RelationFamily = "configuration"
    RelationDatabase     RelationFamily = "database"
    RelationInfrastructure RelationFamily = "infrastructure"
    RelationAnalysis     RelationFamily = "analysis"
)

func EdgeKindFamily(kind EdgeKind) RelationFamily
func EdgeKindsForFamilies(families []RelationFamily) []EdgeKind
```

The exact membership table must be centralized and table-tested. A family is a
query convenience, not a replacement for `Edge.Kind`. Domain-specific kinds
may belong to more than one view only when the mapping is explicitly
documented; otherwise each edge has one primary family.

Recommended initial mapping:

- structural: imports, re-exports, contains, defines, member_of, param_of,
  annotated;
- execution: calls, instantiates, spawns, executes_process, framework_entry,
  route_dispatches, overrides;
- access: reads, writes, reads_config, writes_config, reads_env, uses_env,
  reads_col, writes_col, accesses_field;
- type: implements, extends, composes, aliases, typed_as, returns;
- data_flow: captures, sends, recvs, value_flow, arg_of, returns_to;
- contract: provides, consumes, matches, bridges, emits, listens_on,
  produces_topic, consumes_topic, tests, covered_by;
- analysis: owns, authored, licensed_as, similar_to, semantically_related,
  co_change, and cross-repository analysis relations;
- configuration/database/infrastructure: the corresponding dedicated edge
  kinds not already assigned a more precise access or contract meaning.

Before implementation, resolve the overlap policy for `returns`, `typed_as`,
and `depends_on`. The recommendation is to keep one primary family and expose
specialized predicates for secondary views rather than returning duplicate
edges.

## GraphQuery design

### Policy

Extend `Policy` with a family selector while preserving exact kind filtering:

```go
AllowedKinds    []basetypes.EdgeKind
AllowedFamilies []basetypes.RelationFamily
```

Recommended behavior:

1. Empty selectors allow all eligible edges.
2. `AllowedKinds` selects exact kinds.
3. `AllowedFamilies` expands to exact kinds through the centralized mapping.
4. When both are present, use their union for compatibility and document it.
5. Projections must pass through the same selector after projection.
6. Unknown family values produce no extra edges and should be diagnosable in
   validation code, not silently treated as all edges.

The query result should continue to expose the original atomic `Edge.Kind` so
clients can explain why a path exists.

### Forward and reverse search

The existing `GraphView.Outgoing` and `Incoming` already support arbitrary
`AllowedKinds`; the traversal core is therefore reusable. The implementation
work should establish one shared traversal contract:

- forward follows `edge.From -> edge.To`;
- reverse reads incoming edges but returns paths in source-to-sink order;
- both directions use identical filtering, confidence, speculative-edge,
  projection, fanout, depth, state, cycle, and cancellation rules;
- unresolved endpoints remain traversable when stored as valid canonical IDs;
- the returned edge sequence must align one-for-one with adjacent nodes;
- reverse traversal must preserve the original edge objects and only reverse
  their order, never swap `From` and `To` in the result.

The current reverse path behavior follows this model. New tests should make it
explicit for every family rather than relying only on call edges.

### Bidirectional search

The bidirectional implementation currently keeps one best path per visited node
on each side. That is sufficient for best/shortest pair queries, but it can
discard a better final path when multiple prefixes reach the same meeting node
under different edge-family or confidence combinations. The follow-up design
should:

- keep the best prefix according to the selected return mode and deterministic
  tie-breaker;
- ensure the combined path honors the global depth and state budgets;
- propagate truncation from either frontier;
- apply the same family selector independently to both frontiers;
- test mixed paths such as `provides -> route_dispatches -> calls`,
  `implements -> overrides -> calls`, and `writes -> value_flow -> arg_of`.

`ReturnTopPaths` should use path enumeration and retain multiple distinct node
and edge sequences up to `MaxPaths`; it must not collapse paths solely because
their endpoints match.

## Calls-only restrictions to remove

The following upper-layer behaviors are intentionally call-specific today and
must be separated from general graph traversal:

1. `SeedResolver.resolveCallerCalls` scans only `EdgeCalls`. Add an explicit
   seed relation policy with a default of calls. A seed query must opt into
   `instantiates`, access, type, contract, or data-flow relations instead of
   guessing that every outgoing edge is a callable target.
2. `exactCallSiteMatch` checks only calls. Rename the abstraction to exact
   relation-site matching and accept the configured relation set. Keep the
   default behavior unchanged for call-site queries.
3. `Callers` and `Callees` context fields should remain execution-only. Add
   generic incoming/outgoing relations or structured fields for type, access,
   data-flow, contract, and structural context; do not mix unrelated edges
   into `Callers` or `Callees`.
4. Route and dispatch projectors currently cover selected relation patterns.
   Their generated edges must use the same family filtering and provenance
   rules as persisted edges.
5. Documentation and tests currently use mostly `EdgeCalls`. Add a relation-
   neutral test matrix covering calls, instantiates, reads, writes, extends,
   implements, member_of, provides, route dispatch, value_flow, arg_of, and
   returns_to.

## Parser convergence rules

For each language, audit every node and edge emission site with this checklist:

- Is the emitted node kind the semantic kind, rather than a fallback chosen by
  unresolved status?
- Is the edge direction identical across languages?
- Is construction represented by `instantiates`, with optional constructor
  `calls`, rather than replacing one with the other?
- Are interface targets `KindInterface` and base-class targets `KindType`?
- Are fields, locals, parameters, and enum members distinguished consistently?
- Are all edge targets created through `ToNode` and the normal context-aware
  preparation path?
- Are duplicates from AST, semantic enrichment, and projection removed by one
  logical edge identity?
- Are speculative and unresolved relations explicitly marked?

Do not normalize language-specific syntax into a generic node kind when the
semantic distinction is recoverable. When it is not recoverable, use the least
specific valid kind and record the uncertainty in origin/confidence metadata.

## Implementation phases

1. **Completed** — Freeze and table-test the edge contract and relation-family mapping.
2. **Completed** — Add node and edge classification helpers without changing serialized values.
3. **Pending (GraphQuery)** — Add `AllowedFamilies` and relation-filter tests for forward, reverse, and
   bidirectional queries.
4. **Pending (GraphQuery)** — Generalize seed relation matching while keeping calls as the default.
5. **Pending (GraphQuery)** — Add structured symbol context for non-execution relations.
6. **Completed for parser scope** — Audit language emitters and update only semantically incorrect edge/node
   kinds; preserve constructor dual-edge semantics.
7. **Completed for parser scope** — Update documentation, golden testdata expectations, and integration tests.
8. **Pending (GraphQuery)** — Measure fanout, state count, unresolved-edge traversal, and memory use before
   and after enabling broad relation-family queries.

## Acceptance criteria

- No existing atomic edge or node kind is renamed only to simplify querying.
- A family query can traverse every supported relation in both directions.
- Exact kind queries remain deterministic and backward-compatible.
- Reverse paths are source-to-sink ordered with correct edge alignment.
- Mixed-family paths work in forward, reverse, and bidirectional modes.
- Seed resolution is configurable and does not confuse reads, membership, or
  type relations with calls by default.
- Parser tests verify endpoint kinds, direction, unresolved targets, origin,
  and duplicate behavior for each supported language.
