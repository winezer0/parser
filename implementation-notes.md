# Implementation Notes

本文件记录实现过程中规范未明确说明而必须做出的决策、需修改的内容、权衡取舍以及其他需要了解的信息。

---

## 迁移记录 #001：文件节点统一使用 canonical Node ID

**决策日期**：2026-07-18  
**状态**：已实施，待测试验证  
**影响模块**：`pipeline/handler.go`、`forest/extractor.go`、`direct/mybatis/extractor.go`

### 背景

三个文件节点入口曾直接把 `filePath` 写入 `Node.ID`。裸路径不是由 `ToNode` 编码的 canonical ID，导致文件节点与函数、类型、边目标处于不同的 ID 命名空间。

### 决策

1. 三个入口均在构造 `KindFile` 节点后调用既有的 `Node.InitID()`。
2. `Node.InitID()` 内部使用 `ToNode.InitID()` 生成 ID，因此文件节点也统一经 `ToNode` 生成 canonical 字符串。
3. 不新增任何 `ToNode`、`Node` 或 Node ID 字段。
4. 不保留裸 `filePath` ID 的兼容分支；已有索引数据需要由上游 indexer 重建。
5. `WorkspaceID`、`ProjectID` 由 indexer 在 parser 之后添加，继续作为索引作用域元数据，不进入 parser 阶段 canonical ID。

### 取舍

- 选择 `Node.InitID()` 而非在三个入口重复构造 `ToNode`，以复用现有统一编码规则并避免字段顺序漂移。
- 本次不处理跨文件 unresolved resolver、图持久化或边回写；当前仓内没有对应的全局实现，不能在 parser 内猜测上游索引协议。

### 验证要求

- 文件节点 ID 必须具有 canonical `NODE::` 前缀，且不等于原始 `filePath`。
- 由文件节点发出的边必须使用该 canonical ID 作为 `From`。
- 所有相关测试使用硬编码源码和完整 ID 字符串断言。

---

## 迁移记录 #002：文件节点 ID 生成前写入 PkgName，Go import source 明确分层

**决策日期**：2026-07-18  
**状态**：已实施，待测试验证  
**影响模块**：`pipeline/handler.go`、`languages/golang/imports.go`、`langmeta/stdlib`

### 背景

`ExtractPipeline.Run` 先创建文件节点并调用 `InitID()`，语言 handler 后续才填充 `NodeEmitter.PkgName`。这会导致 file node 的 `Node.PkgName` 被 `FillPkgNames` 补齐，但 `Node.ID` 中没有同步的 package 字段。

Go import source 旧逻辑把首段不含点号的路径都归为 `SourceStd`，会把 `myapp/internal/foo` 这类工作区内部路径误判为标准库。

### 决策

1. Pipeline 在创建 file node 前调用 `langutils.DerivePackageName`，并把结果同时写入 `fileNode.PkgName` 与 `em.PkgName`。
2. Handler 仍可按语言逻辑覆盖 `em.PkgName`，但 file node 的 ID 已携带首次推导出的包名。
3. Go 标准库判断改为复用 `langmeta/stdlib` 的标准库表，不再仅靠首段是否含点号。
4. Go import source 分层为：标准库 `SourceStd`、第三方 dotted path `SourceDep`、其余未判定/工作区路径 `SourceImport`。

### 验证要求

- Go file node 的 `PkgName` 字段和 canonical ID 内的 `PkgName` 字段一致。
- `fmt`、`net/http` 为 `SourceStd`，`github.com/acme/sdk` 为 `SourceDep`，`myapp/internal/user` 为 `SourceImport`。

---

## 迁移记录 #003：Java Spring route 仅补同文件 handler 关联边

**决策日期**：2026-07-18  
**状态**：已实施，待测试验证  
**影响模块**：`languages/java/java_routes.go`

### 背景

Java Spring `@GetMapping("/")` 会生成 `KindEvent` 路由节点，但该节点没有与当前文件内的 handler 方法建立关联，导致 `CmdController.java` 中的 route event 成为孤立节点。

