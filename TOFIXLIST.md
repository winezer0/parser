# Parser TOFIXLIST

> Updated: 2026-07-19
> Source: latest `go test ./testdata-parser -v -count=1 -timeout 15m` JSON files under `testdata-parser-results/`.
> Latest full verification: `go test ./...` passed, 2049 passed / 59 packages.

## Current baseline

| Metric | Current | Notes |
| :--- | ---: | :--- |
| Files | 80 | Files parsed by testdata-parser |
| Nodes | 1169 | Total parser nodes |
| Edges | 2252 | Total parser edges |
| `UNRS To` | 353 | Mostly cross-file, imports, dynamic dispatch, or unresolved workspace symbols that parser should not force-resolve in single-file phase |
| `UNRS From` | 57 | Still concentrated in cross-file/dynamic `returns_to`, `value_flow`, `arg_of`; parser-local constants/std callables/fields are now real nodes where deterministic |
| Empty-kind endpoints | 0 | Both `UNRS::[]` and `NODE::[]` are rejected by global regression assertions |
| Non-unified endpoints | 0 | Endpoints use `NODE::` or `UNRS::` prefixes |
| Nested `UNRS` | 0 | Covered by global regression assertions |
| Duplicate edge groups | 0 | Common dedup is enabled; signature ignores `Origin/Tier` and keeps highest-confidence provenance |
| import edge missing `Source` | 0 | import source is unified on `basetypes.Source*` |
| resolver-marked edges | 407 | Remaining cross-file/dynamic/import unresolved endpoints are marked `resolver_scope=codeindex` |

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
| `function` | 142 | Mostly cross-file calls, callback candidates, and call-return flows; mainly resolver-owned |
| `type` | 68 | Builtin/std/type-expression items are now materialized as real nodes where parser-local; remaining items are mostly workspace/cross-file/generic types |
| `method` | 135 | Contains method calls and dynamic dispatch; parser must avoid false local resolution |
| `import` | 58 | import path to workspace package/file is resolver-owned |
| `field` | 3 | Remaining field endpoints are external/runtime receiver properties |
| `interface` | 3 | Mostly cross-file/implementation relation, resolver-owned |
| `event` | 1 | Needs framework/event semantic confirmation |

#### `UNRS To` by edge kind

| Edge Kind | Count | Priority |
| :--- | ---: | :--- |
| `calls` | 116 | Medium: cross-file/dynamic mostly; parser only resolves unique same-file and std/builtin targets |
| `arg_of` | 79 | Medium: empty-kind callable placeholders are now explicit unresolved function/method targets; remaining items are cross-file/dynamic call arguments |
| `imports` | 58 | Low: resolver global import resolution |
| `typed_as` | 15 | Medium: remaining workspace/generic/custom type resolution |
| `reads` | 18 | Medium: remaining receiver field/typeEnv local resolution |
| `returns` | 11 | Medium: remaining workspace/generic/custom return type resolution |
| Other | 25 | Analyze per edge kind |

#### `UNRS From` by edge kind

| Edge Kind | Count | Notes |
| :--- | ---: | :--- |
| `returns_to` | 33 | Medium: mostly cross-file/dynamic call-return targets; parser should only bind same-file deterministic calls |
| `value_flow` | 16 | Medium: remaining call/method/field value sources need language-specific checks |
| `arg_of` | 8 | Medium: remaining call-result/function-value arguments are mostly resolver-owned |

### UNRS top files

| File | UNRS endpoints | Focus |
| :--- | ---: | :--- |
| `tsfulldemo.ts` | 51 | TypeScript dynamic calls/callbacks/import semantics |
| `gofulldemo/framework.go` | 41 | Go framework callback/route handler semantics |
| `go/main.go` | 16 | Go callback/import/call |
| `kotlin/FuncCall.kt` | 17 | Kotlin cross-file constructors/method dispatch |
| `pyfulldemo.py` | 16 | Python return/arg/dataflow and exception semantics |
| `rust/main.rs` | 14 | Rust arg/call/type |
| `kotlin/main.kt` | 14 | Kotlin dataflow/calls |
| `javascript/func_call.js` | 12 | JavaScript dynamic receiver calls |
| `kotlinfulldemo/App.kt` | 12 | Kotlin method/callback/type semantics |
| `typescript/func_call.ts` | 12 | TypeScript cross-file imports and dispatch |
| `c_lang/main.c` | 9 | C call-result arg_of |

## P0: fixed, must keep regression coverage

### 1. Go nested `UNRS` in `returns_to`

- Status: fixed.
- Done: Go call return edges reuse callee `ToNodeID()` and no longer wrap formatted `UNRS::...` again.
- Guard: `testdata-parser` globally rejects endpoints with repeated `basetypes.UnresolvedNodePrefix`.
- Requirement: new language/dataflow return logic must not double-wrap formatted IDs.

### 2. Unified edge endpoint format

- Status: fixed.
- Guard: `testdata-parser` globally requires edge `from/to` to start with `NODE::` or `UNRS::`.
- Requirement: production parser code must use `basetypes.ToNode` or existing resolved node IDs; do not hand-build endpoint strings.

### 3. Current-file `param/local` unresolved endpoints

- Status: fixed.
- Done: pipeline post-processing resolves endpoints against real current-file `KindParam` / `KindLocal` nodes.
- Requirement: parser may resolve single-file deterministic bindings, but must not expand into cross-file call chains.

### 4. Empty-kind endpoints

- Status: fixed.
- Done: literal/value sources now use `KindConstant`; callback/function value candidates use `KindFunction`; speculative value refs use `KindVariable`; empty `NODE::[]` callable placeholders are normalized back to explicit unresolved callable endpoints.
- Guard: `testdata-parser` rejects empty-kind endpoints for both `NODE::` and `UNRS::`.

