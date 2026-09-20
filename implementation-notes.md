## 2026-09-15 candidate evidence classification

- `basetypes.HasCandidateEvidence` centralizes persisted candidate detection from structured evidence or a positive candidate count.
- Candidate evidence remains orthogonal to endpoint resolution; callers must still classify resolved state from the canonical target ID.

## 2026-09-10 lightweight declared type contract

- Declaration type edges now reject function-kind targets at parser-owned materialization boundaries; JavaScript no longer emits declaration-level `Any` edges for missing annotations, while PHP and the C fallback use type endpoints.
- Added the language-neutral `DeclaredTypeRef` contract with outer shape, annotation state, existing `TypeEvidence`, resolution classification, modifiers, and a decision reason. The validator rejects composite/member collapse, inferred or fallback declaration edges, and inconsistent resolved targets.
- `languages/langutils.EmitDeclaredTypeEdge` is the single shared declaration-edge construction entry point. Language adapters remain responsible for AST shape and import/scope resolution; the shared layer only validates and emits canonical metadata.
- Single modifiers remain scalar metadata to preserve the existing lightweight graph shape; multiple modifiers use a deduplicated string slice.
- Go, Python, PHP, TypeScript, C/C++, Rust, Java, C#, and Kotlin signature paths now use the shared emitter. Anonymous containers/unions/function types are retained as raw declarations without misleading member-type edges, and every emitted return edge carries a slot position.
- Constructor-derived JavaScript and TypeScript local types use `type_candidate`, with inferred evidence, instead of declaration-level `typed_as`. Same-file method resolution now consumes the lexical constructor type directly so this separation does not reduce call/return resolution.
- Evidence level and concrete producer are persisted separately as `type_evidence` and `type_evidence_source`; this preserves AST-over-doc-over-inference-over-fallback ordering without upgrading unresolved targets.

## 2026-09-07 Go parameter type edges

- Go parameter `typed_as` edges target the underlying named type directly; pointer depth and the original declaration are retained as edge/node metadata.
- Imported types use their full import path (for example `net/http.Request`) so external nodes have stable package-qualified identities.
- Unnamed composite declarations such as slices and maps keep their raw declaration metadata but do not create pseudo `pointer`/`slice` type nodes or `composes` edges.
- `composes` remains reserved for semantic struct embedding and interface composition.

## Python receiver evidence capability (2026-09-07)

- Python declares receiver-evidence capability because its AST call extraction already emits typed receiver evidence; the declaration now matches the existing output contract.
- Shared candidate evidence constants distinguish method-name/arity matching from compatible argument-type evidence. The unused standard-library function name-only lookup was removed so catalog consumers require package identity for confirmation.
- Standard-library name lookup is split into exact confirmation and deterministic discovery APIs; discovery returns dedicated `FunctionCandidate` or `MethodCandidate` types that cannot be consumed as exact lookup results accidentally.
- Third-party receiver discovery follows the same dedicated `MethodCandidate` boundary; exact package/receiver lookup remains a separate API.

## 2026-09-01 unified topic contract facts

- Pub/sub event nodes now carry only shared topic identity; publish/subscribe roles and original methods live on `EdgeEmits`/`EdgeListensOn` facts so one topic can retain multiple producers and consumers without node metadata conflicts.
- Topic matching keys use normalized transport, optional namespace, and topic name. API method names, source locations, and provider/consumer roles no longer split one logical topic contract.
- Removed the unused `KindTopic`, `EdgeProducesTopic`, and `EdgeConsumesTopic` model. Contract synthesis uses `KindContract` with generic `EdgeProvides`/`EdgeConsumes` bindings.

## 2026-09-01 relation layer dimension

- Added query-only `RelationLayer` to distinguish fact edges from contract-binding edges without changing `EdgeKind` or `RelationFamily`.
- `EdgeProvides`/`EdgeConsumes`/`EdgeMatches` are contract-layer; `EdgeEmits`/`EdgeListensOn` and other atomic edges remain fact-layer.

## 2026-08-28 parser lifecycle and Registry contracts

- Registry registration is synchronized, rejects duplicate languages and mapping conflicts, and exposes `Replace` for explicit replacement. `Close` is idempotent and clears lookup state before releasing extractors.
- Tree-sitter parsers serialize native parser operations; ParseTree owns a copy of source bytes and exposes `WithTree` for bounded native-tree access.

## 2026-08-28 parser boundary review

- `pipeline` keeps the `graphrelations` calls because they only normalize parser-emitted metadata and derive same-file route `Provides` facts; they do not resolve cross-file or workspace targets.
- `basetypes` syntax facts intentionally expose Tree-sitter nodes to language handlers, so removing its `tsitter` dependency would require changing the shared handler API. This remains a tracked architectural refactor rather than an implicit compatibility shim.

## 2026-08-28 contract and coverage verification

- MyBatis is tested as a direct extractor capability because it does not implement the Tree-sitter pipeline stage interface.
- Coverage work prioritizes modified public lifecycle APIs and keeps full fixture tests as release gates; broad historical language branches remain separate from lifecycle correctness.

## 2026-08-28 compliance checks and boundary guard

- Added `check_spec.ps1` for repeatable checks of parser type literals, direct string edge targets, test-machine paths, the documented `basetypes -> tsitter` exception, and optional file/package size limits.
- Kept the `basetypes -> tsitter` dependency limited to syntax-fact construction and handler-context adapters; removing it still requires a shared syntax-node API redesign.
- Added one-contract tests for every Tree-sitter grammar wrapper so wrapper packages no longer have an untested public `GetLanguage` function.

## 2026-08-28 production file-size refactor

- Split the oversized production files in `basetypes`, `pipeline`, MyBatis, C, Go, SQL utilities, Kotlin, and Rust by responsibility; every non-test Go file is now at or below 400 lines.
- Package-level file-count limits remain a separate migration because `basetypes` and language packages share unexported same-package contracts. The migration must preserve those contracts through explicit subpackage APIs and is not hidden behind a generic helper package.

## 2026-08-27 candidate decision status

- Added the canonical `candidate_status` metadata key with `active`, `conflict`, `truncated`, and `unresolved` values. Candidate status participates in semantic metadata merging so parser and codeindex preserve the same call-target decision state.

