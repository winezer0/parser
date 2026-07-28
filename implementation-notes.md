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
- Added shared value constants for common parser-owned meta values: goroutine mode, static dispatch, Symfony framework marker, and EF Core/Symfony `legacy via meta key` values.
- Kept dynamic provider names and expected semantic type strings as test values; only metadata keys and stable enum-like values were centralized.
- Verification: parser/codeindex/semantic/mgsast `go test ./...` passed; `go test ./testdata-parser -count=1 -timeout 15m` passed; `python script/analyze_unrs.py` baseline remains UNRS To=353, UNRS From=57.

## 2026-07-19 constants governance plan

- Added `CONSTANTS_GOVERNANCE.md` to classify constants by semantic domain: structural graph enums, import source, origin/tier provenance, Meta keys, Meta values, Via values, and legacy compatibility.
- Recorded the current audit result: no remaining hard-coded Meta map keys in parser/codeindex/semantic/mgsast scan scope, about 27 same-value cross-domain constant groups, and about 17 currently-unused/predefined constants.
- Decision: same string value across different destination fields is not automatically duplication; constants must be separated by semantic domain and assignment target.
- Decision: `ImportOrigin*` must not be reintroduced; import classification remains `Edge.Source`/`MetaSource` with `Source*`, while `Edge.Origin` remains parse-confidence provenance only.
- Correction: `Edge.Via` is the intended primary field for via/provenance channel values. Existing `legacy via meta key` writes are historical compatibility and should migrate to `Edge.Via` with optional meta mirroring during transition.
- Added the Chinese standalone governance document `常量现状治理方案.md`; no Via/Meta migration or code-path change was performed in this step.

## 2026-07-19 Via field migration

- Migrated parser-side Via semantics from legacy `legacy via meta key` writes/assertions to the typed `Edge.Via` field.
- `basetypes.Via*` constants are now the only accepted values for `Edge.Via` in parser code; `legacy via meta key` was removed.
- Added codeindex SQLite persistence support for the `edges.via` column so parser-produced Via survives store round-trips.
- Verification performed in this step: `go test ./...` in parser and targeted codeindex store tests passed.


## 2026-07-19 constructor-local callable convergence

- Added JS/TS dataflow evidence for const local = new SameFileType() by emitting EdgeTypedAs local -> SameFileType only when the constructor type is already declared in the same file. Imported/cross-file constructors intentionally do not emit new typed_as edges.
- The common callable endpoint pass now uses resolved same-line value_flow / returns_to call-result sources to backfill matching calls targets, with ambiguity suppression by source file, line, and method name.
- This resolves deterministic same-file receiver call sources such as cfg.getHost() without broad receiver-name guessing.
- Verification: targeted JS/TS/langutils tests and go test ./testdata-parser -count=1 -timeout 15m passed. Current baseline: edges=2256, UNRS To=350, UNRS From=55, resolver-marked edges=402.


## 2026-07-19 Kotlin companion method convergence

- Added Kotlin companion_object query coverage so companion methods are emitted as KindMethod nodes owned by the enclosing type.
- Updated Kotlin companion helper handling for container lookup, companion detection, and object-name extraction. Static companion dispatch uses basetypes.MetaDispatchStatic.
- Kotlin same-file constructor call dataflow sources now use KindType instead of KindFunction when the constructor type is declared in the same file. Kotlin function-shape return type edges now target KindType.
- Verification: go test ./languages/kotlin -count=1 and go test ./testdata-parser -count=1 -timeout 15m passed. Current baseline: nodes=1175, edges=2271, UNRS To=348, UNRS From=53, resolver-marked edges=398.


## 2026-07-19 Kotlin nodes structural split

- Split the oversized Kotlin nodes.go by responsibility without intended semantic changes.
- Main node emitters remain in nodes.go; type relations and enum members moved to nodes_relations.go; annotation emission/collection moved to nodes_annotations.go; typed_as helper moved to nodes_type_edges.go; property/function declaration helpers moved to nodes_property_helpers.go.
- Kotlin nodes.go is now 233 lines; all split files are below the 400-line project guideline.
- Verification: go test ./languages/kotlin -count=1 and go test ./testdata-parser -count=1 -timeout 15m passed. UNRS baseline unchanged: UNRS To=348, UNRS From=53.

## 2026-07-19 C++ nodes structural split

- Split the oversized C++ nodes.go by responsibility without intended semantic changes.
- Core namespace/type/function/macro/operator emitters remain in nodes.go; class body/method/inheritance helpers moved to nodes_class.go; include/import emission moved to imports.go.
- C++ nodes.go is now 185 lines; nodes_class.go is 247 lines and imports.go is 53 lines, all below the 400-line project guideline.
- Verification: go test ./languages/cpp -count=1, go test ./testdata-parser -count=1 -timeout 15m, python script/analyze_unrs.py, go test ./..., and git diff --check passed. UNRS baseline unchanged: UNRS To=348, UNRS From=53.

## 2026-07-19 parser production file structural split sweep

- Continued the file-size governance pass and removed all remaining production Go files above the 400-line guideline.
- Split basetypes edge kind constants into base and extended constant files without changing constant names or values.
- Split Go parser type emitters and helper functions into focused files; C++ node class/import logic, Java type/import emitters, Python relative imports and semantic edge helpers, and full forest registration were separated by responsibility.
- Kept this sweep structural only: no parser semantics, UNRS materialization rules, Source/Via semantics, or resolver boundaries were intentionally changed.
- Verification: go test ./basetypes ./tsmgr ./languages/golang ./languages/java ./languages/python -count=1, go test ./testdata-parser -count=1 -timeout 15m, python script/analyze_unrs.py, go test ./..., and git diff --check passed. UNRS baseline unchanged: edges=2271, UNRS To=348, UNRS From=53.

## 2026-07-19 Remove legacy via meta key

