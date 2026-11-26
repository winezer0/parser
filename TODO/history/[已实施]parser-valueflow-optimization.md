# Parser ValueFlow 优化方案

## 1. 目标

在不修改规则编写方式的前提下，降低所有语言解析器默认开启完整 ValueFlow 导致的内存占用，同时保证以下常见审计链路可查询：

```text
URL/API/config/event -> handler -> method call -> dangerous sink
```

完整 ValueFlow 仅在基础路径搜索失败时按需启用。

## 2. 分层结构

解析器统一划分为以下层次：

```text
Index
├── nodes
├── imports
├── types
├── member_of
└── param_of

StructuralFacts
├── reads
├── writes
├── instantiates
├── type_refs
└── function/value references

Contracts
├── HTTP method and URL path
├── API/RPC entrypoints
├── configuration entries
└── message/event entrypoints

CallGraph
├── calls
├── closures
└── receiver/method binding

BaseValueFlow
├── returns_to
├── direct arg_of
├── simple assignment value_flow
└── simple return value_flow

FullValueFlow
├── complex expressions
├── alias and reference propagation
├── field/index/slice propagation
├── branch merge
├── pointer/reference propagation
└── channel/async propagation
```

`Contracts` 是独立的外部入口层，不应作为普通 ValueFlow 边处理。`reads` 和 `writes` 是结构索引，默认保留，但不直接加入数据流路径搜索。

## 3. 统一接口

各语言解析器自行处理 AST，统一对外提供以下能力接口：

```go
type ContractProcessor interface {
    ProcessContracts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

type StructuralProcessor interface {
    ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

type CallProcessor interface {
    ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

type BaseValueFlowProcessor interface {
    ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

type FullValueFlowProcessor interface {
    ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}
```

简单表达式的判断由各语言实现，例如 Go 使用 `identifier` 和 `selector_expression`，Python 使用 `name` 和 `attribute`，Java 使用 `identifier` 和 `field_access`。公共层只约束输出关系和阶段语义。

## 4. 共享事实，避免重复计算

解析阶段应尽量一次遍历 AST，生成可复用的事实缓存：

```go
type CallFact struct {
    Caller        string
    Callee        string
    Arguments     []string
    ResultTargets []string
    CallLine      int
}

type FlowFactCache struct {
    Calls       []CallFact
    Assignments []AssignmentFact
    Returns     []ReturnFact
}
```

事实缓存只用于当前文件的关系物化，完成后释放。关系的唯一生产者如下：

| 关系 | 唯一生产者 |
| --- | --- |
| `calls` | Call materializer |
| `arg_of` | Call materializer |
| `returns_to` | Call materializer |
| 简单 `value_flow` | BaseFlow materializer |
| 复杂 `value_flow` | FullFlow materializer |
| `reads/writes` | Structural materializer |
| contracts | Contract materializer |

`FullValueFlow` 不得重复生成 `calls`、`returns_to`、直接 `arg_of` 和简单 `value_flow`。

## 5. 阶段配置

建议新增：

```text
StageContracts
StageBaseValueFlow
StageFullValueFlow   // 完整 ValueFlow
```

默认开启：

```text
Index
StructuralFacts
Contracts
Calls
BaseValueFlow
```

默认关闭：

```text
StageFullValueFlow
```

现有规则格式保持不变。迁移期间可保留 `ProcessMinimalFlow`，将其作为 `ProcessBaseValueFlow` 的兼容别名。

## 6. BaseValueFlow 范围

默认保留以下关系：

```go
x := y
x = y
return x
sink(x)
x := source()
```

对应生成：

```text
value_flow
arg_of
returns_to
```

复杂表达式默认不展开，例如：

```go
x := transform(req)
a = b + c
obj.Field[index]
string(x)
[]string{x}
```

这些关系由 `FullValueFlow` 补充。

## 7. 查询和按需升级

查询流程：

```text
Contract source
    -> 反向定位 handler
    -> CallGraph 搜索
    -> BaseValueFlow 搜索
    -> sink
```

如果基础搜索失败：

```text
定位未连通的候选函数
    -> 仅对候选函数启用 FullValueFlow
    -> 补充复杂关系
    -> 重新执行路径搜索
```

`codeindex/others/dataflow` 继续只遍历：

```text
value_flow
arg_of
returns_to
```

`regexscan` 负责 Contract source 到 handler 的反向查找，resolver 使用 `reads/writes`、调用关系和类型关系辅助补全。

## 8. 内存控制

```text
1. 默认关闭完整 ValueFlow
2. CallFact、AssignmentFact 只保存关系物化所需字段
3. 每个函数使用独立临时 scope
4. 事实物化完成后及时释放缓存
5. 按稳定键去重边：from + to + kind + file + line + metadata
6. FullValueFlow 设置函数数量、深度和边数量上限
7. 只对候选函数执行完整分析
8. 记录每阶段 nodes、edges、耗时和峰值内存
```

## 9. 实施顺序

```text
1. 增加 StageContracts 和 StageBaseValueFlow
2. 增加统一处理器接口
3. 从完整 ValueFlow 中拆出 returns_to、direct arg_of、简单赋值和简单 return
4. 让 calls、arg_of、returns_to 复用 CallFact
5. 为各语言实现 BaseValueFlow
6. 将复杂传播保留在 StageFullValueFlow，并默认关闭
7. 增加 scanengine 的 FullValueFlow 按需升级
8. 增加跨语言路径、重复边和内存回归测试
```

## 10. 验收标准

```text
1. 默认扫描能找到 URL/API/config/event -> sink
2. calls、arg_of、returns_to 不重复
3. 关闭完整 ValueFlow 后规则仍可正常执行
4. 开启完整 ValueFlow 后复杂链路能力不降低
5. 所有语言使用一致的阶段和接口语义
6. 默认解析峰值内存明显下降
7. 阶段统计能够区分基础流和完整流耗时
```