### 决策

1. Parser 阶段只补同文件内的 `EdgeHandlesRoute`：handler method -> route event。
2. 不在 parser 中解析 route 到跨文件业务实现的调用链；跨文件关联仍由 codeindex resolver/semantic 完成。
3. route event 节点继续通过 `Node.InitID()` 生成 canonical `NODE::` ID。
4. `handles_route` 的目标通过 `basetypes.ToNode{ID: routeID, IsResolved: true}` 生成，避免手写 To 字符串。

### 取舍

- 选择复用现有 `EdgeHandlesRoute`，不新增边类型。
- 通过注解 AST 向上查找所属 `method_declaration`，再匹配已发射的当前文件 method 节点；如果找不到 method，则保留 route event 节点但不猜测跨文件目标。

### 验证要求

- Spring route event 节点 ID 仍为 canonical `NODE::[event]` 格式。
- 当前文件 handler 方法必须通过 `handles_route` 指向该 route event。
- Java testdata 中 `cmd_exec/CmdController.java` 的 `event:/` 不应再孤立。

---

## 迁移记录 #004：当前文件 param/local 绑定统一解析为 NODE

**决策日期**：2026-07-18  
**状态**：已实施，待测试验证  
**影响模块**：`languages/langutils/local_bindings.go`、`pipeline/handler.go`

### 背景

`testdata-parser` 结果中大量数据流边以 `UNRS::[param]` 或 `UNRS::[local]` 作为 `From` 端点。形参与局部变量是当前文件 AST 中已发射的真实节点，不需要 codeindex 跨文件解析。

### 决策

1. 在 pipeline P2 全部处理完成后，增加当前文件局部绑定收敛步骤。
2. 仅处理当前文件内已存在的 `KindParam` / `KindLocal` 节点和对应边端点。
3. 如果节点 ID 仍为 `UNRS::`，解析旧 ToNode 中的 `PosIndex` 等定位字段，改写为 resolved `NODE::` ID。
4. 建立 oldID -> newID 映射，并同步重写当前文件结果中的边 `From` / `To`。
5. 不解析 import、跨文件 calls、跨文件 extends/implements；这些仍由 codeindex 处理。

### 取舍

- 选择跨语言后处理，而不是逐个语言修散点数据流代码，避免各语言 param/local ID 规则继续漂移。
- 只使用当前 `ExtractionResult.Nodes` 建索引，不读取其他文件、不推测跨文件符号。
- 保留旧 ID 中的 `PosIndex`，避免同一行多参数或解构参数重名时发生碰撞。

### 验证结果

- `testdata-parser` 总边数：2272。
- `UNRS To`：从 963 降至 888。
- `UNRS From`：从 506 降至 183。
- 所有 testdata 中的 `KindParam` / `KindLocal` 节点均已使用 `NODE::` 前缀。

---

## 迁移记录 #005：Go 参数节点使用 identifier 真实列号

**决策日期**：2026-07-18  
**状态**：已实施并通过测试  
**影响模块**：`languages/golang/function_shape.go`、`languages/golang/dataflow.go`、`languages/golang/handler.go`

### 背景

Go 参数节点原先使用函数声明行号创建，并未写入参数 identifier 的 `StartCol`，导致真实 param 节点列号退化为默认值 `0`。同时数据流初始化阶段会按函数行号合成 `UNRS::[param]` 端点，进一步产生 `StartCol=-1` 的未解析参数边。

### 决策

1. Go 参数节点改为使用参数名 identifier 的 AST `StartPoint/EndPoint` 填充 `StartLine/StartCol/EndCol`。
2. `MetaPosition` 按每个参数 identifier 递增，修正 `func Add(a, b int)` 中 `a/b` 共用位置索引的问题。
3. Go dataflow 初始化不再优先合成参数 `UNRS` ID，而是通过当前文件已发射的 `EdgeParamOf` 反查真实参数节点 ID。
4. 仅当参数名称存在但真实节点缺失时保留 fallback `UNRS`，作为异常兜底；正常 parser 输出不应再出现 param/local unresolved 端点。

