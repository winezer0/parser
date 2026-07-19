# Parser TOFIXLIST

> Updated: 2026-07-19
> Source: `go test ./...` and `python script/analyze_unrs.py` under `parser/`.
> Latest full verification: `go test ./...` passed, 2077 passed / 59 packages.

## Current baseline

| Metric | Current | Notes |
| :--- | ---: | :--- |
| Files | 80 | Files parsed by testdata-parser |
| Nodes | 1175 | Total parser nodes |
| Edges | 2271 | Total parser edges |
| `UNRS To` | 348 | Mostly cross-file, imports, dynamic dispatch, or unresolved workspace symbols that parser should not force-resolve in single-file phase |
| `UNRS From` | 53 | Concentrated in `returns_to`, `value_flow`, `arg_of`; only deterministic same-file sources should be further reduced in parser |
| Empty-kind endpoints | 0 | Both `UNRS::[]` and `NODE::[]` are rejected by global regression assertions |
| Non-unified endpoints | 0 | Endpoints use `NODE::` or `UNRS::` prefixes |
| Nested `UNRS` | 0 | Covered by global regression assertions |
| Duplicate edge groups | 0 | Common dedup is enabled; signature ignores `Origin/Tier` and keeps highest-confidence provenance |
| import edge missing `Source` | 0 | import source is unified on `basetypes.Source*` |
| resolver-marked edges | 398 | Remaining cross-file/dynamic/import unresolved endpoints are marked `resolver_scope=codeindex` |

### Current import Source distribution

| Source | Count | Notes |
| :--- | ---: | :--- |
| `local` | 61 | Relative/local include/local module detected by parser |
| `std` | 40 | Standard library or language builtin library |
| `import` | 23 | Parser lacks workspace/module context; left for codeindex/resolver |
| `dep` | 12 | Third-party dependency detected by parser |

### Current UNRS distribution

#### By endpoint kind

| Kind | Count | Notes |
| :--- | ---: | :--- |
| `function` | 137 | Mostly cross-file calls, callback candidates, and call-return flows; mainly resolver-owned |
| `method` | 130 | Method calls and dynamic dispatch; parser must avoid false local resolution |
| `type` | 69 | Builtin/std/type-expression items are materialized where deterministic; remaining items are workspace/cross-file/generic types |
| `import` | 58 | Import path to workspace package/file is resolver-owned |
| `interface` | 3 | Cross-file/implementation relation, resolver-owned |
| `field` | 3 | External/runtime receiver properties |
| `event` | 1 | Needs framework/event semantic confirmation |

#### `UNRS To` by edge kind

| Edge Kind | Count | Priority |
| :--- | ---: | :--- |
| `calls` | 112 | Medium: cross-file/dynamic mostly; parser only resolves unique same-file and std/builtin targets |
| `arg_of` | 80 | Medium: empty-kind callable placeholders are fixed; remaining items are cross-file/dynamic call arguments |
| `imports` | 58 | Low: resolver global import resolution |
| `extends` | 18 | Low/Medium: workspace type hierarchy belongs to resolver unless same-file deterministic |
| `reads` | 16 | Medium: remaining receiver field/typeEnv local resolution |
| `typed_as` | 15 | Medium: remaining workspace/generic/custom type resolution |
| `composes` | 13 | Low/Medium: type composition/embedding often needs cross-file type lookup |
| `returns` | 11 | Medium: remaining workspace/generic/custom return type resolution |
| Other | 25 | Analyze per edge kind |

#### `UNRS From` by edge kind

| Edge Kind | Count | Notes |
| :--- | ---: | :--- |
| `returns_to` | 31 | Mostly cross-file/dynamic call-return targets; parser should only bind same-file deterministic calls |
| `value_flow` | 14 | Remaining call/method/field value sources need language-specific checks |
| `arg_of` | 8 | Remaining call-result/function-value arguments are mostly resolver-owned |