## 2026-08-24 receiver type propagation

- Java receiver metadata already covered explicit locals and constructor inference. Kotlin call edges now additionally scan the enclosing function in source order for explicit local types, constructor initializers, and simple assignments. Unknown factory return types remain unresolved rather than being guessed.

## 2026-08-21 standard-library symbol metadata

- Standard-library package classification remains in `langmeta/stdlib.IsStdLib`.
- Exact standard-library functions, factory return types, and receiver methods are queried through `langmeta/stdlib.LookupFunction`, `LookupFactoryReturn`, and `LookupReceiverMethod`.

PHP typed receiver calls now also use class types declared on function
parameters. Their `EdgeTypedAs` targets use `KindType`, and the resulting call
edges remain unresolved until codeindex confirms the cross-file class method.
- Generic SQL-driver method names remain parser semantic rules and are not treated as standard-library API identity.
- Go selector call edges now preserve a simple local receiver name in `MetaReceiver`; imported package qualifiers continue to use import metadata only. This lets resolver factory binding distinguish `db.QueryContext` from another return value on the same line.
- Go import aliases are pre-collected before query-match emission, so package-qualified calls do not depend on traversal order and cannot intermittently degrade into method targets.

## 2026-08-23 independent external API catalog

- Third-party API metadata is kept in `langmeta/externalapi`, separate from `langmeta/stdlib` and `langmeta/thirdparty`.
- Entries use exact language, package path, symbol name, receiver type, and argument ranges; similar package paths never match.
- The catalog currently covers representative Go factories/receiver methods and Python/JavaScript/TypeScript package functions used for resolver enrichment.
- `CatalogFingerprint` hashes only the external catalog contents, and codeindex analysis contracts persist that fingerprint directly rather than deriving it from the standard-library fingerprint.
- An uncatalogued dependency remains a possible structured edge; catalog misses are not rejection evidence.

## 2026-08-26 Origin-only router and import evidence

- Replaced `RouterFact.Confidence` with `Origin`; parser route facts now emit AST-resolved, AST-inferred-fallback, or speculative origins and persist them through router metadata.
- Replaced structured import-binding `Confidence` and `binding_confidence` metadata with `Origin` and `binding_origin`. Exact parser bindings use `OriginASTResolved`; heuristic bindings use `OriginASTInferredFallback`.
- JavaScript/TypeScript dynamic calls on directly imported receivers now reuse the canonical `ImportBindingFact` to preserve `PkgName`, `ImportType`, and existing import edge metadata on the unresolved target. A shared unique-local-name lookup replaces language-local duplicate scans. `BindingOrdinal` was not added to dynamic metadata because it is only unique within one import position and is assigned after call processing; the existing file path plus dynamic receiver is the compact binding lookup key.
## 2026-08-27 structured resolution classification

- Added compact structured classifications for module ownership, target relation, resolution state and evidence, external call boundaries, and declaration origin. All producers and consumers now write these fields directly; the temporary legacy Source projection has been removed.

## 2026-08-27 PHP property receiver types

- PHP property receiver evidence is class-scoped and prioritized as native or promoted declarations, typed constructor assignments, then PHPDoc `@var` declarations. Nullable single types normalize to one class name; union, intersection, and conflicting same-priority types remain untyped.
- Property fields now carry the normalized `field_type` and `typed_as` facts, including constructor-promoted and typed-assignment properties. Explicit non-`$this` member receivers are preserved so downstream resolution cannot treat an unknown property call as an implicit current-class call.
- PHP interface methods are emitted as normal method nodes with `member_of` edges, allowing typed interface property calls to retain the interface declaration as their exact target.

## 2026-08-27：结构化解析分类完全迁移

- 删除 `Node.Source`、`Edge.Source`、旧 Source 常量与兼容辅助函数。
- Parser 统一产出 `ModuleClass`、`ResolutionState`、`DeclarationOrigin`、`TargetRelation`、`ResolutionEvidence` 和 `CallBoundaryKind`；导入语义直接写入 `ImportBindingFact`，不再经过 Import Node、导入边或临时 metadata。
- 11 种语言解析器及动态调用、数据流事实、快照基线已迁移；全量测试 2488 项通过，`go vet ./...` 通过。

## 2026-08-27：TypeScript 构造参数属性调用

- 构造参数属性的 `member_of` 边改为复用已发射的 canonical 类型节点，避免使用参数行号重建不存在的类型 ID。
- `this.field.method()` 通过调用者类型和字段 `field_type` 形成 typed receiver 证据；该规则适用于普通属性和构造参数属性，不依赖特定业务类名。

## 2026-08-27: Extraction quality and speculative-origin normalization

- Added stage and file quality summaries at the pipeline boundary and preserved them through crashpool results.
- Full value-flow budget exhaustion is reported as partial and truncated instead of being inferred from edge counts.
- Speculative edge state is represented only by `OriginSpeculative`; the removed `MetaSpeculative` compatibility marker is no longer accepted.
- Origin remains the single evidence-source field, while OriginScore is derived for display and ordering only.
- Fixed Kotlin interface methods so `member_of` targets the canonical interface node instead of a non-existent type node, with a focused regression assertion.

## 2026-08-27: 统一运行时日志

- `crashpool.Config.Logger` 已统一为标准库 `*slog.Logger`；parser 业务代码不依赖 `slogs` 或 zap 日志 API。

## 2026-08-27: Origin contract constants

- `KnownOrigins` and `IsKnownOrigin` expose the complete evidence-origin vocabulary from its authoritative parser definition.
- The returned list follows confidence order and is recreated per call so callers cannot mutate shared contract state.
- `IsKnownOrigin` uses a switch over the authoritative constants and performs no per-call slice allocation.

## 2026-08-30: Go unresolved callsite identity

- Unresolved non-import selector calls retain file, line, column, scope, and language on their endpoint node, so query-time virtual anchors remain tied to the originating callsite.

## 2026-09-01: references 渐进具体化