### 验证结果

- `go test ./languages/golang -v -count=1` 通过。
- `go test ./languages/langutils -run TestResolveFileLocalBindings -v -count=1` 通过。
- `go test ./testdata-parser -v -count=1 -timeout 15m` 通过。
- `go test ./...` 通过。
- `parser/testdata-parser-results` 中未检出 `UNRS::[param]` 或 `UNRS::[local]`。

---

## 迁移记录 #006：非统一边端点统一迁移为 ToNode ID

**决策日期**：2026-07-18  
**状态**：已实施并通过测试  
**影响模块**：`languages/golang/handler.go`、`languages/php/extractor.go`、`sql/sql_extract.go`、`basetypes/const_node_kind.go`

### 背景

`testdata-parser` 结果中仍有 34 条边端点不是 `NODE::` 或 `UNRS::` 前缀：Go 顶层 `references.from` 使用原始文件路径，PHP 顶层 `calls.from` 使用原始文件路径，Go SQL 表/列目标使用历史 `db::` / `col::` 短 ID。

### 决策

1. Go 顶层 type/value/write/reference 等后处理找不到 enclosing function 时，caller 使用当前文件节点 `em.FileID`，不再使用原始 `filePath`。
2. PHP 调用边找不到 enclosing function 时，caller 使用当前文件节点 `em.FileID`。
3. SQL `TableNodeID` / `ColumnNodeID` 改为通过 `basetypes.ToNode` 生成统一 `NODE::` ID。
4. 数据库方言写入 `PkgName`，表的 `schema.table` 写入 `QualName`，列的所属表写入 `TypeName`，列完整名写入 `QualName`。
5. `KindTable` / `KindColumn` 注释同步更新为统一 ToNode ID 规范。

### 验证结果

- `go test ./sql -v -count=1` 通过。
- `go test ./languages/golang -v -count=1` 通过。
- `go test ./languages/php -v -count=1` 通过。
- `go test ./testdata-parser -v -count=1 -timeout 15m` 通过。
- `go test ./...` 通过。
- `parser/testdata-parser-results` 中非 `NODE::` / `UNRS::` 边端点从 34 降为 0，且未检出 `db::` / `col::`。

## 2026-07-18 import source and edge dedup maintenance

- Reused existing `basetypes.Source*` constants for import source classification; did not introduce `origin_tier` to avoid mixing import source with `Edge.Origin` / `Edge.Tier` confidence provenance.
- `Edge.Source` is the primary import source field. Import nodes that retain classification write `Meta[basetypes.MetaSource]`. `MetaIsExternal` is derived from `basetypes.IsExternalSource(source)` for compatibility only.
- For Java/Kotlin/C#/Rust/PHP imports without workspace context, non-stdlib imports use `SourceImport` so codeindex/resolver can complete global ownership later. Go, Python, JS/TS mark parser-deterministic stdlib/dependency/local imports directly.
- Public edge deduplication is implemented in `ExtractionResult`/pipeline post-processing and keeps the first edge for each stable full edge signature.

## 2026-07-18 UNRS tiered cleanup

- Empty-kind unresolved endpoints (`UNRS::[]`) were caused by literal/value sources and callback/reference candidates that created `ToNode` without `NodeKind`.
- Literal dataflow sources now use `basetypes.LiteralToNodeID`, which encodes them as `KindConstant` instead of an empty kind.
- Function-value callback candidates now target `KindFunction`; speculative value-reference candidates target `KindVariable`.
- Added same-file unique symbol endpoint resolution after local/param binding resolution. It resolves only unique current-file symbols and includes `TypeName` in the key to avoid incorrectly rewriting method calls such as `Runtime.exec` to a same-named local method.
- Remaining unresolved cross-file/dynamic/import endpoints are marked with `MetaResolverScope=codeindex` and `MetaResolverReason=cross_file_or_dynamic`; unresolved constants are not marked as resolver-owned.
- Added `script/analyze_unrs.py` for repeatable UNRS distribution analysis.

