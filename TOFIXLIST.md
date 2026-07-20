# Parser TOFIXLIST

> Updated: 2026-07-20
> Source: `go test ./... -count=1`, `go test ./testdata-parser -count=1 -timeout 15m`, `go test ./testdata-forest -count=1 -timeout 15m`, `python ./script/analyze_unrs.py`, structural scans, and targeted semantic assertions under `parser/`.
> Latest verification: `go test ./languages/typescript -count=1`, `go test ./testdata-parser ./testdata-forest -count=1 -timeout 15m`, `go test ./... -count=1`, `python ./script/analyze_unrs.py`, structural scans, and `git diff --check` passed.

## Current baseline

| Metric | Current | Notes |
| :--- | ---: | :--- |
| Files | 80 | Files parsed by testdata-parser |
| Nodes | 1183 | Total parser nodes |
| Edges | 2268 | Total parser edges |
| `UNRS To` | 322 | Mostly cross-file, imports, dynamic dispatch, or unresolved workspace symbols that parser must not force-resolve in single-file phase |
| `UNRS From` | 53 | Concentrated in `returns_to`, `value_flow`, `arg_of`; parser may reduce only deterministic same-file sources |
| Empty-kind endpoints | 0 | Both `UNRS::[]` and `NODE::[]` stay forbidden |
| Non-unified endpoints | 0 | Edge endpoints use `NODE::` or `UNRS::` prefixes |
| Nested `UNRS` | 0 | Covered by global regression assertions |
| Duplicate edge groups | 0 | Stable signature includes `from/to/kind/source_file/line/source/alias/arg_count/meta` and ignores provenance upgrades |
| import edge missing `Source` | 0 | Import Source uses `basetypes.Source*` |
| resolver-marked edges | 373 | Remaining cross-file/dynamic/import unresolved endpoints are marked `resolver_scope=codeindex` |
| `UNRS From` same-file real node candidates | 0 | Current baseline has no safe same-file function/method/type node candidate for `From` replacement |
| `UNRS From` import-only name matches | 2 | Kotlin constructor names match import nodes only; keep resolver-owned |
| legacy `MetaVia` writes | 0 | Via semantics are held by `Edge.Via`; `MetaVia` remains removed |

### Current import Source distribution

| Source | Count | Notes |
| :--- | ---: | :--- |
| `local` | 61 | Relative/local include/local module detected by parser |
| `std` | 40 | Standard library or language builtin library |
| `import` | 23 | Parser lacks enough workspace/module evidence; leave to resolver |
| `dep` | 12 | Third-party dependency detected by parser |

### Current UNRS distribution

#### By endpoint kind

| Kind | Count | Notes |
| :--- | ---: | :--- |
| `function` | 112 | Mostly cross-file calls, callback candidates, and call-return flows |
| `method` | 130 | Method calls and dynamic dispatch; parser must avoid false local binding |
| `type` | 69 | Builtin/std deterministic types are materialized; remaining are workspace/generic/custom types |
| `import` | 58 | Import path to workspace package/file is resolver-owned |
| `interface` | 3 | Cross-file/implementation relation |
| `field` | 3 | External/runtime receiver properties |

#### `UNRS To` by edge kind

| Edge Kind | Count | Priority |
| :--- | ---: | :--- |
| `calls` | 110 | P1: only unique same-file and parser-owned std/builtin targets |
| `arg_of` | 79 | P1: same-file call-result/function-value arguments only |
| `imports` | 58 | Resolver: global import/package binding |
| `extends` | 18 | Resolver unless same-file deterministic |
| `reads` | 16 | P1: receiver field/typeEnv local evidence only |
| `typed_as` | 7 | P1/P2: same-file or builtin/std type evidence only |
| `composes` | 13 | Resolver unless same-file type embedding is explicit |
| `returns` | 7 | P1: same-file or builtin/std return type evidence only |
| Other | 15 | Analyze per edge kind before changing; current baseline has no unresolved `captures` endpoints |

#### `UNRS From` by edge kind

| Edge Kind | Count | Notes |
| :--- | ---: | :--- |
| `returns_to` | 31 | Mostly cross-file/dynamic call-return targets; bind only same-file deterministic calls |
| `value_flow` | 14 | Remaining call/method/field value sources need language-specific checks |
| `arg_of` | 8 | Remaining call-result/function-value arguments are mostly resolver-owned |

### UNRS top files

| File | UNRS endpoints | Focus |
| :--- | ---: | :--- |
| `tsfulldemo.ts` | 37 | TypeScript dynamic calls/callbacks/import semantics |
| `framework.go` | 39 | Go framework callback/route handler semantics |
| `FuncCall.kt` | 17 | Kotlin cross-file constructors/method dispatch |
| `main.go` | 16 | Go callback/import/call |
| `pyfulldemo.py` | 13 | Python return/arg/dataflow and exception semantics |
| `main.kt` | 14 | Kotlin dataflow/calls |
| `func_call.ts` | 12 | TypeScript cross-file imports and dispatch |
| `cmd_exec\\interface_impl.h` | 9 | C/C++ header declarations and includes |
| `main.c` | 9 | C call-result `arg_of` |
| `func_call.js` | 9 | JavaScript dynamic receiver calls |
| `FuncCall.php` | 9 | PHP dynamic calls |