- Go 显式变量、常量和命名结构体字段发射 `typed_as`；纯类型使用和嵌入字段保留 `references`/`composes`，并补充类型上下文。
- 模板组件关系复用 `renders_child`，函数值关系保留 callback 引用上下文；MyBatis 映射关系继续通过 `Via` 区分。
- 删除无调用的模板组件扫描函数；保留被测试复用的组件名称规范化函数，JavaScript/TypeScript JSX 关系仍由各自语言处理器直接发射。

## 2026-09-01: 统一关系描述目录

- `EdgeKind` 是持久化关系的唯一原子键；`RelationDescriptor` 统一提供 family 与 layer，删除独立的 family/layer 映射源。
- `emits` 与 `listens_on` 归入 `event/fact`，`provides`、`consumes` 与 `matches` 归入 `contract/contract`；`tests` 与 `covered_by` 归入 `analysis/fact`。
- 本次为开发阶段 breaking change，不保留旧分类函数或双写字段。

## 2026-09-02: 解析状态展示名称

- 在 `basetypes` 集中定义解析状态的规范展示名称，并由 `ResolutionStateName` 统一转换，供 WebUI 统计等跨模块消费者复用。

## 2026-09-03: Parser-owned callable namespace classification

- `langmeta/builtin` owns language-provided symbols; platform and standard-library callables are owned by `langmeta/stdlib`.
- `langmeta/stdlib` now owns standard-library package/API metadata with real package paths and per-language Go data files.
- `langutils` only coordinates endpoint recognition and materialization. Its remaining unqualified standard-function list is intentionally limited to true global functions; receiver method names require receiver/package evidence.

## 2026-09-11: Built-in and standard-library authority cleanup

- Built-in identity uses one `(language, name, kind)` catalog. Multi-kind names such as Python `str` no longer require synthetic `_type` aliases or a parallel `type_names` list.
- Built-in catalog version and effective-content fingerprint participate in the code-index analysis contract.
- Go `net/url.Values.Get` and `time.UTC` parser-owned nodes are now sourced from `langmeta/stdlib`; local standard-library symbol descriptors were removed.
- `langmeta/stdlib` owns package, receiver, and global/prelude/runtime metadata. The parser-owned unqualified function table was removed.
- Standard-library globals now declare `global`, `prelude`, `imported`, `qualified`, or `runtime` visibility. Parser-owned resolution requires matching import/qualifier/runtime evidence and records a deterministic canonical catalog identity.
- Ambiguous built-in lookup and implicit-kind node factories were removed. Multi-kind names require `LookupKind`; context-free callers may use `LookupUnique` only when exactly one kind exists.
- Standard-library catalog identities now populate `ToNode.QualName` and persisted synthetic `Node.QualName`; `Name` remains the source-level short name and `PkgName` remains the owning package.
- Runtime globals require an explicit `ParserContext.Module.RuntimeEnvironment`. Browser and Node are distinct evidence values; the parser does not infer them from `package.json`.
- Unqualified receiver-like names such as `trim`, `map`, and `get` remain unresolved without receiver evidence; E2E tests preserve that handoff contract.
- Dynamic-language fallback types remain explicit catalog entries (`any` for Python/JavaScript/TypeScript); compiled languages do not receive an implicit `any` fallback.

## 2026-09-04: Entrypoint syntax facts

- Python records `script_entrypoint=true` on the file node only when the AST contains the explicit `__name__ == "__main__"` guard. A function merely named `main` is not a script-entry fact.
- C# records `top_level_statements=true` when the grammar contains `global_statement`. `Program.cs` is not treated as executable by filename alone.
- These are parser-owned syntax facts; entrypoint classification remains a downstream query concern and does not emit duplicate entry edges.
- The 11 local code extractors now share one end-to-end extraction matrix covering callable shape, arity, C#/Java static facts, and parser stability.

## 2026-09-04: NodeEmitter migration completion

- Parser language extractors and shared language helpers now emit graph nodes and edges through the existing `NodeEmitter`; legacy DI entrypoints that accepted a result and parser context were changed to require an emitter directly, with no compatibility wrapper retained.
- `semantic` and `codeindex` remain graph post-processing modules and intentionally do not depend on `NodeEmitter` or the tree-sitter-backed parser layer.
- `PrepareNode` and `PrepareEdge` were removed completely. `NodeEmitter.Node` and `NodeEmitter.Edge` now own construction-time defaults, parser context, canonical endpoint normalization, argument metadata normalization, and import classification cleanup.
- Known metadata, vias, source-file overrides, and import classifications are passed through `NodeSpec`/`EdgeSpec`; only dynamic inference enrichment mutates an already-created edge.

## 2026-09-03: Third-party catalog boundary and shared loader

- Restored `langmeta/externalapi` as an independent Go package and YAML data source; `langmeta/thirdparty` now only classifies common third-party packages.
- Added `thirdparty.PackageRulesFingerprint` and included it in the codeindex analysis contract, because package classification changes affect system-layer decisions independently from external API metadata.

## 2026-09-09: Parser package dependency boundary check

- Extended `check_spec.ps1` to reject imports from `basetypes` into
  `languages/langutils`.
- The allowed direction remains `languages/langutils/* -> basetypes`; this
  prevents future helper extraction from creating a package cycle or moving
  graph data-contract ownership into the language utility layer.
- Extracted callable YAML loading and data-file language validation into `langmeta/internal/catalog`; strict schema and duplicate-entry validation remain centralized in `metaconfig`.
- `stdlib` now uses one shared catalog pass to decode package rules and callable symbols together; `externalapi` reuses the same callable grouping path without sharing its data source or indexes.
- Omitted `normalization` now consistently means `identity`, so redundant identity entries were removed from standard-library YAML. Matcher tests cover exact, prefix, root, custom separators, normalization, and boundary cases.
- `thirdparty` now reuses `internal/catalog.LoadPackageRules`, and package-rule `match` values are trimmed before validation so stdlib and common-package sources share the same loading contract.
- 2026-09-03: Django REST Framework router registrations now emit standard ViewSet CRUD route facts. Explicit ViewSet methods are respected; ModelViewSet and ReadOnlyModelViewSet inheritance supplies their conventional action sets. Route paths use the shared canonical parameter form.
- 2026-09-03: FastAPI `@app.websocket` decorators now emit WebSocket route facts with framework, handler, router, and resolved metadata. The generic Python WebSocket scanner skips these decorator calls to avoid duplicate low-context events; ordinary WebSocket client/config calls retain the existing path-only behavior.
- 2026-09-03: Django Channels `websocket_urlpatterns` entries now emit resolved Django WebSocket facts, including `path`/`re_path`, handler candidates, and the `URLRouter` configuration proof.
- 2026-09-03: C# Azure Functions `HttpTrigger` attributes now emit ASP.NET-compatible HTTP route events. Explicit `Route` values are normalized, quoted HTTP methods are expanded, and the trigger proof is preserved in route metadata.
- 2026-09-03: NestJS `WebSocketGateway`/`SubscribeMessage` decorators now emit namespaced WebSocket events with handler metadata.

