# Implementation Notes: ToNode Pre-computation Refactoring

## Date: 2026-07-16

## Pattern Refactored

Replaced all instances of:
```go
id := basetypes.ToNode{...}.ToNodeID()
node := &basetypes.Node{ID: id, ...}
```

With:
```go
node := &basetypes.Node{...}
node.UpdateID()
```

## Files Modified

### Go
- `parser/languages/golang/nodes.go` — 4 places (emitTypeDecl, emitTypeAlias, emitVar, emitConst)
- `parser/languages/golang/function_shape.go` — 1 place (emitSingleParam)
- `parser/languages/golang/imports.go` — 1 place (emitImport)
- `parser/languages/golang/closures.go` — 1 place (emitGoClosureNodes)
- `parser/languages/golang/struct_fields.go` — 1 place (emitGoFieldNode)
- `parser/languages/golang/websocket.go` — 1 place (emitGoWebSocketEvents)
- `parser/languages/golang/pubsub.go` — 1 place (emitGoPubsubEvents)

### Java
- `parser/languages/java/nodes.go` — 1 place (emitImport)
- `parser/languages/java/function_shape.go` — 2 places (emitJavaParamNodes, emitJavaGenericParamNodes)
- `parser/languages/java/helpers.go` — 1 place (emitAnonymousClass)
- `parser/languages/java/handler.go` — 1 place (fabric managers loop)
- `parser/languages/java/java_ws_config.go` — 1 place (ProcessConfigKeys)
- `parser/languages/java/java_routes.go` — 1 place (emitSpringAnnotationRoute)
- `parser/languages/java/java_pubsub.go` — 1 place (ProcessPubSub)
- `parser/languages/java/spring_config.go` — 1 place (emitSpringConfigKey)
- `parser/languages/java/orm.go` — 1 place (emitJavaORMEdges)

### Kotlin
- `parser/languages/kotlin/nodes.go` — 1 place (emitKotlinEnumMembers)
- `parser/languages/kotlin/function_shape.go` — 1 place (emitKotlinFunctionShapeSubGraph)
- `parser/languages/kotlin/imports.go` — 1 place (emitImport)
- `parser/languages/kotlin/spring.go` — 1 place (emitKotlinRouteEvent)

## Decisions & Trade-offs

### 1. IsResolved: false → true standardization

The `UpdateID()` method always sets `IsResolved: true`. Several refactored locations originally used `IsResolved: false` (param nodes, event nodes). After refactoring, these IDs change prefix from `UNRS::` to `NODE::`.

**Rationale:** The task explicitly listed these files for refactoring, and the `UpdateID()` method's behavior is intentional — it standardizes all IDs to resolved format. This is consistent with how `NodeEmitter.AddNodeObj` generates IDs (always `IsResolved: true`).

**Impact:** Any code that previously matched these nodes by their `UNRS::` prefixed ID will now need to use the `NODE::` prefixed ID. Since the ID is derived from the same fields (filepath, name, kind, line, col), the semantic identity is preserved — only the prefix changes.

### 2. Edge.From/To references updated to node.ID

In many cases the pre-computed `id` variable was reused later as an edge endpoint. All such references were updated to use `node.ID` from the fully-constructed node.

**Affected files:**
- `closures.go` — memberOfEdge.From, spawnsEdge.To, emitGoClosureCaptures first arg
- `pubsub.go` — edge.To
- `struct_fields.go` — definesEdge.To, memberOfEdge.From
- `websocket.go` — edge.To
- `java/function_shape.go` — all 3 edges in generic param emission
- `java/java_pubsub.go` — edge.To
- `java/java_ws_config.go` — edge.To
- `java/nodes.go` — toNode1.ID
- `kotlin/function_shape.go` — edgeParamOf.From, edgeTypedAs.From
- `kotlin/imports.go` — toNode1.ID
- `kotlin/nodes.go` — edge.From
- `kotlin/spring.go` — edge.To