## P0: invariants and completed architecture

### 1. ParserContext / ModuleContext boundary is now completed

Implemented and should be kept stable:

- `basetypes.ParserContext`, `WorkspaceContext`, `ModuleContext`.
- Unified extractor interface: `Extract(filePath string, src []byte, pc *ParserContext)`; nil context preserves compatibility.
- `NodeEmitter.Context`; `ExtractionResult` remains sink-only and must not carry parser context.
- `basetypes.PrepareFileNode` is the unified file-node preparation entry for pipeline, forest, and direct extractors.
- `ApplyParserContextToNode`, `ApplyParserContextToToNode`, `ApplyParserContextToEdge`.
- Context propagation through parser/direct/forest/crashpool/indexer paths.
- Parser-owned manual node/edge additions use context-aware helpers.
- Import path alias normalization and import `Edge.Source` classification.
- Node and generated ToNode IDs carry repo/workspace/project scope when `ParserContext` exists.
- Pre-AddBatch validation catches unscoped parser output before graph writes.
- Synthetic ParserContext regression assertions exist for Go, TypeScript, JavaScript, and direct MyBatis paths.

Boundary:

- ParserContext enriches parser-owned IDs and metadata only.
- Parser must not do cross-file call/type/member binding.
- Parser must not rewrite already-resolved `Edge.To` into another resolved node.
- Resolver/codeindex owns cross-file imports, dynamic dispatch, inheritance implementation, DI/framework runtime binding.

### 2. P0 invariant regression must stay green

- No nested `UNRS`.
- No empty-kind endpoint: reject both `UNRS::[]` and `NODE::[]`.
- Every edge endpoint starts with `NODE::` or `UNRS::`.
- Current-file `param/local` endpoints resolve to real nodes when deterministic.
- Import edges always set `Edge.Source` with `basetypes.Source*`.
- Import node source mirrors to `Meta[basetypes.MetaSource]` when an import node is emitted.
- `MetaIsExternal` remains compatibility metadata only.
- `Edge.Origin` remains parse provenance/confidence only.
- Via semantics use only `Edge.Via` with `basetypes.Via*`; do not reintroduce `MetaVia`.
- Raw `.ToNodeID()` production calls outside `basetypes` remain prohibited; use context-aware helpers.
- Parser-owned materializer may only create constant/builtin/std endpoints; cross-file, first-party unresolved, and dynamic receiver targets stay resolver-owned.

## P1: next implementation list

### 1. Reduce deterministic same-file `UNRS From`

Current target: 53 remaining `UNRS From` endpoints.

Current scan result:

- Same-file real node candidates: 0.
- Same-file import-only name matches: 2, both remain resolver-owned.
- Therefore do not blindly reduce the current baseline by name matching.

Priority:

1. `returns_to` 31
2. `value_flow` 14
3. `arg_of` 8

Rules:

- Fix only same-file AST-proven local/param/constant/call-result sources.
- If matching current-file node is unique, emit/use its resolved `NODE::` ID.
- If evidence is ambiguous, cross-file, dynamic, framework-driven, or typeEnv-dependent, keep `UNRS` and mark resolver scope.
- Add language-specific semantic assertions before each reduction.

First files to inspect:

- `framework.go`
- `pyfulldemo.py`
- `main.c`
- `main.rs`
- `FuncCall.kt`

### 2. Reduce deterministic same-file `UNRS To`

Parser-owned candidates:

- unique same-file emitted functions/types/constants,
- route handlers where callback symbol is same-file and unambiguous,
- receiver fields/value references proven by local typeEnv,
- stdlib/builtin symbols that should be materialized by parser-owned scope.

Resolver-owned and should remain unresolved:

- cross-file calls/import package targets,
- method dispatch/interface dispatch,
- inheritance across files,
- DI/container/framework runtime binding,
- dynamic language property access without local proof.

### 3. Expand semantic assertions

Current status:

- TypeScript interface heritage: covered by `languages/typescript/interface_heritage_test.go`.
- PHP `use` import type, grouped function import, grouped const import, alias handling: covered by `languages/php/extractor_basic_test.go`.
- Java React Native module name priority and Fabric props: covered by `languages/java/react_native_test.go`.
- Kotlin object and companion dispatch/read behavior: covered by `languages/kotlin/nodes_test.go`, `extractor_core_test.go`, and `extractor_member_spring_test.go`.
- C function signature params/return and function pointer typedef: covered by `languages/c_lang/extractor_semantic_test.go`.
- Rust impl method membership and trait implementation edges: covered by `languages/rust/semantic_impl_test.go`.

Remaining priority languages for stronger end-to-end assertions: Python, C#, JavaScript/TypeScript testdata output quality.

Minimum per language:

- key node IDs and context scope,
- complete edge structures, not only counts,
- import `Source`,
- builtin/std type materialization,
- no empty-kind `UNRS`,
- resolver-scope marking for cross-file/dynamic leftovers.

### 4. Structural cleanup in parser hot paths

Production Go files over 400 lines: 0.
Production functions over 100 lines: 0.
Production raw `NODE::`/`FUNC::`/`UNRS::` formatted string writes outside `basetypes`: 0.
Production raw `.ToNodeID()` calls under `parser/languages`: 0.
Production `ToNodeIDWithContext(..., nil)` calls: 0.
Production raw meta string keys in `Meta[...]` and `map[string]any{...}`: 0.

Scan note:

- Use Go AST positions for function length. Brace-count scans are not reliable because strings such as `"{"` can create false positives.
- Remaining raw `NODE::`/`UNRS::` mentions outside `basetypes` are comments only, not ID construction.
- `langmeta/builtin.MakeToNodeID` remains a context-free compatibility API and is not a parser/languages emit path.
- TypeScript NestJS DI/dispatch emit helpers now pass `NodeEmitter` through local helper calls; `EdgeConsumes`, `EdgeProvides`, `EdgeCalls`, `EdgeEmits`, and synthetic DI event nodes are context-aware resolved parser-owned events.
- Removed false positives from the structural backlog: `typescript/edges.go: emitTSInterfaceHeritage`, `php/imports.go: phpUseImportType`, `java/react_native.go: extractJavaRNModuleNames`, `kotlin/helpers.go: kotlinObjectName`, and `c_lang/helpers.go: extractCSignature`.
- `emitTSInterfaceHeritage` was still split as a small semantic cleanup because it owns TypeScript interface heritage behavior.
- `languages/golang/query_walk.go: emitGoSelectorCall` has been split into selector match extraction, deferred-call construction, Temporal enrichment, and framework-event append helpers.
- `languages/golang/call_edges.go: emitGoCallEdgeWithTempAdvanced` has been split into edge construction, receiver metadata, Temporal wrapper, Temporal metadata, and spawn-edge helpers.
- `languages/javascript/handler.go: ExtractNodes` has been split into extraction state, capture dispatch, call/property/variable collectors, and context storage helpers.
- `languages/php/symfony.go: emitSymfonyRoutes` and `emitSymfonyDoctrineEntities` have been split into route/entity extraction structs and focused node/edge builders.
- `languages/golang/nodes.go: emitMethod` has been split into method info extraction, node construction, metadata enrichment, param type recording, and member_of emission helpers.
- `languages/golang/struct_fields.go: emitGoStructFields` has been split into field-list lookup, declaration parsing, named field emission, shape collection, embedded field emission, and compose-edge helpers.
- `languages/langutils/doc.go: ExtractDocAbove` has been split into scan-end calculation, per-language line dispatch, line-comment scanning, block-comment scanning, and prefix-strip helpers.
- `languages/rust/dataflow_expr.go: exprSources` has been split into identifier, call, scoped identifier, literal, child, branch, match, struct, and aggregate source helpers.
- `languages/golang/dataflow_expr.go: exprSources` has been split into identifier, selector, call, field-child, binary, first-non-empty-child, and aggregate child helpers.

#### P1-A: parser language handlers and semantic emitters

No current P1-A hot-path parser language handler remains over 100 lines.

#### P1-B: shared expression/doc utilities

No current P1-B parser shared expression/doc utility remains over 100 lines.

## P2: deferred boundary/schema work

### 1. Non-hot-path long functions

No current production function remains over 100 lines by Go AST position scan.

### 2. UID/RID schema migration

Status: deferred; ADR exists in `UID_RID_ADR 设计.md`.

Current meaning:

- `ID`: current readable state ID; may change from `UNRS` to `NODE` after resolver.
- `RID`: raw parser-captured reference identity; immutable.
- `UID`: real node unique identity; filled when resolver binds endpoint to a real node.

Do not add `Edge.FromRID/ToRID/FromUID/ToUID` or `Node.UID` until resolver/materializer/database migration is designed together.

### 3. Constant governance maintenance

- Keep `basetypes` as the single source of truth for node kind, edge kind, source, via, visibility, dispatch, resolver scope, and meta keys.
- Continue replacing hardcoded meta/source/via strings when touching nearby code.
- Do not reintroduce legacy meta keys replaced by typed fields.

## Recommended execution order

1. Keep P0 invariant checks green.
2. Add semantic assertions for the language/file being changed.
3. Reduce deterministic same-file `UNRS From` first.
4. Reduce deterministic same-file `UNRS To` only when proof is local and unique.
5. Run structural splits as semantic-no-op changes.
6. Defer UID/RID schema fields until resolver/database migration is approved.

## Common verification commands

```powershell
$env:GOCACHE = Join-Path (Get-Location) ".gocache"
cd parser
go test ./testdata-parser -v -count=1 -timeout 15m
go test ./... -count=1
python ./script/analyze_unrs.py
git diff --check
```