## Parser Implementation Status

The parser-side implementation is complete on the `refactor` branch.

- BaseValueFlow and optional FullValueFlow stages are implemented for all built-in primary language handlers.
- Base facts use `FlowFactCache` and language-specific materializers for assignments, returns, arguments, and call results.
- FullValueFlow is disabled by production defaults and can be enabled file-wide or for selected function and method IDs through parser options.
- Candidate IDs are normalized by trimming whitespace and removing empty or duplicate entries.
- Parser regression tests, `go vet ./...`, and `git diff --check` pass.

The following items remain outside this parser-only implementation:

- `scanengine` integration for discovering and requesting candidate functions.
- Cross-file candidate selection and resolver-driven FullValueFlow upgrades.
- FullValueFlow function depth and complexity budgets are implemented in the
  parser and upgrade path; calibration on small, medium, and large projects
  remains.
- Broader cross-language path and memory benchmarks.

## Implementation Boundary

The parser-side stage refactor is complete and now exposes explicit capability reporting
through `ExtractPipeline.SupportsStage` and `SupportedStages`. The parser intentionally does
not implement cross-file contract resolution or choose FullValueFlow candidates; those belong
to the scan and resolver layers.

The system-level work is implemented in the adjacent scan and resolver layers;
the parser remains intentionally limited to stage capability and per-file
extraction:

- `[已实施（外部）]` scanengine candidate discovery and FullValueFlow upgrade requests.
- `[已实施（外部）]` resolver coordination for cross-file and cross-module candidates.
- `[已实施]` function depth and complexity budgets; calibration remains.
- Add cross-language path and memory benchmarks.

## Current Partial-Implementation TODO

- `[已实施（外部）]` resolver-driven cross-file candidate selection beyond
  bounded endpoint neighbor discovery.
- `[已实施]` FullValueFlow depth and complexity budgets; large-project
  calibration remains.
- Expand performance baselines to large projects, memory usage, path-level
  measurements, and repeated upgrades.
- Complete serial full-repository verification for affected parser, codeindex,
  and mgsast packages; targeted serial and race verification is complete.

Completed verification:

- Real SQLite-backed `pathmatch.Execute` upgrade-and-retry regression passed.
- Targeted race tests passed for parser, codeindex, graph providers, pathmatch,
  and graph-index packages.
- Controlled Go and TypeScript benchmark fixtures were sampled three times.

Newly implemented:

- Cross-file resolver-aware candidate discovery follows bounded calls and
  resolved contract/dispatch relations.
- FullValueFlow budgets now cover candidate count, traversal depth/nodes/edges,
  callable fanout, value-flow edges, cyclomatic complexity, and loop depth.

## 2026-08-14 Performance Follow-up

Implemented:

- Go BaseValueFlow now indexes function and method bodies with one AST traversal
  and reuses the index instead of searching from the AST root for every owner.
- Full-index profiling confirms `drain_shadow` is dominated by prepared-statement
  node/edge writes and the final SQLite commit. The existing single transaction
  and bounded 100,000-item buffers are retained.
- A dynamic multi-value INSERT experiment was rejected after it increased the
  parser-repository drain from 23.3 seconds to 75.7 seconds while producing the
  same stored counts.

Remaining:

- Repeat the BaseValueFlow optimization benchmark on larger, multi-language
  repositories before generalizing language-specific AST indexes.
- Investigate SQLite secondary-index maintenance and commit cost separately;
  do not change transaction durability or drop indexes without a failure-path
  and crash-recovery design.
- Complete serial full-repository tests and broad race/vet verification when
  the full external workspaces are included in the execution window; targeted
  serial/race/vet verification is complete.

## 2026-08-13 Completion Update

- Resolver-aware cross-file candidate selection is implemented in the SQLite
  provider and connected to pathmatch with stable score, evidence, ambiguity,
  scope, and budget handling. Bounded adjacency discovery remains the fallback.
- Full repository upgrades rebuild a temporary snapshot and rerun resolver and
  Contracts passes before installing the upgraded provider.
- Base-versus-upgrade benchmarks cover Go, TypeScript, and Python fixtures.

Remaining work outside this parser TODO:

- Large-project, memory, path-level, and repeated-upgrade benchmarks.
- Full graph_store Reader context/error migration and full ScanEngine graphquery
  migration, tracked by the mgsast graphquery TODO.

## 2026-08-14 Verification update

- Parser full tests, race tests, vet, and fixed 11-language semantic snapshots
  pass.
- Codeindex and mgsast targeted serial/race tests, real SQLite pathmatch retry,
  resolver, and Contracts regeneration tests pass.
- The remaining items are measurement scope and system-wide completion checks,
  not missing parser stage implementations.

## 2026-08-14 Parser Performance Completion Review

Implemented in the parser workspace:

- C now reuses a one-pass function body index in BaseValueFlow and
  FullValueFlow.
- Java function bodies, route class-prefix propagation, and grouped local type
  inference avoid repeated AST subtree scans.
- Python, JavaScript, TypeScript, Kotlin, PHP, Rust, and C# framework stages
  share a lazy read-only `SyntaxNodeIndex` through `HandlerCtx`.
- The parser has a repeated small-fixture benchmark covering all 11 built-in
  primary languages and reports allocations.

Verification completed in this workspace:

- `go test ./...`
- `go test -race ./...`
- `go vet ./...`
- Affected-language regression tests and whitespace validation.

Still partial: the benchmark is not a large-project or peak-memory benchmark;
full pre/post node-edge snapshot comparison on a fixed repository and external
codeindex/mgsast end-to-end verification remain system-level TODOs.