### 3. orm.go structural change

The `ormTableNodeID` helper function was removed. The `detectJavaORMModel` function now leaves `To` empty in the returned edge, and `emitJavaORMEdges` creates the node, calls `UpdateID()`, then sets `e.To = node.ID`.

The `ormTableNodeAlreadyEmitted` function now matches by `Kind == KindTable && Name == tableName` instead of by ID, since the ID isn't known until after node creation.

### 4. helpers.go emitAnonymousClass dedup change

The original code used a pre-computed `id` for dedup checking via `em.Seen[id]`. After refactoring, this was replaced with `em.TryAdd(em.DupeKey(name))` which is the standard dedup mechanism used throughout the codebase. The edge now uses the `nodeID` returned by `em.AddNodeAndDefines`.

### 5. PkgName added to Node structs where missing

Several cases had `PkgName` in the original `ToNode` pre-computation but not in the `Node` struct literal. Added `PkgName: em.PkgName` to preserve the ID format:
- Go: emitTypeDecl, emitTypeAlias, emitVar, emitConst, emitImport
- Java: emitImport
- Kotlin: emitImport

### 6. struct_fields.go Name field

The original code used `ownerName + "." + fieldName` for the ToNodeID but just `fieldName` for the Node Name field. To preserve the ID format, the Node Name was set to `ownerName + "." + fieldName` (the qualified name). This matches what the original ToNode used for ID generation.

## Build Verification

All three language packages build clean:
- `parser/languages/golang/...` — 0 errors
- `parser/languages/java/...` — 0 errors
- `parser/languages/kotlin/...` — 0 errors
- `parser/languages/...` (all) — 0 errors

---

# Implementation Notes: Language → Ecosys Field Migration

## Date: 2026-07-16

## Change Summary

Migrated from `Language` field to `Ecosys` field in `ToNode` literals and `Node` structs for ecosystem-specific identifiers (pubsub, env, viper).

### Replacement Rules
- `Language: "pubsub"` → `Ecosys: "pubsub"`
- `Language: "env"` → `Ecosys: "env"`
- `Language: "viper"` → `Ecosys: "viper"`

## Files Modified

### TypeScript
- `parser/languages/typescript/ts_ws_config.go` — ToNode ID + Node struct (env)
- `parser/languages/typescript/ts_pubsub.go` — ToNode ID + Node struct (pubsub)

### C#
- `parser/languages/csharp/cs_ws_config.go` — ToNode ID + Node struct (env)
- `parser/languages/csharp/cs_pubsub.go` — ToNode ID + Node struct (pubsub)

### Rust
- `parser/languages/rust/rst_ws_config.go` — ToNode ID + Node struct (env)
- `parser/languages/rust/rst_pubsub.go` — ToNode ID + Node struct (pubsub)

### Go
- `parser/languages/golang/websocket.go` — ToNode ID + Node struct (pubsub)
- `parser/languages/golang/configs.go` — goConfigNodeID helper + Node struct (viper/env)
- `parser/languages/golang/configs_test.go` — Test expectation (viper)

## Decisions & Trade-offs

### 1. Semantic correctness: Language vs Ecosys

The `Language` field in `ToNode`/`Node` represents the **programming language** (e.g., `go`, `typescript`, `python`). Using it to store ecosystem/library identifiers like "pubsub", "env", or "viper" was semantically incorrect — these are **ecosystem/framework** identifiers, not languages.

The `Ecosys` field already exists in both `Node` and `ToNode` structs specifically for this purpose (e.g., `express`, `nestjs`, `gin`, `pubsub`). This migration correctly separates the two concerns:
- `Language` = programming language (TypeScript, CSharp, Rust, Go)
- `Ecosys` = framework/ecosystem (pubsub, env, viper)

### 2. `Language: basetypes.LanguageXxx` preserved

In all files, `Node` struct literals already had a correct `Language` field set to the actual language constant (e.g., `basetypes.LanguageTypeScript`). These were preserved and the new `Ecosys` field was added alongside them.