## 2026-07-18 duplicate edge signature refinement

- Edge deduplication now uses a business semantic signature that excludes `Origin` and `Tier`; duplicate edges differing only by provenance are merged.
- When duplicates merge, the retained edge upgrades to the highest-ranked `Origin` and highest `Confidence` metadata.
- `testdata-parser` JSON output now includes `origin`, `tier`, `alias`, and `arg_count` so duplicate analysis does not collapse semantically different import bindings such as default-import aliases.



## 2026-07-18 parser-owned literal/type/field/capture materialization

- User decision: literal constants and builtin/std types should be materialized as real parser nodes, not left as resolver-owned UNRS endpoints.
- Added langutils.MaterializeParserOwnedEndpoints in pipeline post-processing after same-file symbol resolution. It rewrites UNRS::[constant] endpoints to real KindConstant nodes with MetaSource=SourceInline and records ConstValues.
- Builtin/std type endpoints in type-context edges are rewritten to real KindType nodes with MetaSource=SourceStd and resolver_scope=builtin. These nodes are classification artifacts and do not enter codeindex cross-file resolver flow.
- Same-file symbol resolution now uses emitter language as fallback when an unresolved endpoint omitted Language, allowing deterministic same-file functions/types to resolve without changing parser boundaries.
- Added same-file field endpoint convergence. It resolves receiver fields using MetaReceiverType, TypeName, or member_of ownership, and backfills MetaReceiverType when the real field node identifies the owner type.
- Added nearest-previous local/param/variable convergence for closure captures. This only binds current-file deterministic captures and leaves false-positive/dynamic captures for language-specific cleanup.
- Remaining UNRS endpoints are still resolver-owned only when they represent cross-file symbols, imports, method dispatch, dynamic calls, generic/workspace types, or framework runtime binding.
- Verification: go test ./... passed with 2021 tests in 59 packages. Current testdata-parser baseline: nodes=1101, edges=2252, UNRS To=520, UNRS From=105, resolver-marked edges=608.

## 2026-07-19 same-file endpoint convergence pass

- Added compatible same-file symbol resolution: unresolved function/method endpoints may bind to the unique current-file function/method symbol; unresolved type endpoints may bind to unique current-file type/interface/generic-param symbols. Callable fallback is disabled when edge receiver_type is present and no exact receiver match exists, to avoid resolving external calls such as Runtime.exec to local methods.
- Added nearest value-reference convergence for reads/sends/recvs and value_flow/arg_of sources. This fixes parser-local refs emitted with speculative kind=type/function when a real current-file local/param/variable binding is available before the use line.
- Added builtin type normalization for parser-owned type expressions such as C# string[] and Go named return type fragments like result string.
- Added parser-owned dynamic field materialization for JavaScript/TypeScript/Python writes. These create local field nodes from this/self assignments and allow later same-file reads to reuse that field node.
- C++ constructor call tests now expect same-file class constructor targets to resolve to the real KindType node instead of remaining UNRS.
- Verification: go test ./... passed with 2029 tests in 59 packages. Current testdata-parser baseline: nodes=1115, edges=2252, UNRS To=428, UNRS From=95, resolver-marked edges=511.

## 2026-07-19 Go nominal receiver field artifacts

- User accepted parser-owned field artifacts for Go nominal receiver access under strict same-file evidence.
- Go field materialization now handles reads and writes only when the edge source is a resolved current-file method and the field endpoint/edge metadata provides a concrete receiver type. Function-level selector reads without receiver evidence remain unresolved for resolver/codeindex.
- Existing declared fields still win through the field index; artifacts are only created when no same-file field node exists for receiver+field.
- Verification: go test ./... passed with 2031 tests in 59 packages; refreshed testdata-parser baseline is nodes=1121, edges=2252, UNRS To=422, UNRS From=90, resolver-marked edges=502.

## 2026-07-19 callable endpoint and Go builtin materialization