## 2026-09-05 ParserContext and unresolved-symbol contracts

- `NodeEmitterConfig` captures a deep-cloned parser context at construction; node identity is finalized after context and qualified-name application.
- Edge context no longer rewrites targets or argument metadata. `MetaArgIndex` is the sole argument-position key.
- Edge occurrences include `SourceCol`; unresolved symbol cache keys intentionally exclude source location.
- Import binding facts separate explicit imported symbols from declared package names, and ordinary call edges no longer carry `MetaImportedName`.
# Import binding and emitter convergence (2026-09-05)

- Import bindings now use explicit language-neutral kinds (`package`, `default`, `named`, `namespace`, `static_member`, `include`, and `wildcard`); the ambiguous `parser` and Go-only `go_default` kinds were removed.
- C/C++ includes remain structured dependency projections with the dedicated `include` kind because existing resolution consumes them. Side-effect imports and re-exports remain edge facts rather than local bindings.
- `NodeEmitter.ToNodeID` centralizes context-aware target identity. Narrow `ScopeID` and `ImportName` readers replace common full-context snapshot access while remaining callers are migrated.
- `ContextSnapshot` was removed after all language helpers moved to narrow emitter capabilities; a static AST check prevents direct Context application from returning.
- Call and import edges across every supported tree-sitter language now pass their source AST occurrence (or an explicit regex-derived column) through `EdgeSpec`. `NodeEmitter.Edge` no longer guesses a source column from the target definition.
- Static edge facts now place alias, origin, resolution state, target classification, vias, and known metadata in `EdgeSpec` before construction. `TargetClassification.ApplyToEdge` was removed; dynamic endpoint and call inference remain the only post-construction enrichment stages.
- `EdgeSpec.Classification` carries the complete parser/resolver target classification, and a static AST test rejects language-layer post-construction classification calls.
- Go Temporal, gRPC, argument, receiver, import, and return-usage enrichment now fills one `EdgeSpec` before `NodeEmitter.Edge`; Java, C#, PHP, and Python call/field metadata follows the same construction-time rule.
- The unused `StampReturnUsage` and gRPC edge mutators were removed. Static AST checks now reserve constructed-edge mutation and `*basetypes.Edge` parameters for the explicit `langutils` endpoint resolution/materialization boundary; dynamic call fact stamping remains the sole language-stage exception.

## Canonical local and parameter identity (2026-09-05)

- Local and parameter nodes use canonical `ToNode` IDs. Ownership is represented only by `EdgeMemberOf` and `EdgeParamOf`; legacy owner-encoded ID conventions are no longer documented or supported downstream.
- Every language dataflow extractor now includes the binding declaration column in local and parameter IDs whenever it materializes an ID. P0 function-shape and dataflow stages use the same AST parameter location, preserving distinct bindings on one source line without encoding ownership into the ID.
- Go no longer fabricates a parameter ID from an owner line when the canonical P0 parameter is unavailable; an absent canonical binding is omitted from the dataflow scope instead of creating a conflicting identity.
- PHP parameter declarations use one name-token parser for name, ordinal, and source range. Function-shape extraction exclusively creates parameter nodes; dataflow resolves them through the P0 `FileFactIndex` and reports `binding_lookup_failed` instead of guessing an ID.
- Parameter ownership consistently uses `EdgeParamOf`, while local-variable ownership uses `EdgeMemberOf`; production-path tests cover all eleven language extractors and assert exact source-ordered binding-to-owner mappings.
- PHP file-level, nested, and same-line closure declarations and their formal parameters are now P0 facts with exact line/column identity; the optional closure stage only emits capture semantics. Callable-owned closures use `EdgeMemberOf`, while file-level closures use `EdgeDefines`.
- PHP ordinary, by-reference, variadic, and promoted parameters share one canonical declaration parser across shape metadata, graph emission, type environments, and value flow. No later stage derives an alternate ordinal or parameter ID.
- Pipeline stages collect handler diagnostics through `HandlerCtx`; binding lookup failures make the owning value-flow stage partial instead of producing a successful stage beside a partial file result.
- Formal parameters are forbidden from `EdgeMemberOf`, and finalization requires every `KindParam` node to have exactly one distinct `EdgeParamOf` owner. Generic-parameter ownership remains a separate contract.
- Import facts now preserve raw and normalized paths, exported names, and language-neutral code-unit hints. Imports without local bindings are first-class facts; Go blank/dot imports, Python wildcard imports, JavaScript side-effect/dynamic/re-export imports, TypeScript side-effect imports, and PHP include/require are covered by the unified contract.
- Java keeps the normalized source target in `ImportPath` while placing the containing namespace in `UnitHint.LogicalPath`; this avoids conflating a class import with its package.
- Every language extractor now emits `RawImportPath` and a canonical `CodeUnitHint`; `NodeEmitter.ImportCodeUnitHint` enriches the shared rule only with explicitly configured dependency/workspace module identity.
- Java/Kotlin, JavaScript/TypeScript, and C/C++ share interoperability families. Python dotted/relative imports, Rust module paths, and C/C++ headers use language-specific logical paths.
- JavaScript and TypeScript emit binding facts for literal and expression-form dynamic `import()` calls; expression targets remain raw-only and unresolved.

## 2026-09-09 Access-boundary validation hardening