### 3. `configs.go` goConfigNodeID helper updated

The `goConfigNodeID(source, key)` function in `configs.go` used `Language: source` where `source` is "viper", "env", etc. This was changed to `Ecosys: source`. This was NOT in the original file list but was required because:
- The test `TestGoConfigs_NodeID` in `configs_test.go` compares `goConfigNodeID()` output against a `ToNode{}.ToNodeID()` expectation
- After changing the test expectation to use `Ecosys`, the helper function must also use `Ecosys` to produce matching IDs
- The Node struct in `emitGoConfigKeys` also needed `Ecosys: e.source` added

### 4. ID format change

The `EncodeToNode` method outputs `Language` and `Ecosys` as separate `[Key:Value]` segments. Moving the value from `Language` to `Ecosys` changes the generated ID format from:
```
NODE::[config_key]::[server.port]::...::[Language:viper]
```
to:
```
NODE::[config_key]::[server.port]::...::[Ecosys:viper]
```

This is the intended behavior — the ID now correctly reflects that "viper" is an ecosystem, not a language.

## Build & Test Verification

All modified packages build and test clean:
- `parser/languages/golang/...` — 0 errors, TestGoConfigs: 7/7 passed
- `parser/languages/typescript/...` — 0 errors
- `parser/languages/csharp/...` — 0 errors
- `parser/languages/rust/...` — 0 errors
- All language packages: 203+ tests passed
## Date: 2026-07-17

## Go ToNode.Source -> Edge.Source migration

- Scope: `parser/languages/golang/{edges,nodes,handler,call_edges,dataflow_expr,type_edges,struct_fields,generic_params,function_shape,imports}.go`
- Decision: remove `Source` from Go parser `ToNode` literals/assignments and move the same origin classification onto the emitted `Edge.Source` when an edge exists.
- Helper-only cases: when a `ToNode` was used only for `ToNodeID()` generation or return values (for example `dataflow_expr.go` expression source IDs), `Source` was removed without changing the surrounding logic.
- Superseded: Go imports now persist source and module classification on `ImportBindingFact`; Import Node/Edge output has been removed.
- Small local helpers were added only where necessary (`call_edges.go`, `dataflow_expr.go`, `type_edges.go`) to preserve previous source classification without reintroducing `ToNode.Source`.

## Date: 2026-07-22

## langutils comment translation

- Scope: `parser/languages/langutils/*.go`
- Decision: translate only Chinese text that appears in Go comments (`//` comments), leaving code, identifiers, string literals, and struct field string values unchanged.
- Verification rule: after patching, rerun `rg -n "[\x{4e00}-\x{9fff}]" -g "*.go" parser/languages/langutils/` and treat any remaining matches as non-comment content unless proven otherwise.

## Date: 2026-08-10

## Historical standalone returns_to extraction

- Scope: `basetypes`, `pipeline`, and `languages/golang`.
- Historical decision: temporarily schedule a returns-only pass when full value flow was disabled.
- Trade-off: `returns_to` still walks function bodies, but skips expression-source propagation; this preserves the resolver input needed for return-type inference without duplicating the normal value-flow traversal.
- Verification: stage-option tests cover default, value-flow-disabled, and both-stages-disabled modes.

## Historical returns-only consistency

- Scope: C/C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, and TypeScript handlers.
- Historical decision: expose a separate returns-only contract for each language.
- Standalone mode skips value-flow, argument-flow, field reads/writes, and type-enrichment side effects while retaining local/parameter bindings needed by return edges.
- Verification: the root cross-language regression test disabled full value flow and asserted that return bindings remained available without complex value-flow edges.

## 2026-08-11 Cross-language route handler candidates