### UNRS top files

| File | UNRS endpoints | Focus |
| :--- | ---: | :--- |
| `tsfulldemo.ts` | 51 | TypeScript dynamic calls/callbacks/import semantics |
| `gofulldemo/framework.go` | 41 | Go framework callback/route handler semantics |
| `kotlin/FuncCall.kt` | 17 | Kotlin cross-file constructors/method dispatch |
| `go/main.go` | 16 | Go callback/import/call |
| `pyfulldemo.py` | 16 | Python return/arg/dataflow and exception semantics |
| `kotlin/main.kt` | 14 | Kotlin dataflow/calls |
| `typescript/func_call.ts` | 12 | TypeScript cross-file imports and dispatch |
| `c_lang/main.c` | 9 | C call-result `arg_of` |
| `javascript/func_call.js` | 9 | JavaScript dynamic receiver calls |
| `php/FuncCall.php` | 9 | PHP dynamic calls |

## P0: planned next

### 1. ParserContext / ModuleContext input boundary

- Status: context propagation implemented; keep expanding only within parser boundary.
- Goal: give parser a typed, read-only workspace/module context input instead of passing module hints through `HandlerCtx.extras`.
- Recommended structs:

```go
type ParserContext struct {
    Workspace *WorkspaceContext
    Module    *ModuleContext
}

type WorkspaceContext struct {
    Root        string
    RepoPrefix  string
    WorkspaceID string
    ProjectID   string
}

type ModuleContext struct {
    Root          string
    Language      string
    ModuleName    string
    Dependencies  map[string]string
    WorkspacePkgs map[string]bool
    PathAliases   map[string]string
}
```