- `NormalizeAccessScopes` now validates roots before sorting, rejects absolute and parent-traversal paths, preserves Rust parser markers, and merges duplicate scope grants deterministically.
- Empty grant identities are rejected by the authoritative normalization/validation path. The legacy append helper remains allocation-only and does not claim to validate input; callers must normalize before persistence.
- Indexed incomplete state must carry at least one incomplete fact. This prevents an empty incomplete snapshot from being mistaken for a valid unresolved boundary set.

## 2026-09-10 Lightweight type candidates and composite references

- `basetypes.TypeCandidate` owns candidate validation, evidence priority, tied-best preservation, and return-slot grouping.
- Anonymous composite declarations do not emit `typed_as` or `returns`; language adapters may emit at most 16 direct named constituent `references` with `ref_context=type`.
- The common layer does not parse language syntax. Go, TypeScript, Python, PHP, C, C++, Rust, Java, C#, and Kotlin extract constituents in their language packages; JavaScript has no annotation AST.
- Target-free declaration states are persisted as `TypeSlotFact`; composite references are supplementary navigation facts rather than substitutes for declaration slots.

## 2026-09-07 Typed standard-library chain facts

- The shared callable catalog now accepts typed receiver fields and method return types. Go extraction uses these facts to propagate receiver types through local parameters, fields, factory calls, and chained method calls.
- `os/exec.Command` and `CommandContext` are catalogued as `Cmd` factories; `net/http.Request.URL`, `net/url.URL.Query`, and `net/url.Values.Get` provide the request-query chain facts.
- The chain resolver remains pure AST/catalog based: it does not execute code or infer a receiver from a name-only candidate.

## 2026-09-08 Callable declaration attributes

- `MetaVisibility`, `MetaIsStatic`, `MetaIsConstructor`, and `MetaIsExported` are canonical declaration facts consumed by call-target resolution.
- C#, Kotlin, PHP, and TypeScript callable extraction now records language defaults as well as explicit modifiers. Existing Go, Java, Python, and TypeScript member facts use the same metadata contract.
- Missing facts remain unknown; extractors must not synthesize a restrictive modifier that the source language cannot prove.
- JavaScript and TypeScript top-level functions record both exported and unexported states. Rust distinguishes public and crate-visible functions; restricted module visibility remains conservative when the exact module boundary is unavailable.
- Named ESM exports, exported TypeScript arrows, and common CommonJS function assignments update the declaration export fact after node extraction.
- C and C++ top-level static functions use file-private visibility. C++ class methods record access-section visibility, while C# preserves `protected internal` and `private protected` as distinct canonical values.
# 2026-09-07 Generic graph flow profile

- `FlowGraph` is the canonical visualization/search profile combining execution and data-flow edges. Unlike `FlowTaint`, it does not require a data-flow edge, so pure route-to-handler-to-call paths remain reportable.
- Structural ownership edges remain excluded; route and method-dispatch edges are query-time execution projections.

## 2026-09-07 Language-aware qualified identity

- `BuildCanonicalQualName` is the shared fallback for nodes assembled from package, owner type, and symbol fields. Explicit extractor-provided qualified names remain authoritative.
- Module identities use the complete native import path. Symbol components retain the graph-wide dot separator, so package spellings such as `std::process` and `net/http` remain intact.
- Existing extractor behavior is unchanged; resolver and semantic synthetic materializers use the shared external-target normalizer only when an extractor or catalog did not provide a qualified name.
## Callable export completion

- Shared metadata now distinguishes declaration visibility from container access scope, root, and identity; indexers may attach these facts without overloading `protected`.
- CommonJS exports are collected only from assignment-expression AST nodes, preventing comment and string-literal false positives.
- CommonJS callable extraction supports named assignments, direct value assignments, object shorthand, and object aliases.
- Access visibility facts are emitted into `Node.AccessScopes` as typed parser facts. `languages/langutils.MaterializeDeclarationScope` is the single visibility-to-scope mapping used by the parser pipeline; `basetypes` remains language-neutral. The parser sets `AccessScopeState=parsed`; indexer identity completion is intentionally outside parser ownership. Rust module markers are passed through `NodeSpec.AccessScopes`, not dynamic metadata.
- Rust marker materialization is intentionally implemented by `codeindex/indexer/language`; `basetypes` only defines marker values and generic validation.
- Access-boundary validation now exposes typed sentinel errors for malformed facts, invalid states, incomplete identities, and unmaterialized parser markers while preserving the existing human-readable error text.
- Assembly and compilation-module identities use dedicated metadata keys; namespace, package, and generic module names are not substitutes for build identities.
- Build identity quality diagnostics use stable generic codes for missing, invalid, and ambiguous identities; language- and manifest-specific interpretation remains in codeindex.

## 2026-09-10 Declared type slot lookup

- `ExtractionResult.NodeByID` exposes the existing lazy identity index for mutable extraction stages. The index now covers every node kind while `AddNode` retains its existing local/parameter-only deduplication behavior.
- Target-free declaration slot recording uses the identity index instead of scanning all extracted nodes for every suppressed type, avoiding quadratic behavior on files with many declarations.
- Missing return annotations are not generalized yet: languages with optional annotations, mandatory type syntax, and no annotation syntax require an explicit slot-capability contract before absent and unsupported states can be distinguished safely.

## 2026-09-10 Lightweight type relation completion

- Parser-owned annotation capabilities live in `langmeta/declare` and are queried at runtime; they are not copied into node metadata or SQLite.
- The first capability slice covers JavaScript, TypeScript, and Kotlin value slots. Unknown combinations remain conservative instead of receiving fallback by default.
- Go anonymous containers and other explicit non-nominal parameter/return syntax now persist `TypeSlotFact` before emitting bounded constituent references.
- `EdgeKey` now carries a compact structured relation identity for return positions and type-candidate roles. The hash includes argument count, alias, and relation identity so in-memory dedup matches the logical key.
- The cross-language contract test exercises named and composite declarations for Go, Python, PHP, JavaScript, TypeScript, C, C++, Rust, Java, C#, and Kotlin.
- Parser `MemoryStore` now uses the complete `EdgeKey` for upsert, reindex, and exact removal, preserving type-candidate roles and return positions consistently with CodeIndex memory and SQLite backends.
- Relation-wide `RemoveEdge` removes every occurrence matching `From + To + Kind`; callers that hold a concrete edge use `RemoveEdgesByKeyContext` so sibling source locations remain intact.