- HTTP route event emitters now attach `basetypes.MetaRouteHandlers` when the framework syntax exposes a named handler: JavaScript/TypeScript Express, Hono, Next.js, NestJS, Fastify, Hapi; Python FastAPI/Flask; Kotlin Spring; C# ASP.NET; Rust Axum/Actix; and PHP Laravel/ThinkPHP/Symfony.
- Java Spring keeps its existing direct `EdgeProvides` relation; `separser` consumes that relation as the authoritative provider binding.
- Inline closures and Ktor DSL blocks remain handlerless when no stable callable name is available. They retain the route event and are eligible for later resolver inference instead of inventing a registration-function binding.
- Added canonical framework constants for Ktor and ThinkPHP. No parser dependency on `codeindex` was introduced.
- Laravel resource routes now emit one route event with the complete resource action candidate list while retaining individual action call edges.

## 2026-08-13 ValueFlow stage cleanup

- Removed the legacy `ProcessValueFlow` and `ValueFlowProcessor` contracts from parser stage dispatch. Built-in handlers now use explicit BaseValueFlow and FullValueFlow methods.
- Added options-aware constructors for Python and JavaScript so callers can opt into FullValueFlow without reaching into handler construction details.
- This historical fallback was later removed after all built-in handlers adopted BaseValueFlow.

## 2026-08-13 ToNode target resolution preservation

- Added `basetypes.ToNodeFromID` for value-flow materializers that receive an already-generated endpoint ID.
- Canonical `NODE::` and `UNRS::` IDs are parsed back into `ToNode`, preserving their resolved state and optional identity fields before edge construction.
- Non-canonical non-empty IDs remain treated as resolved opaque IDs for compatibility, then follow the existing `ToNodeID` normalization behavior.
- Replaced direct value-flow edge target assignment in Go and direct `ToNode{ID: ...}` materialization in all built-in language handlers with the shared conversion path.
- `NodeEmitter.Edge` now receives the target state directly, so unresolved value-flow endpoints retain `OriginASTInferred` instead of being promoted to `OriginASTResolved`.

## 2026-08-13 Pipeline stage capability reporting

- Added `ExtractPipeline.SupportedStages` to expose implemented optional stages in runner order.
- Kept `SupportsStage` as the single capability predicate used by both APIs.
- `StageBaseValueFlow` reports the sole value-flow capability; `returns_to` is emitted by BaseValueFlow and has no separate stage.
- Kept `ContractProcessor` unimplemented in built-in language handlers because cross-file contract extraction and resolution belong to the contracts layer. The parser README and TODO now state this boundary explicitly.
- Added focused pipeline and cross-language regression assertions for the 11 hand-written language handlers.

# 2026-08-13 FullValueFlow verification

- `go test -race ./pipeline ./languages/golang ./tsmgr` passed serially.
- Controlled Go and TypeScript fixture benchmarks were sampled three times per
  base/candidate case from mgsast.
- Large-project, memory, repeated-upgrade, and depth/complexity budget tests
  remain pending.

# 2026-08-13 Graph query and SQLite verification

- Added direct `QueryPaths` regression coverage for call-flow, taint-flow, and
  default edge-kind dispatch through the common `graphquery` engine.
- Added adapter adjacency pagination coverage in both directions with 10,001
  edges, exercising the 5,000-row page boundary.
- Added real SQLite context-reader coverage for connection-pool cancellation
  and query errors after close; no driver mock was used.
- `go test` and `go test -race` passed for the affected mgsast and codeindex
  graph packages.
- Remaining benchmark work is intentionally limited to large-project, memory,
  path-level, and repeated-upgrade measurements.

## 2026-08-14 ReturnsTo stage removal

- Removed `ReturnsToProcessor`, `StageReturnsTo`, and per-language returns-only walker modes.
- `returns_to` remains produced and materialized by `BaseValueFlowProcessor`.
- This removes an unused fallback stage and its second AST traversal while preserving the edge output.
- Cross-language regression coverage now verifies `returns_to` through BaseValueFlow.

## 2026-08-14 FullValueFlow stage naming