- Added same-file callable endpoint convergence for receiver-qualified calls and call-result sources. It resolves only when the receiver type maps to a unique current-file method. Unknown receiver calls are intentionally not bound to same-name functions to avoid false positives.
- Kotlin receiver calls now benefit from local typed_as/value-flow type hints, so current-file calls such as App.create/app.transform can resolve without crossing file boundaries.
- Go builtin/helper call endpoints are materialized as parser-owned std KindFunction nodes with resolver_scope=builtin. Covered examples include make, len, copy, string and other predeclared builtins.
- Updated JavaScript/PHP tests to accept resolved same-file callable nodes while preserving receiver/arg-count assertions.
- Verification: go test ./... passed with 2035 tests in 59 packages; refreshed testdata-parser baseline is nodes=1128, edges=2252, UNRS To=409, UNRS From=85, resolver-marked edges=484.


## 2026-07-19 parser-owned std callable and empty-kind endpoint convergence

- Added `NormalizeEmptyKindEndpoints` before same-file symbol convergence. It rewrites `NODE::[]` callable placeholders and `UNRS::[method]::[]` method placeholders into explicit `KindFunction` / `KindMethod` endpoints generated through `basetypes.ToNode`.
- Expanded parser-owned std/builtin callable materialization for C, C++, C#, Java, Kotlin, Python, Rust, JavaScript, TypeScript, and PHP where the function/method name is a well-known language or standard-library artifact. These become real `KindFunction` nodes with `MetaSource=SourceStd` and `resolver_scope=builtin` and do not enter codeindex resolver flow.
- Added Python lowercase `any`, Go `slice` pseudo type, and exact Go `time` stdlib root handling so parser-owned builtin/std type materialization covers existing type-expression artifacts.
- Same-line field convergence now handles field value-flow targets using resolved read/write anchors, and `this`/`self` field endpoints can bind through the enclosing method receiver when present.
- Added global testdata-parser enforcement that all unified edge endpoints, not only unresolved endpoints, must have a non-empty node kind.
- Wrote `UID_RID_ADR.md` to freeze the ID/RID/UID lifecycle before any future struct changes.
- Verification: go test ./testdata-parser -count=1 -timeout 15m and go test ./... passed. Current testdata-parser baseline: nodes=1167, edges=2252, UNRS To=353, UNRS From=60, resolver-marked edges=410.


## 2026-07-19 parser-owned std package symbol materialization

- Added targeted parser-owned materialization for explicit std package symbols instead of broad dynamic method-name binding.
- Go `time.UTC` is reclassified from an unresolved function-like argument endpoint to a real std `KindVariable` node.
- Go `URL.Query().Get` return sources carrying `semantic_category=query_get` are materialized as `net/url.Values.Get` std method nodes. Generic `Get` calls without this parser evidence remain resolver-owned.
- Verification: `go test ./languages/langutils -count=1`, `go test ./testdata-parser -count=1 -timeout 15m`, and `go test ./...` passed with 2048 tests in 59 packages. Current testdata-parser baseline: nodes=1169, edges=2252, UNRS To=353, UNRS From=57, resolver-marked edges=407.


## 2026-07-19 parser-owned materializer structural refactor

- Split parser-owned endpoint materialization by responsibility: entry/state, rule dispatch, constants, builtin/std handling, helpers, and tests. All parser-owned files now stay below the 400-line project guideline.
- Replaced the central `materialize` if-chain with table-driven `parserOwnedRule` dispatch. Language-specific std cases are rule entries instead of hard-coded branches in the generic materializer.
- Converted known std symbol classification to a small table keyed by language/package/name. `time.UTC` remains the only parser-owned std variable special case; generic std selector arguments such as `os.ModePerm` remain unresolved unless explicitly whitelisted.
- Split parser-owned tests into constants, builtin, std, and helpers. Added semantic assertions for std node `MetaSource=std`, `resolver_scope=builtin`, `net/url.Values.Get` qual name, and the negative `os.ModePerm` selector case.
- Verification: `go test ./languages/langutils -count=1`, `go test ./testdata-parser -count=1 -timeout 15m`, and `go test ./...` passed with 2049 tests in 59 packages. Current UNRS baseline unchanged: UNRS To=353, UNRS From=57.