## 2026-09-10 Atomic edge mutation boundary

- `basetypes` contains only the mutation data contract; reusable copying and mutation preparation live under the single `modelutils` capability root in `graphcopy` and `edgemutation` subpackages.
- One-to-one rewrites use explicit `EdgeReplacement` values. Independent removals and upserts remain separate, so pointer preservation and result accounting never depend on slice positions.
- Mutation implementations validate every old identity before the first write and return committed logical removal, addition, and update counts. Unique upserts are classified as additions or updates against the pre-mutation snapshot; replacements always count as logical updates.
- Duplicate and converging writes remain legal. Replacements run first and independent upserts second; the final write owns mutable attributes while all `Vias` are merged deterministically. This preserves reindex coalescing and target swaps across memory and SQLite backends.
- Scoped memory and SQLite mutations keep endpoint validation inside the backend write boundary. In-memory mutations recheck cancellation after caller-owned values have been copied and again after acquiring mutation locks, before validation or the first write. Cancellation after writing starts does not interrupt the atomic mutation.

## 2026-09-10 Graph model utility boundary

- `ExtractionResult` remains a `basetypes` data contract. Its edge index and the minimal normalization, identity, and duplicate-merge primitives required by `AddEdge` remain in `basetypes` to prevent a reverse dependency on `modelutils`.
- Batch edge normalization, deduplication, and pending-dataflow detachment live in `modelutils/edgededup` and update results through `ReplaceEdges`, which invalidates the private derived index.
- Dynamic-call metadata operations and metrics live in `modelutils/dynamicdispatch`; semantic edge validation lives in `modelutils/edgevalidation`; import classification is carried directly by typed binding fields without a temporary metadata package.
- Dependencies remain one-way: callers depend on `modelutils`, and `modelutils` depends on `basetypes`.
## 2026-09-11：冻结 NodeID 协议并收敛身份职责

- 保留 `ToNode` 作为 resolved/unresolved 边端点的唯一 ID 编码模型，不引入携带 `contractRevision` 的第二套编码器。
- `Node.identityToNode()` 继续作为持久化节点的私有身份适配层；它只映射已确认字段，不执行 builtin、stdlib、runtime 或名称推断。
- `ParserContractRevision` 仅描述输出合同，不写入 NodeID；本轮系统符号重构必须保持现有 `NODE::`/`UNRS::` 格式稳定。
- 新增等价性与状态闭环测试，防止持久化节点映射遗漏字段，或 unresolved 目标被错误转换为 resolved。
## 2026-09-11：runtime 自动检测生产链路

- npm 模块 runtime 使用明确配置证据自动检测：`package.json.browser`、`package.json.engines.node`、TypeScript `DOM` lib 和 `node` types。
- 同时存在 browser 与 Node 证据时使用 `browser+node`，并通过 `basetypes.SupportsRuntime` 统一匹配 catalog 声明的单一运行环境。
- 检测结果由 `moduleindex.Module` 传递到 `parserctx.Build` 和 `ModuleContext`；单独存在 package.json、普通依赖或扩展名不会触发推断。
- 本轮不修改 NodeID；runtime 仅作为系统符号可见性证据。
- `IndexConfig.RuntimeEnvironment` 可显式覆盖自动检测结果，Indexer 在启动时拒绝非法值。

## 2026-09-11：系统符号可见性统一入口

- `langmeta/system.Resolve` 统一处理 builtin、stdlib global、import、qualifier、runtime 和多候选拒绝；receiver method 通过同包精确入口解析。
- parserowned 已移除直接 catalog 候选遍历和 import 路径匹配，并禁止直接调用 builtin/stdlib 身份查询 API。
- `MetaImportShadowed` 会阻止系统符号物化；文件内绑定仍由既有 endpoint 阶段优先解析。
- shadow 元数据描述调用目标的导入遮蔽，因此 parserowned 只在处理 `Edge.To` 时应用该证据；`Edge.From` 仍按自身身份独立物化。
- 统一解析门面返回 `resolved`、`not_found`、`shadowed`、`ambiguous` 和 `runtime_mismatch`，调用方不得再从布尔值反推失败原因。
- runtime 自动检测接受 JSONC 注释和尾随逗号；`package.json.browser` 只有非空字符串或非空对象才提供 browser 证据，`false`、`null` 和空值均保持 unknown。
- `langmeta/system.ValidateIdentity` owns exact validation of already attributed builtin and stdlib identities; package classification alone must not prove that a concrete symbol exists.
- Receiver methods now use `system.Resolve` with explicit package and receiver evidence; the separate `ResolveReceiverMethod` entry was removed.
- Parser-owned materialization no longer partially rewrites an unresolved endpoint. A uniquely resolved runtime global in call context is materialized as a resolved synthetic system node; otherwise the original unresolved ID is retained byte-for-byte.
- Standard-library package normalization is exposed by `stdlib.CanonicalPackagePath` and reused by exact identity validation, including JavaScript/TypeScript `node:` prefixes.
- Rust console macros now emit the complete canonical `std::<macro>` identity instead of a resolved stdlib node with an empty package.
## 2026-09-11：系统符号可见性统一入口

- `langmeta/system.Resolve` 统一处理 builtin 精确 kind、stdlib import、qualified、prelude/global 和 runtime 可见性证据，并且只返回唯一匹配。
- parserowned 不再遍历 stdlib 候选或实现 import 路径匹配；它仅将 `ImportBindingFact`、runtime 和目标字段传给统一入口。
- 当前迁移保持既有类型形状规范化逻辑和 NodeID 编码不变，降低跨语言快照风险。
## 2026-09-11 system symbol P1 convergence