- Removed the deprecated MetaVia constant and renamed the Via constants file from const_meta_via.go to const_via.go.
- Via semantics now have only one supported write target: Edge.Via with basetypes.Via* values. The legacy meta key is no longer exported for compatibility writes.
- Updated governance/spec notes to remove old MetaVia guidance.
- Verification: rg found no MetaVia / basetypes.MetaVia / const_meta_via references; go test ./basetypes ./... passed.

## 2026-07-19 TOFIXLIST P0 ParserContext planning update

- Promoted the ParserContext / ModuleContext input boundary to P0 in TOFIXLIST.
- Decision: module/workspace hints should be typed read-only parser input and attached to NodeEmitter, not hidden inside HandlerCtx.extras.
- Boundary: ParserContext may improve import Source classification, path alias normalization, and resolver-scope marking, but must not perform cross-file call/type/member resolution or replace codeindex/resolver.
- Reorganized remaining optimization work into P1 deterministic UNRS From reduction, long-function splitting, language-specific semantic assertions, and constant governance follow-up. UID/RID remains P2 pending schema migration approval.

## 2026-07-19 ParserContext first-phase implementation

- Added `basetypes.ParserContext`, `WorkspaceContext`, and `ModuleContext` as typed read-only parser input structures.
- Added `NodeEmitter.Context` and `ExtractPipeline.RunWithContext`; existing `Run` and `Extract` remain compatibility wrappers with nil context.
- Added `NodeEmitter.ApplyImportContext` to normalize import paths through `PathAliases` and override language heuristics when `WorkspacePkgs` or `Dependencies` explicitly match an import path.
- Connected the import context helper in C, C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, and TypeScript import emitters. This only affects import path/source hints and does not perform cross-file symbol binding.
- Added tests for context passthrough, path/source helper behavior, and Go end-to-end import `Source` override through `RunWithContext`.
- Verification: targeted parser package tests passed; `go test ./...` passed with 2067 tests / 59 packages; `go test ./testdata-parser -count=1 -timeout 15m` passed; UNRS baseline unchanged at To=348, From=53.

## 2026-07-19 ParserContext import assertion expansion