## 2026-07-19 multi-language E2E semantic assertions

- Added independent end-to-end semantic assertions for Java, Python, Kotlin, PHP, and Rust without changing parser/materializer behavior.
- Assertions cover import Source semantics, std/builtin materialized node metadata, resolver-owned dynamic/cross-file endpoints, current-file field/member relationships, inline constants, route event metadata, and selected value/call/return edges.
- Kept assertions in `testdata-parser/parser_e2e_semantic_assertions_test.go` instead of expanding the already-large `parser_assertions.go`; new file is 202 lines.
- Verification: `go test ./testdata-parser -count=1 -timeout 15m`, `go test ./...`, `python script/analyze_unrs.py`, and `git diff --check` passed. UNRS baseline unchanged: UNRS To=353, UNRS From=57.

## 2026-07-19 parser assertion file split

- Split the former large testdata-parser/parser_assertions.go into focused assertion files by registry/helpers, Go full-demo groups, TypeScript full-demo, vuln-scenario groups, and group-level cross-file checks.
- Extracted small assertion helper functions where split files still had over-100-line assertion bodies.
- No assertion behavior change intended; imports were adjusted only to keep the split files buildable.
- Verification: go test ./testdata-parser -count=1 -timeout 15m, go test ./..., python script/analyze_unrs.py, and git diff --check passed. UNRS baseline unchanged: UNRS To=353, UNRS From=57.

## 2026-07-19 all-project meta key constantization

- Constantized remaining hard-coded metadata keys across parser, codeindex, semantic, and mgsast scan scope. Direct `Meta["..."]`, local `meta["..."]`, and `Meta: map[string]any{"...": ...}` forms now use `basetypes.Meta*` constants.
- Added missing shared keys for module replace metadata, route names, std imports, parser/codeindex JSON meta wire fields, numeric meta fields, and selected C++/dataflow keys.
- Added shared value constants for common parser-owned meta values: goroutine mode, static dispatch, Symfony framework marker, and EF Core/Symfony `MetaVia` values.
- Kept dynamic provider names and expected semantic type strings as test values; only metadata keys and stable enum-like values were centralized.
- Verification: parser/codeindex/semantic/mgsast `go test ./...` passed; `go test ./testdata-parser -count=1 -timeout 15m` passed; `python script/analyze_unrs.py` baseline remains UNRS To=353, UNRS From=57.

## 2026-07-19 constants governance plan

- Added `CONSTANTS_GOVERNANCE.md` to classify constants by semantic domain: structural graph enums, import source, origin/tier provenance, Meta keys, Meta values, Via values, and legacy compatibility.
- Recorded the current audit result: no remaining hard-coded Meta map keys in parser/codeindex/semantic/mgsast scan scope, about 27 same-value cross-domain constant groups, and about 17 currently-unused/predefined constants.
- Decision: same string value across different destination fields is not automatically duplication; constants must be separated by semantic domain and assignment target.
- Decision: `ImportOrigin*` must not be reintroduced; import classification remains `Edge.Source`/`MetaSource` with `Source*`, while `Edge.Origin` remains parse-confidence provenance only.
- Correction: `Edge.Via` is the intended primary field for via/provenance channel values. Existing `Meta[MetaVia]` writes are historical compatibility and should migrate to `Edge.Via` with optional meta mirroring during transition.
- Added the Chinese standalone governance document `常量现状治理方案.md`; no Via/Meta migration or code-path change was performed in this step.

## 2026-07-19 Via field migration

- Migrated parser-side Via semantics from legacy `Meta[MetaVia]` writes/assertions to the typed `Edge.Via` field.
- `basetypes.Via*` constants are now the only accepted values for `Edge.Via` in parser code; `MetaVia` remains only as a deprecated compatibility key.
- Added codeindex SQLite persistence support for the `edges.via` column so parser-produced Via survives store round-trips.
- Verification performed in this step: `go test ./...` in parser and targeted codeindex store tests passed.