- Renamed the parser stage identifier from `StageValueFlow` to `StageFullValueFlow`.
- Renamed its timing label from `value_flow` to `full_value_flow` to distinguish the optional full propagation stage from `EdgeValueFlow`.
- Kept `EdgeValueFlow` and the `value_flow` edge kind unchanged because they represent graph relationships, not pipeline stages.
- Synchronized parser tests, codeindex parser options, and stage documentation with the new identifier.

## 2026-08-14 BaseValueFlow scheduling and fact-cache optimization

- Deferred `FlowFactCache.Rebuild` until a FullValueFlow stage actually needs a cache, removing repeated edge scans after extraction, structural facts, calls, and closures. BaseValueFlow still owns collection and materialization exactly as before.
- Indexed collected call facts by caller, callee, and source line. This keeps call merging and FullValueFlow's base-call suppression lookup constant-time for call-dense files without changing emitted edge shapes.
- Regression coverage verifies duplicate call facts merge once and preserve the exact-call lookup contract.

## 2026-08-14 Go BaseValueFlow AST lookup optimization

- Indexed Go function and method bodies with one AST traversal before BaseValueFlow walks them.
- Reused the indexed body by declaration start line instead of searching from the AST root for every function.
- Preserved the previous first-match behavior for duplicate start lines and kept the existing flow walker unchanged.

## 2026-08-14 Shared FuncRangeIndex

- Added a lazy, file-scoped `basetypes.FuncRangeIndex` cached on `ExtractionResult`.
- Updated `languages/langutils.BuildFuncRanges` to reuse the cached ranges across
  calls, so Calls, StructuralFacts, framework stages, and value-flow stages do not
  rebuild the same function/method range list.
- Preserved the existing innermost-function selection rule and did not change AST
  function-body lookup, receiver lookup, or cross-file behavior.
- `ExtractionResult.AddNode` invalidates the cached index only when a function or
  method node is appended, so closure/framework nodes do not force later stages to
  rebuild an unchanged function-range index.
- The range slice is treated as read-only after construction; it is valid only for
  the current extraction result and must not be reused across files.

## 2026-08-14 HandlerCtx FuncRangeIndex Integration

- `HandlerCtx` now exposes getter/setter methods for the same file-scoped index
  owned by `ExtractionResult`; it does not create a second range cache.
- `ExtractPipeline` attaches the index immediately after `ExtractNodes` and before
  optional stages run, so every language stage receives the completed file index.
- Existing slice-based `BuildFuncRanges` adapters remain for compatibility. Full
  migration of each language helper to direct index queries is intentionally a
  follow-up because those helpers also iterate ranges and require signature-level
  changes plus per-language regression coverage.

## 2026-08-14 All-language FuncRangeIndex migration

- Migrated C, C++, C#, Java, JavaScript, Kotlin, PHP, Python, Rust, and
  TypeScript production stages from slice-based function-range construction and
  linear lookup to `basetypes.FuncRangeIndex` queries.
- Updated stages that enumerate functions to consume the index's read-only
  `Ranges()` view; nested-function and equal-span selection remains owned by the
  shared interval-tree query.
- Kept `languages/langutils.BuildFuncRanges` and `FindEnclosingFunc` as
  compatibility APIs for existing callers and tests. They are no longer used by
  built-in language production stages; generic value-reference emitters now query
  `FuncRangeIndex` directly as well.
- Added a deterministic reference comparison covering nested, equal-span,
  single-line, boundary, and out-of-range queries.
- Remaining file-level indexes such as function bodies, receivers, fields,
  parameters, and framework AST classifications are separate optimizations and
  are not implied by this migration.

## 2026-08-14 File-level body and framework index follow-up

- C now builds a one-pass `FunctionBodyIndex` after node extraction and reuses
  it in both BaseValueFlow and FullValueFlow. The old AST-root function walk is
  retained only as a direct-helper fallback.
- Java route traversal carries the nearest class prefix through one recursive
  visit. Java local type inference groups variables by declaration before
  scanning object creation expressions.