- Implemented integration:
  - Added `basetypes.ParserContext`, `WorkspaceContext`, and `ModuleContext`.
  - Added `Context *ParserContext` to `NodeEmitter`.
  - Added `ExtractPipeline.RunWithContext(filePath string, src []byte, pc *basetypes.ParserContext)`.
  - Kept `ExtractPipeline.Run(filePath string, src []byte)` as compatibility wrapper.
  - Added `NodeEmitter.ApplyImportContext(importPath, source)` so import emitters can apply path aliases and explicit workspace/dependency source hints.
  - Connected import context in C, C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, and TypeScript import emitters.
  - Added separator-equivalent matching for `/`, `.`, `::`, and `\` paths, covering Java dotted imports, Rust paths, and PHP namespaces.
  - Added ParserContext import-source e2e assertions for Go, Java, Python, TypeScript, Rust, and PHP.
  - Added `WorkspaceContext.RepoPrefix`.
  - Added `ApplyParserContextToNode`, `ApplyParserContextToToNode`, and `ApplyParserContextToEdge`.
  - `RunWithContext` now applies context before file node ID generation.
  - `NodeEmitter` now applies context to emitted nodes, generated `ToNode` endpoint IDs, and edge metadata.
  - `langutils` parser-owned materializers now apply context before generating IDs and storing directly added nodes/edges.
  - Added `ExtractionResult.Context` as a result-level fallback so direct `result.AddNode/AddEdge` paths fill context fields/meta.
  - Added optional `basetypes.ContextExtractor` interface and implemented it for pipeline, forest, and direct MyBatis extractors.
- Parser-owned uses:
  - import `Edge.Source` classification,
  - import node `Meta[basetypes.MetaSource]`,
  - path alias normalization,
  - explicit workspace/dependency hints,
  - node `RepoPrefix` / `WorkspaceID` / `ProjectID` fields,
  - generated endpoint IDs for parser-emitted unresolved targets when context exists,
  - module/workspace descriptive metadata on nodes and edges,
  - resolver-scope marking when parser can classify responsibility.
- Explicit non-goals:
  - no cross-file call/type/member binding,
  - no method dispatch resolution,
  - no replacement for codeindex/resolver.

### 2. P0 invariant regression must stay green

- No nested `UNRS`.
- Unified endpoint prefix: every edge endpoint starts with `NODE::` or `UNRS::`.
- No empty-kind endpoint: reject both `UNRS::[]` and `NODE::[]`.
- Current-file `param/local` endpoints resolve to real nodes when deterministic.
- Import `Edge.Source` is always set with `basetypes.Source*`.
- Import node source mirrors to `Meta[basetypes.MetaSource]` when an import node is emitted.
- `MetaIsExternal` remains compatibility metadata only.
- `Edge.Origin` remains parse provenance/confidence only.
- Via semantics use only `Edge.Via` with `basetypes.Via*`; legacy `MetaVia` key has been removed.

## P1: next optimization work

### 1. Further reduce deterministic `UNRS From`

- Current: 53.
- Priority edge kinds:
  - `returns_to`: 31
  - `value_flow`: 14
  - `arg_of`: 8
- First target files:
  - `gofulldemo/framework.go`
  - `pyfulldemo.py`
  - `c_lang/main.c`
  - `rust/main.rs`
- Boundary:
  - Fix only same-file AST-proven local/param/constant/call-result sources.
  - Keep cross-file/dynamic/framework dispatch as resolver-owned.
- Assertions:
  - no local/param source remains unresolved when a matching current-file node exists;
  - literal sources emit or reuse real `KindConstant` nodes;
  - unresolved call-result/function-value arguments have explicit kind and resolver scope.

### 2. New structural scan: remaining long functions

Latest scan status:

- Production Go files over 400 lines: 0.
- Production functions over 100 lines: 17.
- Previously listed long functions are done:
  - `languages/golang/query_walk.go: walkGoQuery`
  - `languages/java/handler.go: ExtractNodes`
  - `languages/typescript/handler.go: ExtractNodes`
  - `languages/rust/handler.go: ExtractNodes`
  - `languages/python/imports_relative.go: emitImportFromRelative`

#### P1-A: parser language handlers and semantic emitters

These are parser hot paths and should be split first with semantic-no-op regression.

| File / Function | Lines | Current issue | Direction |
| :--- | ---: | :--- | :--- |
| `languages/golang/query_walk.go: emitGoSelectorCall` | 147 | Temporal/SQL/config/observability/pubsub/route detection mixed in one call emitter | split into `go_selector_call_temporal.go` and framework detector append helpers |
| `languages/golang/call_edges.go: emitGoCallEdgeWithTempAdvanced` | 122 | call edge emission and Temporal metadata construction mixed | split metadata construction from edge creation |
| `languages/javascript/handler.go: ExtractNodes` | 120 | large capture switch | apply same orchestration + capture handler pattern used for Java/TS/Rust |
| `languages/golang/nodes.go: emitMethod` | 109 | method node, receiver, params, type-env, edges in one function | split receiver/shape/meta/edge helpers |
| `languages/php/symfony.go: emitSymfonyDoctrineEntities` | 110 | entity scan and node/edge emission mixed | split class scan, ORM metadata, relation emission |
| `languages/php/symfony.go: emitSymfonyRoutes` | 108 | route detection and event emission mixed | split route extraction from event edge emission |
| `languages/golang/struct_fields.go: emitGoStructFields` | 106 | struct field scan, metadata, edges, typed_as in one function | split field parse and field edge emission |
| `languages/kotlin/handler.go: ExtractNodes` | 102 | capture switch barely exceeds limit | split property/call/read-write handlers |

#### P1-B: shared expression/doc utilities

These functions affect multiple languages; split only after targeted package tests are present/green.

| File / Function | Lines | Current issue | Direction |
| :--- | ---: | :--- | :--- |
| `languages/langutils/return_usage.go: kindSet` | 200 | large return-usage spec construction | split by language/spec family or move literal sets to package-level vars |
| `languages/langutils/doc.go: ExtractDocAbove` | 162 | multi-language doc parsing in one function | split language-specific doc scanners |
| `languages/rust/dataflow_expr.go: exprSources` | 125 | expression pattern dispatch in one function | split literal/call/member/index/macro source helpers |
| `languages/csharp/dataflow_expr.go: exprSources` | 106 | expression pattern dispatch in one function | split invocation/member/object creation helpers |
| `languages/golang/dataflow_expr.go: exprSources` | 105 | expression pattern dispatch in one function | split selector/call/literal/composite helpers |

#### P2: non-hot-path or data/table-heavy long functions

These are lower priority because they are outside the main parser language hot path or mostly data/table construction.

| File / Function | Lines | Reason for P2 |
| :--- | ---: | :--- |
| `cmd/crashpool/main.go: main` | 150 | command/tool entrypoint, not parser extraction core |
| `direct/mybatis/extractor.go: Extract` | 147 | direct extractor path; split when MyBatis work resumes |
| `forest/classify.go: containsAnyWord` | 147 | classifier helper; likely keyword table refactor |
| `langmeta/builtin/data_ruby.go: init` | 104 | builtin data registration; table/data split only |

### 3. Expand language-specific semantic assertions

- Priority languages: Java, Python, Kotlin, PHP, C#, Rust.
- Minimum per language:
  - key nodes,
  - complete edge structures,
  - import `Source`,
  - builtin/std type materialization,
  - no empty-kind `UNRS`,
  - resolver-scope marking.
- Keep assertions semantic and concrete; avoid only checking counts.

### 4. Constant governance follow-up

- Keep `basetypes` as the single source of truth for node kind, edge kind, source, via, visibility, dispatch, resolver scope, and meta keys.
- Continue replacing hardcoded meta/source/via strings across `mg code sec` when found.
- Do not reintroduce legacy meta keys that have been replaced by typed edge fields.

## P2: resolver/schema boundary work

### 1. Remaining parser-owned optimization after structural split

- Re-run the long-function scan after each structural task.
- Keep all split work semantic-no-op unless the task explicitly targets UNRS reduction.
- Add focused tests before touching shared utilities such as `langutils` or dataflow expression walkers.

### 2. Remaining `UNRS To`

- Current: 348.
- Parser may still optimize:
  - unique current-file emitted symbols,
  - route handlers,
  - local/param references,
  - receiver fields/value references that AST can prove,
  - stdlib/builtin symbol materialization.
- Leave to codeindex/resolver:
  - cross-file calls,
  - method dispatch,
  - interface/inheritance implementation,
  - import path to workspace package/file,
  - dynamic runtime binding,
  - framework container injection.

### 3. UID/RID schema migration

- Status: ADR exists as `UID_RID_ADR.md`; no struct fields should be added until schema/lifecycle is approved.
- Current meaning:
  - `ID`: current readable state ID, may change from `UNRS` to `NODE` after resolver.
  - `RID`: raw parser-captured reference identity, immutable.
  - `UID`: real node unique identity, filled when resolver binds an endpoint to a real node.
- Proposed endpoint fields remain deferred:
  - `Edge.FromRID / Edge.ToRID`
  - `Edge.FromUID / Edge.ToUID`
  - optional `Node.UID`
- Risk: adding fields before resolver/materializer/database migration creates a second inconsistent ID system.

## Recommended execution order

1. Keep P0 ParserContext/import Source/global endpoint invariants always on.
2. Continue P1-A structural splits in parser language hot paths.
3. Reduce `UNRS From` only for deterministic same-file evidence.
4. Add focused semantic assertions before shared utility/dataflow walker changes.
5. Continue constant governance when touching nearby code.
6. Defer UID/RID fields until schema migration is decided.

## Common verification commands

```powershell
$env:GOCACHE = Join-Path (Get-Location) ".gocache"
go test ./testdata-parser -v -count=1 -timeout 15m
go test ./...
python ./script/analyze_unrs.py
git diff --check
```