## P1: completed, keep maintaining

### 1. Unified import Source semantics

- Status: completed using existing `basetypes.Source*`; no new `origin_tier` constants.
- Done:
  - Every import edge sets `Edge.Source`.
  - Import nodes that preserve source classification write `Meta[basetypes.MetaSource]`.
  - `MetaIsExternal` is compatibility metadata derived from `basetypes.IsExternalSource(source)`.
  - `Edge.Origin` remains parse provenance/confidence only; it is not stdlib/third_party/workspace classification.
- Requirement: new import emitters must fill both import-edge `Source` and import-node `MetaSource` when an import node is emitted.

### 2. Duplicate edge convergence

- Status: completed; duplicate edge groups are 0.
- Done:
  - Common dedup lives in `ExtractionResult` / pipeline post-processing.
  - Dedup uses business semantic signature and ignores `Origin/Tier` differences.
  - Duplicate merges preserve higher-ranked `Origin`, `Tier`, and `Confidence`.
- Requirement: when adding new edge fields, decide whether they affect `StableEdgeSignature`.

### 3. Multi-language import Source tests

- Status: first batch added.
- Covered: C, C++, Java, JavaScript, Kotlin, PHP, Python, Rust, TypeScript.
- Requirement: keep adding semantic assertions, not only non-empty checks.

## P1: still worth fixing next

### 1. Further reduce `UNRS From`

- Current: 57.
- Priority edge kinds: `returns_to`, `value_flow`, `arg_of`.
- Rationale: edge sources are more likely to be parser-local than edge targets. Remaining `UNRS From` needs per-language dataflow inspection for call target, literal, temp value, local, and param handling.
- Suggested first files:
  - `gofulldemo/calls_and_flow.go`
  - `pyfulldemo.py`
  - `c_lang/main.c`
  - `rust/main.rs`
- Suggested tests:
  - Assert no local/param source remains unresolved when a matching current-file node exists.
  - Real constant nodes are now emitted for literal endpoints; do not send them through resolver.

### 2. builtin/std type materialization

- Status: implemented for common cross-language builtin/std type endpoints.
- Current related counts: `typed_as=15`, `returns=11`, `UNRS endpoint kind=type` is 68.
- Done:
  - Literal constants are emitted as real `KindConstant` nodes with `MetaSource=SourceInline`.
  - Builtin/std types are emitted as real `KindType` nodes with `MetaSource=SourceStd` and `resolver_scope=builtin`.
  - Same-file field endpoints, parser-owned dynamic fields, nearest capture bindings, and nearest value references are resolved when deterministic.

- Latest incremental update: package-qualified std symbols are materialized when parser evidence is explicit (for example Go `time.UTC` as a std variable and Go `URL.Query().Get` helper as `net/url.Values.Get`).
- Remaining: custom workspace/generic types and dynamic framework symbols stay resolver-owned.

### 3. UID/RID ADR before changing structs

- Status: completed as `UID_RID_ADR.md`; no struct fields were added in this parser cleanup pass.
- Problem: current `Node.ID` / `ToNodeID` are current-state IDs and are not enough to model raw reference identity plus later resolved node UID.
- Current design direction:
  - `ID`: current readable state ID, may change from `UNRS` to `NODE` after resolver.
  - `RID`: Raw ID, parser-captured original reference identity, immutable.
  - `UID`: real Node unique identity, filled when resolver binds an endpoint to a real node.
- ADR defines:
  - `Node.ID / Node.UID`
  - `Edge.From/To`
  - `Edge.FromRID/ToRID`
  - `Edge.FromUID/ToUID`
  - whether `ToNode` stores RID/UID or only exposes helpers.
- Risk: implementing fields before the lifecycle is defined can create a second inconsistent ID system.

### 4. More language-specific semantic assertions

- Current global invariants are strong, but semantic assertions are still heavier for Go/TypeScript than other languages.
- Suggested priority: Java, Python, Kotlin, PHP, C#, Rust.
- Minimum per language: key nodes, key full edge structures, import Source, builtin/std type, no empty-kind UNRS, resolver_scope marking.

## P2: requires boundary decision

### 1. Remaining `UNRS To`

- Current: 353.
- Parser may continue optimizing:
  - unique current-file emitted symbols,
  - route handlers, local/param, receiver fields/value references that AST can prove,
  - stdlib/builtin symbol materialization.
- Leave to codeindex/resolver:
  - cross-file calls,
  - method dispatch,
  - interface/inheritance implementation,
  - import path to workspace package/file,
  - dynamic language runtime binding and framework container injection.

### 2. Module file assisted context

- Current `SourceImport=23`.
- Problem: `go.mod`, `package.json`, `tsconfig.json`, `Cargo.toml`, `composer.json`, and similar module files are not parser context inputs.
- Recommendation: decide whether this belongs to parser input context or codeindex workspace context before implementation.

## Recommended execution order

1. Keep P0 global invariants always on.
2. Keep reducing `UNRS From` only when single-file AST evidence is deterministic.
3. Add more language-specific semantic assertions.
4. Decide module-file context ownership last.
5. Implement UID/RID fields only after a separate schema migration decision.

## Common verification commands

```powershell
$env:GOCACHE = Join-Path (Get-Location) ".gocache"
go test ./languages/golang -run "TestGoDataflow_CallReturnsTo|TestGoDataflow_ReturnPosition" -v -count=1
go test ./testdata-parser -v -count=1 -timeout 15m
go test ./...
python ./script/analyze_unrs.py
```