- Visibility-sensitive stdlib globals now use the private `langmeta/internal/stdlibglobal` index; consumers resolve them only through `langmeta/system`.
- `system.CanonicalName` owns language-facing qualified-name formatting, so parserowned no longer imports stdlib.
- Parserowned now materializes a validated system target even when a language extractor supplied a resolved target ID without its synthetic node. This enforces the persisted-edge endpoint invariant without changing NodeID encoding.
- Static checks reject removed global lookup APIs, parserowned stdlib imports, and language extractors that directly mark system `ToNode` literals resolved.
- `ClassifyPackage` is package-only and cannot infer builtin or symbol identity; exact attribution remains in `Resolve` and `ValidateIdentity`.
- Resolution results expose a minimal builtin/import/prelude/global/qualified/runtime evidence source while file-local binding resolution remains ahead of system resolution.
- Parserowned retains syntax-shape normalization but validates attributed stdlib functions before materialization.
- Package-qualified function resolution now falls through from exact callable metadata to visibility-sensitive globals instead of returning `not_found` early.
- Runtime globals reject qualified access unless catalog metadata explicitly provides that access form; evidence records the actual resolution path, while identity validation reports `identity`.
- Receiver-method canonical names include package, receiver, and method without changing the NodeID encoder.
- System resolution evidence now distinguishes source qualification, imports, package inference, receiver type inference, runtime capability, and identity validation. Parser-owned materialization persists catalog and runtime/type/package facts in `Edge.ResolutionEvidence`.
- Qualified imported globals require the import binding's `LocalName` to match the source qualifier; unrelated imports can no longer prove a qualified call.
- Parser-owned endpoint materialization returns a structured result. Only successful `Edge.To` materialization updates relation evidence; materializing `Edge.From` never changes target-resolution facts.
- Resolved system targets are validated even when their synthetic node already exists. Node creation remains conditional, while every valid target edge receives catalog evidence.
- System resolution evidence distinguishes source qualification, imports, package inference, receiver type inference, runtime capability, and identity validation. Parser-owned materialization persists catalog and runtime/type/package facts in `Edge.ResolutionEvidence`.
- Qualified imported globals require the import binding local name to match the source qualifier; unrelated imports cannot prove a qualified call.

## 2026-09-12 Import binding site identity

- `ImportBindingFact.ImportSiteID` records the deterministic file-local identity shared by bindings emitted from one import statement.
- The canonical import-binding normalizer fills missing site identities from binding source, normalized file path, and statement line/column, preserving explicit parser identities.
- Site identity is separate from `BindingOrdinal`: the former groups one statement, while the latter identifies bindings within that statement.
- Python relative imports now emit package, named, aliased, and wildcard binding facts directly; the old import edge is no longer the only source for those dependencies.
- The cross-language special-import contract covers include, side-effect, wildcard, dynamic import, relative wildcard, and re-export forms.
- Go import extraction now recovers blank and dot aliases from the complete import spec when the query capture omits token-shaped aliases.
- Java import queries accept both scoped and single-identifier package paths, preserving wildcard bindings such as `import alpha.*`.
- Site identity generation now includes the binding source and normalized file path plus statement line/column; JavaScript, Python, and PHP named imports provide the missing statement column.
- Contract coverage verifies that multiple bindings from one TypeScript statement share a site identity while two statements on one line remain distinct.

## 2026-09-14 Cross-language return usage

- TypeScript, Rust, and C# ordinary AST call edges now classify return-value usage before edge construction and store it in `MetaReturnUsage`; dynamic and framework-synthesized calls remain outside this classification.
- Rust deferred ordinary calls retain their source AST node so metadata classification preserves the original call context.
- The unused conditional-directive preparse implementation was removed because no parser entry point consumed it.

## 2026-09-14 Unified callable complexity

- `languages/langutils/analysis` is the sole complexity implementation; the pipeline applies it once after ordinary callable extraction and before full-value-flow budget admission.
- Language-specific AST node sets remain declarative. C, C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, and TypeScript share one traversal for cyclomatic complexity, cognitive complexity, loop depth, and lines of code.
- Callable metadata uses only `complexity`, `cognitive`, `loop_depth`, and `lines_of_code`; the duplicate long-form complexity keys and Go-specific implementation were removed.
- Declaration matching is restricted by language-specific callable node types before source-range matching, preventing nested body-bearing statements from overwriting function metrics.

## 2026-09-14 Unified candidate evidence contract

- `basetypes.CandidateEvidence` now stores a canonical candidate ID and normalized semantic supports. Rank and flat match fields are not persisted.
- The shared codec validates support combinations, rejects `final_guard`, merges duplicate semantic supports by evidence bits, and preserves deterministic runtime candidate order.
- `DefaultPersistedCandidateLimit` is the low-dependency shared boundary used by resolver persistence and graph-query projection.
- Confirmed edges clear candidate collections and retain the winning support list under `resolution_supports`.
- `CandidateExclusion` and `EvidenceVerdict` provide the shared explicit-conflict contract; unknown receiver, package, arity, or type facts are distinct from mismatches.
- `param_types` is the shared best-effort declaration-side counterpart to call-edge `arg_types`, allowing resolvers to compare types without language-specific metadata strings.

## 2026-09-14 Call boundary and access scope naming

- `Node` and `Edge` now expose `CallBoundaryKind`; `Edge.Kind` remains the graph relation kind.
- Access facts now use `AccessScopeKind`, `AccessScopeOrigin`, `AccessScopeState`, and `AccessScopeFact` without compatibility aliases.
## 2026-09-15 可调用目标兜底来源契约

- 新增 `MetaCallableFallback`，作为包级 callable fallback 的显式、可持久化来源标记；指标与筛选不得通过 Origin 或 evidence 组合猜测该来源。
- 完整设计、安全边界和 A/B 基线见 `docs/标准库可调用目标兜底机制.md`。

## 2026-09-15 Dynamic type evidence contract

- Shared evidence-source constants, strict declared-type/candidate/slot validation, and `unbounded_generic`/`value_flow_limit` reasons define the cross-language contract.
- Missing annotations persist target-free slots with unavailable fallback evidence; parser output never materializes a declared `Any` edge.
- Python now records missing return slots and distinguishes unbounded generic parameters. PHP and all supported function-shape emitters use the shared evidence vocabulary.
- Type-candidate capacity is a dedicated provider/role/return-slot fact with an independent limit of eight.
- Query-only unknown fallback capability covers JavaScript, TypeScript, Python, PHP, and Ruby value slots; Kotlin parameters remain required while inferred Kotlin values may fall back.