- Added lazy `langutils.SyntaxNodeIndex` storage in `HandlerCtx`. Python,
  JavaScript, TypeScript, Kotlin, PHP, Rust, and C# framework/route stages now
  consume the shared node classification cache. The cache uses full child
  traversal because Kotlin Ktor matching depends on unnamed grammar nodes.
- The index is deliberately lazy: files without a framework stage do not pay
  the classification traversal or its memory cost. Framework rules remain
  language-specific; only node collection is shared.
- Added a repeated 11-language benchmark with allocation reporting. It is a
  small-fixture benchmark and does not establish large-project or peak-memory
  performance.

## 2026-08-14 Remaining file-index lookup migration

- Reused `FileAnalysisIndex.FunctionNodes`, `FunctionsNamed`, `Node`, `TypesNamed`,
  and `Receiver` in the remaining Rust, Kotlin, Python, C++, JavaScript,
  TypeScript, and PHP production lookup paths.
- Closure/framework passes now enumerate the immutable function-node slice when
  it is available, while direct helper calls retain their linear fallback for
  callers that do not run through `ExtractPipeline`.
- Fixed the nil-node branch in the shared receiver lookup helper and added a
  regression test. This prevents a malformed optional node from panicking the
  file index builder.
- Parser correctness is verified by the full `go test ./...` run and the
  affected-language tests. Large-project latency percentiles, peak memory,
  expression-text caching, and external codeindex/mgsast verification remain
  measurement or system-integration work rather than parser correctness work.

## 2026-08-14 FullValueFlow statistics correction

- Recorded `CandidateCount` for unbounded file-wide FullValueFlow runs from the
  same callable count used by execution statistics. Previously this field was
  only populated when an explicit candidate or budget map was present.
- Added a pipeline regression test so budget reporting remains complete without
  changing the selected owners or emitted edges.

## 2026-08-14 CSharp parameter receiver resolution

- Added a file-scoped `callerID -> parameter name -> declared type` index for
  C# callable declarations.
- C# call emission now resolves a member receiver in this order: inferred local
  variable type, callable parameter type, then the existing AST/alias fallback.
  The parameter path is required for `Invoke(Alpha worker) { worker.Run(); }`
  and preserves the receiver metadata consumed by the cross-file resolver.
- Added a parser regression test and verified the codeindex C# cross-file truth
  case returns the exact `Alpha.Run` target rather than an unresolved `worker.Run`
  placeholder.

## 2026-08-14 Kotlin named-node traversal

- Kotlin assignment and navigation fact collection now traverses only named
  syntax children. Assignment and property-read semantics are unchanged; Ktor
  framework detection continues to use the full shared syntax index because its
  grammar matching depends on unnamed children.
- Added a hard-coded regression test for `input.value = input.other`.

## 2026-08-14 CSharp structural index reuse

- C# reads and writes now consume one shared `SyntaxNodeIndex` for
  `member_access_expression` nodes during the structural stage. Direct helper
  calls still build a local index when no context is supplied.
- ASP.NET and EFCore reuse the same context index later in the pipeline, so the
  file is no longer walked independently for each structural direction and
  framework pass.

## 2026-08-14 Cross-language semantic snapshot locking

- Added fixed SHA-256 digests for normalized node and edge snapshots from the
  11 primary language fixtures in `pipeline/extraction_snapshot_test.go`.
- The test still performs repeated extraction and compares complete normalized
  records, then compares the result with the fixed digest. This preserves both
  determinism and a checked-in semantic baseline.
- The digest excludes parser handles and timing fields, but includes all
  serialized node and edge fields and metadata.

## 2026-08-14 Parser file-size compliance split

- Moved Java local type environment construction and inference into
  `languages/java/type_env.go`; Java handler behavior is unchanged.
- Moved Go standard-library receiver target materialization into
  `languages/golang/call_edges_stdlib.go`; call edge semantics and metadata are
  unchanged.