- Extended ParserContext import path matching to treat `/`, `.`, `::`, and `\` as equivalent separators for explicit workspace/dependency hints.
- Extended path alias normalization so alias suffixes are rewritten into the target path's separator style, for example Java dotted aliases can normalize to slash paths and PHP namespace aliases can keep backslash paths.
- Added `RunWithContext` end-to-end import Source assertions for Java, Python, TypeScript, Rust, and PHP. These tests assert both `Edge.Source` and import node `MetaSource`.
- This remains parser-boundary-only behavior: explicit context can classify import paths and aliases, but does not bind imported symbols to cross-file nodes.
- Verification: related packages passed with 526 tests; `go test ./...` passed with 2077 tests / 59 packages; `go test ./testdata-parser -count=1 -timeout 15m` passed; UNRS baseline unchanged at To=348, From=53.

## 迁移记录 #014：Java ExtractNodes 结构化拆分

- 将 Java ExtractNodes 从大 switch 改为 orchestration + capture dispatch helpers：定义/变量与 import/调用/字段访问分别处理。
- 提取 javaExtractState、type-env 构建、interface methods 回写、Fabric manager 发射等职责，保持语义不变。
- 验证：go test ./languages/java -count=1、go test ./testdata-parser -count=1 -timeout 15m、go test ./...、python script\analyze_unrs.py、git diff --check 均通过；UNRS 基线保持 edges=2271, UNRS To=348, UNRS From=53。

## 迁移记录 #015：TypeScript ExtractNodes 结构化拆分

- 将 TypeScript `ExtractNodes` 拆为 orchestration + TS/TSX query 选择 + capture dispatch helpers。
- 提取 `tsExtractState`，按 top-level/import/member/call/type-env 分组处理 capture，保持原有节点、调用、class carry、annotation、import/type-env 语义不变。
- 验证：go test ./languages/typescript -count=1、go test ./testdata-parser -count=1 -timeout 15m、go test ./...、python script\analyze_unrs.py、git diff --check 均通过；UNRS 基线保持 edges=2271, UNRS To=348, UNRS From=53。

## 迁移记录 #016：Rust ExtractNodes 结构化拆分

- 将 Rust `ExtractNodes` 从大 switch 改为 orchestration + capture dispatch helpers。
- 拆出 node/import/type/call/read-write/tracing/index 处理函数，复用 `rustHandlerContext` 承载跨阶段状态，保持原有语义不变。
- 验证：go test ./languages/rust -count=1、go test ./testdata-parser -count=1 -timeout 15m、go test ./...、python script\analyze_unrs.py、git diff --check 均通过；UNRS 基线保持 edges=2271, UNRS To=348, UNRS From=53。

## 迁移记录 #017：Go walkGoQuery 结构化拆分

- 将 Go `walkGoQuery` 从大 switch 改为 orchestration + `goQueryWalkCtx` + per-capture dispatch helpers。
- 新增 `query_walk_dispatch.go`，按 declaration/call/var/type-ref/arg-return value/write/field value 分组处理 capture；保持原有 match 优先级，尤其写入 capture 仍在字段值 capture 之前处理。
- 验证：go test ./languages/golang -count=1、go test ./testdata-parser -count=1 -timeout 15m、go test ./...、python script\analyze_unrs.py、git diff --check 均通过；UNRS 基线保持 edges=2271, UNRS To=348, UNRS From=53。

## 迁移记录 #018：Python relative import 结构化拆分

- 将 Python `emitImportFromRelative` 从长流程改为 orchestration + `pyRelativeImportInfo` + `pyRelativeImportEmitter`。
- 拆出 relative import 解析、stem 解析、module/submodule 节点发射、contains/import 边发射、dotted/aliased binding 处理；保持 `imports` 映射和 `SourceLocal` 语义不变。
- 验证：go test ./languages/python -count=1、go test ./testdata-parser -count=1 -timeout 15m、go test ./...、python script\analyze_unrs.py、git diff --check 均通过；UNRS 基线保持 edges=2271, UNRS To=348, UNRS From=53。

## 迁移记录 #019：parser 结构问题重新扫描与 P1/P2 更新

- 重新扫描 parser 生产 Go 文件：超过 400 行的文件为 0；超过 100 行的函数为 17。
- 已完成原长函数列表中的 Go walk、Java/TypeScript/Rust ExtractNodes、Python relative import 拆分，新的 P1 优先级转向仍在 parser 热路径上的 Go selector call、Go call edge、JavaScript/Kotlin ExtractNodes、PHP Symfony、Go method/struct field 以及共享 dataflow/doc utilities。
- P2 保留非主解析热路径或数据表型长函数：crashpool main、direct MyBatis extractor、forest classifier helper、Ruby builtin data init。
- 更新 `TOFIXLIST.md`，明确 P1-A/P1-B/P2 分层和新的推荐执行顺序；本次只更新实施列表，不改生产语义。

## 2026-07-19 ParserContext node/edge propagation

- Added WorkspaceContext.RepoPrefix and parser context apply helpers for Node, ToNode, and Edge.
- RunWithContext now applies context before file node ID generation; nil context keeps the old ID shape.
- NodeEmitter now fills RepoPrefix / WorkspaceID / ProjectID into emitted nodes and generated ToNode IDs, and writes workspace/module context to node/edge Meta without overwriting existing values.
- langutils parser-owned materializers that directly add nodes/edges now also apply ParserContext before ID generation and before storing generated nodes/edges.
- Resolved ToNode{ID: ..., IsResolved: true} endpoints and AddEdgeObj To strings are not reparsed or rewritten; this remains parser-context enrichment only, not cross-file resolution.
- Verification: go test ./basetypes ./pipeline -count=1, go test ./languages/langutils -count=1, go test ./testdata-parser -count=1 -timeout 15m, go test ./..., python script\analyze_unrs.py, and git diff --check passed. UNRS baseline unchanged: edges=2271, UNRS To=348, UNRS From=53.

## 2026-07-19 ParserContext result-level fallback

- Added ExtractionResult.Context and made ExtractionResult.AddNode/AddEdge apply ParserContext as a central fallback for direct result.AddNode/AddEdge parser paths.
- Added basetypes.ContextExtractor as an optional interface for extractors that accept ParserContext without changing the existing Extractor contract.
- Implemented context-aware entry points for forest and direct MyBatis extractors. NewNodeEmitter now inherits context from ExtractionResult when present.
- Boundary remains conservative: result-level fallback fills node fields and node/edge Meta, but does not parse or rewrite existing Edge.From/To strings or recalculate pre-existing node IDs.

## 2026-07-19 ParserContext unresolved To fallback

- Enhanced ApplyParserContextToEdge to enrich only canonical unresolved Edge.To endpoints with RepoPrefix / WorkspaceID / ProjectID.
- Safety boundary: resolved Edge.To, non-canonical edge targets, and Edge.From remain unchanged to avoid disconnecting existing node IDs.
- This improves direct AddEdgeObj / ExtractionResult.AddEdge paths without adding cross-file resolution.
- Verification: go test ./basetypes -count=1, go test ./basetypes ./pipeline ./forest ./direct/mybatis ./languages/langutils -count=1, go test ./testdata-parser -count=1 -timeout 15m, go test ./..., and python script\analyze_unrs.py passed. UNRS baseline unchanged: edges=2271, UNRS To=348, UNRS From=53.

## 2026-07-19 Extractor ParserContext interface convergence

- Unified parser extractor calls on Extract(filePath, src, pc) and removed the transitional ContextExtractor / ExtractWithContext path from active code.
- Wired codeindex/indexer.extractFile to build and pass ParserContext from the current repository root, repo prefix, workspace ID, language, and detected project marker.
- Fixed slim forest registration smoke test to call the new Extract signature and restricted full forest registration tests to non-slim builds.
- Crash-isolation parsing still relies on indexer-side ApplyIdentityScope after receiving child-process results.
- Verification: go test -tags slim ./tsmgr, parser go test ./..., and codeindex go test ./... passed.

## 2026-07-19 Crashpool ParserContext propagation

- Crashpool requests now carry ParserContext and worker-side extraction calls use Extract(filePath, src, pc).
- indexer builds ParserContext once per file and passes the same instance through crashpool or direct extraction; returned results keep Context for later parser-owned additions.
- Added pre-AddBatch scope validation to catch nodes, edge meta, and canonical unresolved edge targets missing repo/workspace/project context before graph write.
- Replaced the remaining Java direct edge slice append with NodeEmitter.AddEdge so parser-added post edges remain context-aware.
- Tightened Edge.From handling for direct MyBatis defines edges and PHP Symfony route event edges so generated edges point at scoped file/node IDs rather than raw file paths.



## 2026-07-19 ParserContext ID helper and emitter convergence

- Added context-aware ID helpers on NodeEmitter and ExtractionResult so parser-owned manual Node/ToNode construction can apply ParserContext before ID generation.
- Migrated import emitters and common synthetic/function-shape/closure/framework node paths away from bare InitID/ToNodeID where ParserContext is available.
- Kept resolved Edge.To rewrite disabled; parser still enriches only safe unresolved targets and does not perform cross-file binding.
- Made import alias normalization deterministic by matching the longest PathAliases key first.
- Verification: parser go test ./... -count=1 passed; codeindex go test ./... -count=1 passed.


## 2026-07-19 ParserContext dataflow/function-shape ID convergence

- Added basetypes.ToNodeIDWithContext and ExtractionResult.ToNodeID to make context-aware ToNode ID generation reusable outside NodeEmitter-only paths.
- Migrated dataflow and function_shape ToNodeID call sites to use NodeEmitter/ExtractionResult context-aware helpers where IDs can become Edge.From, resolved Edge.To, parameter IDs, local IDs, or type-shape endpoints.
- Updated TypeScript/JavaScript dataflow utility ID helpers to receive ParserContext explicitly from walker/result callers.
- Strengthened codeindex pre-AddBatch scope validation to reject canonical Node.ID values that do not carry expected repo/workspace/project scope even when node fields/meta are already scoped.
- Verification: parser go test ./... -count=1 passed; codeindex go test ./... -count=1 passed.

## 2026-07-19 ParserContext raw ToNodeID production convergence

- Migrated parser/languages production call sites that generated node IDs or edge endpoints via raw ToNodeID() to NodeEmitter.ToNodeID, ExtractionResult.ToNodeID, or ToNodeIDWithContext.
- Covered route, pubsub, websocket, config, ORM, DI, Temporal, closure capture, generic parameter, structural member, and langutils parser-owned materialization paths.
- Kept basetypes raw ToNodeID() usages as the central encoding implementation boundary; public compatibility helpers now delegate to context-aware variants where possible.
- Boundary unchanged: parser only scopes IDs with ParserContext and does not perform cross-file resolution or resolved Edge.To rewriting.
- Verification: parser go test ./... -count=1 passed; codeindex go test ./... -count=1 passed.

## 2026-07-19 ParserContext synthetic ID regression assertions

- Added end-to-end ParserContext scope assertions for Go synthetic nodes/edges: config keys, feature flags, observability events, string events, and GORM table nodes.
- Added TypeScript synthetic scope assertions for Express route, pubsub topic, and environment config key paths.
- Added JavaScript Express route synthetic scope assertion, including the generated defines edge target.
- Added direct MyBatis extractor scope assertion for statement nodes and statement define edge targets.
- Did not add repository source-scan tests because the project test rules prefer hardcoded test data over filesystem-dependent unit tests.
- Verification: parser go test ./... -count=1 passed; codeindex go test ./... -count=1 passed.

## 2026-07-19 TOFIXLIST and UNRS baseline refresh

- Recreated `script/analyze_unrs.py` as the repeatable baseline tool for generated `testdata-parser-results` JSON.
- Refreshed `TOFIXLIST.md` to match the current ParserContext architecture: unified `Extract(filePath, src, pc)` is complete, `ContextExtractor` is no longer an active plan item, and P0 is now invariant maintenance.
- Current generated baseline remains: files=80, nodes=1175, edges=2271, UNRS To=348, UNRS From=53, empty-kind endpoints=0, non-unified endpoints=0, nested UNRS=0, duplicate stable edge groups=0.
- Next implementation priority is deterministic same-file UNRS reduction, starting with `UNRS From` (`returns_to`, `value_flow`, `arg_of`) and adding language-specific semantic assertions before each change.
- Verification: go test ./testdata-parser -count=1 -timeout 15m passed; parser go test ./... -count=1 passed with 2105 passed tests / 59 packages; python script/analyze_unrs.py passed.

## 2026-07-19 UNRS From candidate audit

- Extended `script/analyze_unrs.py` to report same-file real-node candidates for unresolved `From` endpoints.
- Current result: `UNRS From same-file real node candidates=0`; only 2 same-file name matches exist and both are Kotlin import nodes, so parser must not rewrite them as local definitions.
- Decision: the existing 53 `UNRS From` endpoints are resolver-owned under the current parser evidence. Further reduction requires new language-specific local evidence, not generic name matching.
- Added a hardcoded langutils regression test that keeps bare Python `get` / `strip` unresolved without receiver proof, preventing unsafe generic builtin materialization.

## 2026-07-19 TypeScript interface heritage structure and assertion

- Replaced the brace-count structural scan with Go AST position scanning for TOFIXLIST updates. Current production functions over 100 lines: 13; prior `emitTSInterfaceHeritage` / PHP import / Java RN / Kotlin helper / C signature entries were false positives caused by textual brace counting.
- Split `emitTSInterfaceHeritage` into AST-clause detection, text fallback, and target lookup helpers despite it not being a long function, because it owns TypeScript interface heritage semantics.
- TypeScript heritage target emission now resolves a unique same-file `KindType` or `KindInterface` target by emitted node ID; ambiguous or missing targets remain unresolved for resolver/codeindex.
- Added an end-to-end TypeScript assertion for interface heritage: same-file `Base` and `Timestamped` resolve, while missing `External` remains `UNRS`.
- Verification: go test ./languages/typescript -count=1 and go test ./testdata-parser -count=1 -timeout 15m passed; UNRS baseline unchanged.

## 2026-07-19 Go selector call structural split

- Split `languages/golang/query_walk.go` selector-call handling into structured helpers for match extraction, deferred call construction, Temporal enrichment, and framework event emission.
- Preserved parser boundary and event ordering: deferred calls are still appended before SQL/config/observability/pubsub/flag/string/route/websocket event detection, and no cross-file resolution was added.
- Kept framework detectors behavior-only refactored; semantic coverage is provided by existing Go package tests.
- Verification: go test ./languages/golang -count=1 passed.

## 2026-07-19 Go advanced call edge structural split

- Split `languages/golang/call_edges.go` advanced call edge emission into explicit helpers for edge construction, receiver ownership, receiver type recovery, Temporal wrapper emission, Temporal metadata stamping, and goroutine spawn edges.
- Kept parser/resolver boundary unchanged: receiver type remains local/type-env based; no cross-file binding was introduced.
- Preserved event order and wrapper short-circuit behavior from the original function.
- Verification: go test ./languages/golang -count=1 passed.
## 2026-07-19 JavaScript ExtractNodes structural split

- Split languages/javascript/handler.go ExtractNodes into a small orchestration method plus extraction state, capture dispatch, class handling, deferred call/property/variable collectors, top-level variable emission, and context storage helpers.
- Preserved existing ordering inside query handling and kept deferred call/property data for later pipeline passes unchanged.
- No resolver behavior or cross-file binding was added; this is a structure-only refactor.
- Verification: go test ./languages/javascript -count=1 passed.
## 2026-07-19 PHP Symfony structural split

- Split languages/php/symfony.go Symfony route emission into route attribute extraction, event node construction, defines edge construction, and handler call edge construction helpers.
- Split Doctrine entity emission into entity extraction, table-name derivation, table node construction, and models-table edge construction helpers.
- Kept parser boundary unchanged: Symfony/Doctrine handling still uses only same-file AST attributes and does not resolve cross-file controller/entity symbols.
- Verification: go test ./languages/php -count=1 passed.
## 2026-07-19 Go method node structural split

- Split languages/golang/nodes.go emitMethod into method info extraction, node construction, metadata enrichment, parameter type recording, and member_of edge emission helpers.
- Preserved the existing receiver-name type-env overwrite behavior to avoid changing call receiver inference during a structure-only refactor.
- Kept same-file AST owner lookup only; no cross-file receiver/type resolution was added.
- Verification: go test ./languages/golang -count=1 passed.
## 2026-07-19 Go struct fields structural split

- Split languages/golang/struct_fields.go emitGoStructFields into focused helpers for field-list lookup, field declaration parsing, named field emission, Shape field collection, embedded field emission, and composes edge emission.
- Preserved existing behavior for exported-field Shape collection, json tag handling, embedded field nodes, and same-file-only compose target resolution.
- Renamed the new field-list helper to avoid colliding with the existing ORM helper goStructFieldList.
- Verification: go test ./languages/golang -count=1 passed.
## 2026-07-19 Langutils doc scanner structural split

- Split languages/langutils/doc.go ExtractDocAbove into scan-end calculation, per-language line dispatch, generic line-comment scanning, block-comment scanning, and concrete prefix-strip helpers.
- Preserved the previous scan window behavior, wrapper-line skipping, block-comment parsing, C# XML stripping, and first-paragraph truncation behavior.
- Package-level byte prefixes replace per-call local prefix allocation; no language parser semantics were changed.
- Verification: go test ./languages/langutils -count=1 passed.
## 2026-07-19 Rust dataflow exprSources structural split

- Split languages/rust/dataflow_expr.go exprSources into focused helpers for identifiers, calls, scoped identifiers, literals, wrapper child expressions, binary/if/match/struct expressions, and generic child aggregation.
- Preserved existing source semantics: field expressions still return nil, calls still emit unresolved function ToNode IDs, and aggregate expressions still dedupe source IDs.
- No resolver or cross-file binding behavior was added.
- Verification: go test ./languages/rust -count=1 passed.
## 2026-07-19 Go dataflow exprSources structural split

- Split languages/golang/dataflow_expr.go exprSources into focused helpers for identifiers, selectors, calls, field child extraction, binary expressions, first non-empty child selection, and aggregate child traversal.
- Preserved existing dataflow semantics, including call-edge side effects from call expressions and unresolved function ToNode fallback for unknown identifiers.
- No resolver or cross-file binding behavior was added.
- Verification: go test ./languages/golang -count=1 passed.

## 2026-07-19 MyBatis direct extractor structure split
- Split direct/mybatis/extractor.go: Extract into myBatisExtractionState plus mapper, fragment, include, and statement emission helpers.
- Kept parser behavior single-file only; no cross-file MyBatis namespace resolution was added.
- Added `basetypes.MetaMybatisRefID` so include reference metadata no longer writes a raw `refid` key.

## 2026-07-19 Crashpool CLI main structural split
- Split cmd/crashpool/main.go: main into worker-mode dispatch, CLI config parsing, file collection, pool creation, per-file processing, output aggregation, and JSON writing helpers.
- Kept parser/crashpool behavior unchanged: worker requests still use the existing pool.Submit(..., nil) context path for this standalone CLI.
- Converted touched CLI log and flag-description strings to English to comply with project output rules.
- Verification: go test ./cmd/crashpool -count=1 passed.


## 2026-07-19 Ruby builtin data registration split
- Split langmeta/builtin/data_ruby.go: init by extracting the Ruby builtin table into `rubyBuiltins`; init now only registers the table.
- Kept builtin data unchanged and did not alter lookup or registration semantics.
- Go AST production function scan now reports zero functions over 100 lines.
- Verification: go test ./langmeta/builtin -count=1 passed.
## 2026-07-19 Literal ToNode context migration

- Removed the basetypes.LiteralToNodeID compatibility helper instead of adding a context-aware variant.
- Migrated C#, C, Java, JavaScript, PHP, Python, and Rust literal dataflow sources to direct basetypes.ToNode{NodeKind: KindConstant, ...} construction through NodeEmitter.ToNodeID, so parser context is applied before IDs enter Edge.From / dataflow source positions.
- Kept literal semantics unchanged: constants remain unresolved KindConstant ToNodes with the same language-specific literal text.
- Added a Python dataflow regression assertion that a literal value-flow source includes parser workspace context.
## 2026-07-20 NodeEmitter builder-only migration

- Migrated NodeEmitter away from write-side Add methods. Removed NodeEmitter AddNode/AddEdge/AddNodeObj/AddEdgeObj/AddNodeAndDefines/AddDefinesEdge/AddMemberOfEdge/AddCallResolved/AddCallUnresolved style APIs.
- Added builder/prepare APIs on NodeEmitter: NewNode, NewNodeAndDefines, NewDefinesEdge, NewMemberOfEdge, NewCallResolved, NewCallUnresolved, NewEdge, NewNodeWithMeta, PrepareNodeObj, and PrepareEdgeObj.
- Kept ExtractionResult as the only result sink. Added AddPreparedNode and AddNodeEdge as result-level write helpers so context fallback, normalization, and dedup remain centralized at the data owner.
- Migrated parser, forest, and tests to explicit builder + result sink flow: NodeEmitter constructs or prepares facts; ExtractionResult writes them.
- Verification: go test ./... -count=1, go test ./testdata-parser -count=1 -timeout 15m, python script/analyze_unrs.py, go test ./testdata-forest -count=1, and git diff --check passed.
## 2026-07-20 ParserContext / Result sink 收敛
- 移除 ExtractionResult.Context 语义承载，Result.AddNode/AddEdge 只作为最终 sink，不再补 ParserContext。
- NodeEmitter 构造路径改为 Node/Edge/PrepareNode/PrepareEdge 负责 context-aware 准备；手动构造节点/边的后处理逻辑需显式调用 ApplyParserContextToNode/Edge 或接收 ParserContext。
- crashpool、indexer contract 提取、JS/TS function shape、Go ORM override、Java Temporal invoker 已改为显式传递 ParserContext。
- codeindex/indexer 增加 AddBatch 前 scope 校验测试，禁止未准备节点、未准备边 meta、未准备 unresolved target 进入写图阶段。

## 2026-07-20 Result / ID helper ????
- ?? NodeSpec / EdgeSpec ??? NodeEmitter ?? DTO????????????? ID/context???????? Node/Edge ???
- ?? contracts4/extract.Result.Context ?????? context ??? ExtractFile ? Input.Context ????????
- ?? ExtractionResult.InitNodeID / ToNodeID ? NodeEmitter.InitNodeID / ToNodeID?Result ?????? sink?
- ? InitNodeID ????????? emitter ????? PrepareNode?Result helper ???????? InitID?
- ? ToNodeID ????????? emitter ????? basetypes.ToNodeIDWithContext(..., em.Context)???? result ????? nil context???? context ???? Result?
- ???? ID ???NodeEmitter.Node ?? Language ?? ID?PrepareNode ??? InitNodeID ??????? Language ??? ID?

## 2026-07-20 ParserContext emitter-entry convergence

- Confirmed production parser code has no ToNodeIDWithContext(..., nil), no ExtractionResult.Context, no ExtractionResult/NodeEmitter.ToNodeID, and no InitNodeID helper call residue.
- Migrated closure, function-shape, framework route/event, ORM/config, and pubsub emission paths across C, C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, and TypeScript to prefer NodeEmitter.PrepareNode / PrepareEdge before ExtractionResult.AddNode / AddEdge.
- Kept ExtractionResult as sink only; context completion remains emitter-side for touched paths.
- Remaining direct language utility paths are public helper APIs without a NodeEmitter parameter (langutils Databricks/Expo/Fabric/RN-native, annotation and SQL-callsite helpers) plus unused TypeScript ORM helper. These should be handled by an explicit public-helper signature migration, not ad-hoc context fallback.
- Verification: go test ./... -count=1 under parser passed; go test ./contracts4/... ./indexer -count=1 under codeindex passed.

## 2026-07-20 langutils emitter-entry migration

- Migrated langutils public emission helpers for Databricks, Expo modules, Fabric components, RN native events, annotations, and SQL callsites to accept and use NodeEmitter as the single context-aware construction entry.
- Removed remaining production direct InitID and ApplyParserContextToNode/Edge calls from parser/languages; Result remains a sink-only write target.
- Adjusted TypeScript ORM helper signature to take NodeEmitter and prepare emitted table nodes/edges through the emitter.
- Updated langutils tests to construct NodeEmitter explicitly and compare context-aware placeholder IDs where needed.
- Verification: parser go test ./... -count=1 passed; codeindex go test ./contracts4/... ./indexer -count=1 passed; git diff --check passed.

## 2026-07-20 Parser convergence follow-up

- Cleared remaining production file-size violations by moving Rust import emission to languages/rust/imports.go and Java anonymous class emission to languages/java/nodes_anonymous.go.
- Added TypeScript interface heritage semantic assertion covering same-file resolved interface extends edges.
- Constantized remaining production meta magic keys by adding parser extra meta constants and replacing raw keys in C#, Go, Java, Kotlin, PHP, and Python parser paths.
- Clarified parser-owned endpoint materializer boundary: only parser-provable builtin/std/constant endpoints are materialized; cross-file or dynamic unresolved endpoints remain resolver-owned. Added a boundary regression test for this behavior.
- Verification: parser go test ./... -count=1 passed; codeindex go test ./contracts4/... ./indexer -count=1 passed; git diff --check passed; scans report zero >400 production files, zero >100 production functions, zero raw node token IDs, zero ToNodeIDWithContext nil calls, and zero production meta magic string keys.

## 2026-07-20 Semantic assertion refresh

- Audited current semantic assertion coverage for PHP import types, Kotlin companion/object behavior, C signatures, and Rust impl/trait edges; these areas already have targeted hardcoded tests.
- Added Java React Native tests for module-name priority and Fabric manager prop extraction, covering `@ReactModule(name=...)`, class-name fallback, and `@ReactProp` prop collection.
- Refreshed TOFIXLIST.md to reflect current convergence status: structural violations, raw ToNode IDs, nil parser-context ID calls, and raw production meta keys are all zero.
- Verification: parser go test ./... -count=1 passed; git diff --check passed.

## 2026-07-20 Parser-owned materializer boundary audit and testdata report

- Expanded parser-owned materializer negative coverage: cross-file functions, first-party unresolved inherited types, and dynamic receiver methods remain unresolved and do not create parser-owned nodes.
- Migrated languages/langutils/local_bindings.go from direct ToNodeID() to ToNodeIDWithContext(..., em.Context) so local binding rewrites stay on the ParserContext-aware path.
- Re-ran structural scans: parser/languages raw ToNodeID() calls are zero, ToNodeIDWithContext(..., nil) is zero, and production language meta magic keys remain zero. Remaining raw NODE::/UNRS:: mentions are comments only.
- Re-ran testdata-parser and testdata-forest, then summarized generated result JSON into a dated analysis report.
- Boundary decision remains unchanged: parser-owned materialization is limited to constants, builtin symbols, and standard-library symbols that are provable without cross-file analysis; the rest is resolver/codeindex responsibility.
- Verification: go test ./testdata-parser -v -count=1 -timeout 15m, go test ./testdata-forest -v -count=1 -timeout 15m, go test ./... -count=1, and git diff --check passed.

## 2026-07-20 Same-file/provable UNRS convergence

- Fixed parser-owned Go observability log events plus Go WebSocket upgrade, TypeScript pubsub, C# pubsub, and Rust pubsub synthetic events to use resolved `KindEvent` node IDs. These nodes are emitted by the parser itself, so keeping `UNRS` was not a resolver boundary.
- Added semantic assertions that parser-owned synthetic event targets are resolved for Go, TypeScript, C#, and Rust.
- Migrated Java and TypeScript annotation/decorator edges to emit parser-owned synthetic annotation nodes through the shared langutils emitter instead of unresolved type placeholders.
- Corrected TypeScript, Kotlin, and Rust function-shape type endpoints so `typed_as` / `returns` point to `KindType` instead of `KindFunction`; this changes endpoint semantics only and does not force cross-file binding.
- Kept cross-file imports, method dispatch, framework callbacks, and dynamic receiver calls unresolved; no name-only binding was added.
- Refreshed `TOFIXLIST.md` after running `testdata-parser`: `UNRS To` is now 333, `UNRS From` remains 53, and unresolved `annotated` endpoints are 0.
- Verification: `go test ./... -count=1`, `go test ./testdata-parser -count=1 -timeout 15m`, `go test ./testdata-forest -count=1 -timeout 15m`, and `python ./script/analyze_unrs.py` passed.

## 2026-07-20 TypeScript captures item audit

- Audited the remaining TypeScript `captures item` endpoints in `tsfulldemo.ts`; they came from single-parameter arrow callbacks such as `item => item.trim()`, where `item` is closure-local and must not be emitted as `EdgeCaptures`.
- Updated TypeScript closure local collection to handle both `parameters` and singular `parameter` arrow-function fields, including required/optional/rest parameters and binding patterns.
- Added a hardcoded TypeScript regression test proving `item` is not captured while a real outer variable such as `suffix` still emits a capture edge.
- This is single-file scope hygiene only; it does not resolve cross-file symbols, dynamic dispatch, or framework callback targets.
- Verification: `go test ./languages/typescript -count=1`, `go test ./testdata-parser -count=1 -timeout 15m`, `go test ./testdata-forest -count=1 -timeout 15m`, `python ./script/analyze_unrs.py`, `go test ./... -count=1`, and `git diff --check` passed. Current generated baseline: nodes=1180, edges=2268, `UNRS To`=330, `UNRS From`=53, unresolved `captures` endpoints=0.

## 2026-07-20 parser-owned builtin/std endpoint convergence

- Extended parser-owned builtin type materialization with deterministic TypeScript and Python runtime/builtin types: TypeScript `Date`, `Generator<...>`, `PropertyDescriptor`, `Error`, and Python builtin exception classes such as `ValueError`.
- Added generic builtin type normalization for names like `Promise<string>` and `Generator<number>` only when the generic base is already in the language builtin type catalog; the full generic spelling is preserved as the node name.
- Added a constructor-like builtin rule so `new Date()` and `ValueError(...)` resolve to parser-owned std `KindType` nodes instead of unresolved function/type endpoints.
- Added langutils unit tests and testdata-parser semantic assertions for TypeScript std type/call endpoints and Python `ValueError` throw/call endpoints.
- Deliberately did not materialize bare dynamic Python methods such as `get`, `strip`, or `upper`; without explicit receiver/helper metadata those remain resolver-owned.
- Verification: `go test ./languages/langutils -count=1`, `go test ./testdata-parser -count=1 -timeout 15m`, `go test ./testdata-forest -count=1 -timeout 15m`, `python ./script/analyze_unrs.py`, `go test ./... -count=1`, and `git diff --check` passed. Current generated baseline: nodes=1182, edges=2268, `UNRS To`=323, `UNRS From`=53, resolver-marked edges=374.

## 2026-07-20 File node preparation convergence and Go std return type

- Added `basetypes.PrepareFileNode` as the single File node preparation helper. It applies ParserContext before context-aware ID generation and preserves file metadata such as EndLine.
- Replaced the remaining manual File node `ApplyParserContextToNode + InitID` sequences in `pipeline`, `forest`, and direct MyBatis extraction paths.
- Added File node helper tests covering context fields, context metadata, ID scope, and default StartLine.
- Go function return type emission now preserves std-qualified return types when the qualifier is an imported standard-library package. This resolves `time.Time` to a parser-owned std `KindType` while leaving non-stdlib/workspace qualified types unresolved.
- Verification: `go test ./basetypes ./pipeline ./forest ./direct/mybatis -count=1`, `go test ./languages/golang ./languages/langutils ./testdata-parser ./testdata-forest -count=1 -timeout 15m`, `python ./script/analyze_unrs.py`, `go test ./... -count=1`, and `git diff --check` passed. Current generated baseline: nodes=1183, edges=2268, `UNRS To`=322, `UNRS From`=53, resolver-marked edges=373.


## 2026-07-20 TypeScript NestJS context-aware emit convergence

- Migrated NestJS DI and dispatch emission to carry `NodeEmitter` through the local helper chain instead of passing only `filePath` and `ExtractionResult`.
- Replaced direct `basetypes.MakeEdge`/raw `AddNode` event emission with `em.Edge`, `em.PrepareEdge`, and `em.PrepareNode` so unresolved targets, synthetic DI event nodes, and edge metadata receive ParserContext fields; DI event targets are resolved parser-owned `KindEvent` nodes.
- Added a hardcoded TypeScript regression test covering `EdgeConsumes`, `EdgeProvides`, `EdgeCalls`, and `EdgeEmits` context propagation for NestJS DI/dynamic-module dispatch facts.
- This remains single-file parser fact emission only; provider/consumer matching and DI contract resolution stay outside parser.
- Verification: `go test ./languages/typescript -count=1`, `go test ./testdata-parser ./testdata-forest -count=1 -timeout 15m`, `go test ./... -count=1`, `python ./script/analyze_unrs.py`, and `git diff --check` passed. Current generated baseline is unchanged: nodes=1183, edges=2268, `UNRS To`=322, `UNRS From`=53.
# 2026-07-20

- Added relation subtype metadata support for `implements` edges via `MetaRelationSubtype`, `RelationSubtypeInterfaceImpl`, and `RelationSubtypeInferredMethodSet`.
- Parser-emitted explicit implements edges in Java, TypeScript, Kotlin, PHP, Rust, and C# now set `relation_subtype=interface_impl`. This keeps the existing `EdgeImplements` kind stable while making reports distinguish explicit interface/trait implementation from resolver method-set inference.
- Added `RelationSubtypeMeta` and `SetRelationSubtype` helper functions in `basetypes` so language packages do not hardcode meta keys or values.
- Added a Java parser regression test for static method receivers (`SpringApplication.run`). The parser already emitted `receiver_type=SpringApplication`; the remaining false positive was in resolver fallback behavior, so no Java parser production code change was required.
- 2026-07-21: TypeScript named import aliases persist the original exported symbol in `MetaImportedName`; this survives import-edge target rewriting and lets Code Index resolve aliased calls precisely.
- 2026-07-21: JavaScript ESM named import aliases use the same `MetaImportedName` contract as TypeScript.
- 2026-07-21: Databricks separator/header regexp caches use `sync.Map`; parallel indexer extraction previously exposed concurrent writes to package-level maps.
- 2026-07-21: TypeScript and JavaScript main import edges retain `MetaImportBindings` (`alias -> imported name`) plus `MetaImportPath`. This survives import-edge target convergence. It is binding metadata only; external classification remains exclusively `Edge.Source`.
- 2026-07-21: Kotlin aliased imports and Python `from ... import ... as ...` bindings now retain imported symbol name and module path in supplemental Meta fields. These fields support alias matching only and do not determine external status; structured `Source` remains authoritative.

## 2026-07-22 basetypes comment translation

- Translated Chinese comments to English in `parser/basetypes/const_contract.go`, `const_confidence_label.go`, `const_edge_kind.go`, `const_edge_kind_repo_map.go`, `const_edge_kind_extended.go`, `const_edge_ref_context.go`, `const_meta.go`, and `const_meta_parser_extra.go`.
- Kept identifiers, code logic, and string literals unchanged; only comment text was updated.
- Verified each target file with `rg -n "[\x{4e00}-\x{9fff}]" ...`; exit code `1` confirmed no remaining Chinese characters in those files.

## 2026-07-22 basetypes parser comment translation follow-up

- Translated Chinese comments to English in `parser/basetypes/tonode.go`, `tonode_id.go`, `tonode_id_parse.go`, `extractor_iface.go`, `extractor_handler_ctx.go`, `extractor_pre.go`, and `contract_utils.go`.
- Left `tonode_scope_test.go`, `tonode_id_roundtrip_test.go`, `contract_utils_test.go`, and `contract_utils_bench_test.go` unchanged because their comments were already English and their string literals are test data, not comments.
- Some original comment text in the source view appeared as mojibake in one read path, so the replacement English wording follows current code intent rather than reconstructing the exact original bytes.
- Kept code logic, identifiers, and string literals unchanged. Verification is done per target file with `rg -n "[\x{4e00}-\x{9fff}]" ...`.

## 2026-07-22 language parser comment translation

- Translated comment-only Chinese text to English in `parser/languages/golang`, `parser/languages/kotlin`, and `parser/languages/c_lang` for the `.go` files flagged by `rg -n "[\x{4e00}-\x{9fff}]" -g "*.go"`.
- Left all code, identifiers, and string literals unchanged, including any non-comment Chinese that would appear inside quoted values.
- Two Kotlin comments were already mojibake in source reads, so they were rewritten to concise English comments based on surrounding code intent rather than attempting byte reconstruction.
# 2026-07-26 memstore edge attribute persistence

- Added `PersistEdgeAttributes` to `memstore.Store` so semantic callers use one unified store contract for mutable edge attribute persistence.
- Added the same method to `codeindex/graph_store.Store` and removed the former optional `EdgePersister` interface because all graph backends now implement the unified contract.
- Implemented `MemoryStore.PersistEdgeAttributes` as a no-op because the minimal memory store stores edge pointers directly, so caller mutations are already visible.
- This moves the semantic persistence contract out of codeindex-specific graph interfaces while preserving disk-backed stores that already expose `PersistEdgeAttributes`.
## 2026-07-28 Centralized language metadata

- Added `langmeta/detect.NormalizeLanguage`, `Extensions`, and `MatchesLanguage` as the shared API for canonical language names, aliases, and extension metadata.
- Extension results are sorted and copied for deterministic, mutation-safe consumption.
- Shared ambiguous extensions such as `.h` for C++ and `.m` for MATLAB remain represented centrally without changing `DetectFile` default detection semantics.