## 2026-09-15 Go declaration and closure facts

- Go package-variable extraction captures `var_spec` directly so grouped declarations receive their real source positions. Function-local `var_spec` nodes remain locals and are not duplicated as package variables.
- Go closures materialize parameter and lexical local nodes, assign closure ownership to calls and value-access edges, and resolve closure-local reads without requiring full value flow.
- Candidate metadata clearing is exposed through `basetypes.ClearCandidateEvidence` so Resolver and semantic providers apply one normalization rule after authoritative confirmation.

## 2026-09-16 Go bounded positional type propagation

- Shared callable catalog entries may expose positional `return_types`; the existing `return_type` remains the primary-result representation consumed by factory and chain APIs.
- Go short declarations bind exact catalog results by assignment position. Unknown positions remain untyped, preventing a primary return type from leaking into secondary values.
- Go range bindings derive only the component justified by the container shape. This runs in the base parser path and does not require full value flow.
- Receiver metadata keeps the existing simple type name and stores package identity independently in `import_path`; nested qualified container parameters retain their exact imported type reference.
- Third-party catalogs now expose exact package globals. They remain metadata facts and require resolver-side explicit import evidence before materialization.
- Go receiver inference records short-variable type facts with their enclosing lexical block and snapshots the visible receiver type at each deferred call. This prevents cross-function name reuse and expired inner-block shadowing from contaminating call targets while retaining bounded range fallback.
- Standard-library catalogs expose exact package-qualified globals. Go signal constants, file-mode constants, and exported error variables retain their declared node kinds.

## 2026-09-16 Resolution-state query contract

- `EffectiveEdgeResolutionState` makes the persisted `ResolutionState` authoritative and uses endpoint shape only for producers that leave the state unspecified.
- Resolved/external states are concrete; unresolved, ambiguous, and missing states remain non-concrete even when an endpoint happens to use a `NODE` shape.
- Candidate evidence is classified by its existing match type. Pure dynamic-dispatch alternatives are audit candidates; other candidates can still participate in primary-target selection.

## 2026-09-16 Candidate evidence completeness guard

- Structured candidate evidence remains authoritative even when the enclosing edge carries dynamic-dispatch metadata. Mixed dynamic and static supports therefore remain eligible for primary-target diagnostics, preserving the historical support-level classification contract.
- Truncated, malformed, or absent candidate evidence is handled conservatively and is not classified as audit-only merely because the retained evidence is dynamic. This avoids hiding candidates omitted by the persistence limit.

## 2026-09-19 canonical invocation identity

- Parser-emitted `calls`, `arg_of`, and `returns_to` facts carry one language-neutral invocation identity when exact source occurrence evidence is available.
- The identity is based on workspace/repository/project/scope plus normalized file, AST call-expression line/column, and occurrence ordinal. It excludes the callee text because target resolution may rewrite that projection after parsing.
- Compact pending data-flow facts preserve the invocation and occurrence fields through resolver materialization.

## 2026-09-19 framework and HTTP source evidence

- `FrameworkBinding` is the language-neutral route/callback/message/RPC/CLI binding DTO. Only an authoritative binding with concrete source contract, runtime entry, and target callable is valid evidence.
- Duplicate-edge normalization preserves authoritative framework bindings instead of allowing a later weaker producer to erase them.
- Go, Java, JavaScript, and Python HTTP helper returns carry semantic source categories and `caller_callable`; these facts describe concrete returned carriers and do not turn arbitrary handler locals into HTTP sources.
- JavaScript request semantics reuse the existing data-flow implementation file so this change does not add another production file to an already oversized language package.

## 2026-09-19 local bindings shadow builtins in data-flow

- Identifier resolution checks the current lexical binding before the language builtin/keyword exclusion list. A local variable may legally shadow a builtin name (for example `complex` in Go), and calls using that binding must still emit `arg_of` facts.
- This is a parser fact-extraction rule, not a resolver or query fallback. The regression fixture asserts the concrete local-to-sink edge, so later FlowTaint stages cannot silently synthesize a missing argument fact.
## 2026-09-19 Language-neutral FlowTaint capability boundary

- Language handlers continue to expose optional semantics through `CapabilityProvider`; FlowTaint consumes edge facts and capability/gap declarations rather than language-specific branches.
- Go, Java, JavaScript/TypeScript, and Python retain independent parser fixtures for argument, return, local, and FullValueFlow behavior.

## 2026-09-19 WP12 flow capability matrix

- Added explicit language capability constants for base value flow, call-site identity, FullValueFlow, and memory binding.
- Added a table-driven capability matrix covering Go, Java, JavaScript, Python, TypeScript, Kotlin, Rust, C, C++, C#, and PHP. Unsupported mechanisms remain capability gaps instead of silently upgrading to verified propagation.
- No language-specific FlowTaint branch was added; the query layer consumes capability declarations and normalized gap codes.

## 2026-09-19 WP13 parser snapshot maintenance

- Kotlin and Rust extraction snapshot digests were updated after intentional call-site/data-flow metadata changes. The repeated-extraction test now passes with the new stable digests; this is not a query-layer fallback.

## 2026-09-19 dataflow overlay identity

- Added a language-neutral `DataflowEdgeIdentity` for query-time overlays. It includes call-site, occurrence, argument/return slot, semantic category, and memory/field/container bindings without changing the persisted structural edge key.

## 2026-09-20 1-based source positions and parameter indexes

- Public source line/column fields now use 1-based values with `0` reserved for unknown; Tree-sitter points remain 0-based at the adapter boundary.
- `MetaArgIndex`, `MetaPosition`, and `ToNode.PosIndex` now use 1-based values with `0` reserved for unknown. `MetaReturnPosition` remains unchanged.
- Parser language producers, call facts, parameter identities, import facts, and extraction snapshots were migrated together; generated indexes must be rebuilt.
- The prequery package keeps its local Tree-sitter column adapter to avoid a basetypes/prequery test import cycle; the adapter is named and isolated at the protocol boundary.