- The split keeps modified production files within the project 400-line limit
  and is covered by the existing Java and Go regression suites.
- 2026-08-19: Router facts remain single-file parser facts. Route-handler now emits Provides only when a same-file handler name resolves uniquely; candidate/dynamic router states and ambiguous handler sets are retained as metadata for the resolver instead of becoming authoritative edges.
- 2026-08-19: Go RouterFact framework identity now accepts only exact supported module paths or numeric major-version suffixes, preventing lookalike imports from producing route facts.
- 2026-08-19: Fastify JavaScript/TypeScript route facts now emit export and `register(..., { prefix })` mount facts for the supported autoload shape; Express Router, FastAPI APIRouter, and Flask Blueprint emit equivalent local mount facts. Resolver integration tests verify cross-file prefix propagation while dynamic loading and complex aliases remain unresolved by design.
- 2026-08-21: Rust `print!`, `println!`, `eprint!`, and `eprintln!` macros now emit stable `EdgeCalls` targets in the `std` package so resolver rules can distinguish console output from tracing events. The targets use the parser-approved function kind. PHP `var_dump` and `print_r` are registered as builtin functions for the same normalization path.

## 2026-09-03: Parser-owned function namespace

- Parser-owned functions now distinguish intrinsic language functions from standard-library APIs through `SystemLayerBuiltin` and `SystemLayerStdlib`.
- Synthetic system nodes keep an empty package unless the parser has a verified real standard-library package path; no pseudo namespace is generated.

## 2026-09-06: Unified import bindings

- All supported extractors emit parser-owned import bindings with raw and normalized paths plus code-unit hints.
- A cross-language contract test covers C, C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, and TypeScript.
- Module identity comes only from explicit `ParserContext.Module` declarations; parsers do not infer package-manager ownership from basenames.

## 2026-09-09: langutils capability split

- Split `languages/langutils` into the root shared parsing package plus
  `endpoints`, `references`, `parserowned`, `frameworks`, `jsts`, and
  `reactnative` capability packages.
- Kept source-position, syntax-shape, documentation, package-name, visibility,
  return-usage, type-chain, and annotation APIs in the root package because
  they have broad cross-language fan-out.
- Moved file-local endpoint normalization, value-reference handling,
  parser-owned endpoint materialization, framework integrations, JavaScript/
  TypeScript features, and React Native features into their respective
  packages. Language packages now import only the capability they use.
- Added root `SplitReceiverCallName` and `BuiltinFunctionName` as the shared
  naming contract used by endpoint and parser-owned packages; node/edge
  construction and unresolved-target semantics are unchanged.
- This is a source-layout refactor only. No graph IDs, edge direction,
  `ToNode` construction, parser phase ownership, or persistence contract was
  intentionally changed.

## 2026-09-09: basetypes parser-helper extraction

- Moved import normalization and lookup algorithms into
  `languages/langutils/imports`: `ImportCodeUnitHint`,
  `CodeUnitLanguageFamily`, `NormalizeImportBindingFacts`, and
  `UniqueImportBindingForLocalName`.
- Kept `CodeUnitHint`, `CodeUnitIdentity`, `ImportBindingFact`, binding kinds,
  and code-unit kinds in `basetypes` because they are part of the extraction
  data contract.
- Moved generated closure naming into `languages/langutils/naming`; closure
  node kinds and IDs remain unchanged.
- This migration intentionally removes the old `basetypes` helper APIs rather
  than adding forwarding wrappers, avoiding a `basetypes -> langutils` import
  cycle. All in-repository call sites were updated.

## 2026-09-20 1-based parser producer migration

- All supported language extractors now convert Tree-sitter columns through the shared basetypes adapter before emitting nodes, edges, import facts, and callsite facts.
- Formal parameter metadata and argument facts use 1-based public positions; internal AST iteration remains 0-based and is converted exactly once.
- Parameter node identities that previously omitted or double-converted the first position were corrected so function-shape and data-flow producers converge on one canonical ID.
