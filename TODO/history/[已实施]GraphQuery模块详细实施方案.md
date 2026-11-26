# sibling GraphQuery 模块详细实施方案

> 状态：已完成（核心功能、性能基线、关键边界回归测试和全量测试均已通过）

## 1. 文档目的

本方案用于指导 sibling GraphQuery 模块实施 `EdgeKind`/`RelationFamily`
查询能力。parser 侧已经提供原子边类型、关系族映射、NodeKind 语义契约和
`ToNode` 端点；本方案不改变已序列化的 `EdgeKind`、`NodeKind` 或节点 ID。

本方案只负责 GraphQuery 查询引擎，不负责：

- parser 语言解析器和单文件边生成；
- resolver 的跨文件符号绑定；
- 新增或重命名原子边类型；
- 将不同关系折叠为一个通用边类型。

## 2. 当前状态和目标

### 2.1 已具备能力

parser 已完成：

- `basetypes.RelationFamily` 及 `EdgeKind -> RelationFamily` 集中映射；
- `EdgeKindsForFamilies`、已知关系族校验和覆盖测试；
- NodeKind callable/type/value/member/scope/resource/contract 分类辅助函数；
- 边方向、端点类型、未解析 `ToNode`、来源和重复边契约测试；
- testdata-parser 跨语言回归矩阵。

### 2.2 GraphQuery 目标

GraphQuery 应同时支持：

1. 原有精确 `AllowedKinds` 查询；
2. 通过 `AllowedFamilies` 查询关系族；
3. 正向、反向、投影和双向查询的一致过滤；
4. 非 calls 关系的可解释查询上下文；
5. 保持旧调用查询 API、结果顺序和默认行为兼容；
6. 在启用宽关系族查询前提供可量化的性能和截断信息。

## 3. 设计原则

### 3.1 原子边优先

关系族只作为查询过滤器，不写入持久化边，也不替代 `Edge.Kind`。
查询结果必须保留实际原子 `EdgeKind`，使调用方能够解释路径来源。

### 3.2 默认行为不变

- 未设置任何关系过滤器时，保持当前 GraphQuery 行为；
- `AllowedKinds` 继续精确匹配；
- calls 专用 API 默认仍只使用 `EdgeCalls`；
- 新的非 calls 查询必须显式声明关系或关系族。

### 3.3 所有方向使用同一过滤规则

正向、反向、投影和双向搜索必须复用同一个关系过滤函数，避免出现：

- 正向允许某关系、反向拒绝同一关系；
- 投影前过滤、投影后绕过过滤；
- 双向搜索两侧使用不同的 family 集合。

### 3.4 未解析边可遍历但必须可解释

只要端点是合法 canonical ID，未解析边可以参与图遍历；结果中必须保留：

- unresolved 状态；
- `Origin`、`Confidence`、`Via`；
- 原始 `SourceFile` 和行号；
- 投影或派生来源。

## 4. 查询策略改造

### 4.1 Policy 字段

在 sibling GraphQuery 现有策略结构中增加：

```go
AllowedKinds    []basetypes.EdgeKind
AllowedFamilies []basetypes.RelationFamily
```

推荐语义：

| 配置 | 行为 |
| --- | --- |
| 两者都为空 | 保持现有“允许全部 eligible edge”行为 |
| 仅 `AllowedKinds` | 精确匹配原子边 |
| 仅 `AllowedFamilies` | 通过 parser 的集中映射展开为原子边 |
| 两者同时存在 | 取并集，保持兼容；在 API 文档中明确说明 |
| 存在未知 family | 不额外放行边，并返回诊断信息 |

不要在 GraphQuery 内复制 `EdgeKind` 到 family 的映射表。统一调用 parser
导出的 `EdgeKindsForFamilies`，保证 parser 和 GraphQuery 的分类一致。

### 4.2 统一边过滤器

新增单一职责过滤函数，所有搜索入口必须使用：

```text
edgeAllowed(edge, policy) -> (allowed, diagnostic)
```

处理顺序建议为：

1. 空边直接拒绝；
2. 检查边是否属于允许的投影/来源范围；
3. 计算精确 kind 集合和 family 展开集合；
4. 应用 confidence、speculative、origin、unresolved 等既有策略；
5. 返回原始 `Edge`，不得复制时丢失元数据。

该函数应被以下路径复用：

- `GraphView.Outgoing`；
- `GraphView.Incoming`；
- 普通 forward/reverse search；
- projected search；
- bidirectional search；
- `ReturnTopPaths`。

### 4.3 诊断信息

查询结果或校验结果应能够区分：

- unknown relation family；
- family 展开后为空；
- 因 confidence/origin 被过滤；
- 因 unresolved 策略被过滤；
- 因 depth/state/fanout/cancellation 被截断。

诊断不应改变旧 API 的成功/失败语义；可先通过可选字段或 debug 结果返回。

## 5. 正向和反向查询

### 5.1 正向查询

正向遍历保持：

```text
edge.From -> edge.To
```

路径中的节点和边必须满足：

```text
path.Nodes[i] -- path.Edges[i] --> path.Nodes[i+1]
```

### 5.2 反向查询

反向搜索使用 incoming 索引，但结果仍按源到汇排列：

```text
source -> ... -> target
```

必须反转路径中的边和节点顺序，但不能交换单条边的 `From`/`To` 字段，
也不能重新构造边导致 `Origin`、`Via`、元数据丢失。

### 5.3 统一预算

两种方向都必须使用相同的：

- 最大深度；
- 最大状态数；
- 最大 fan-out；
- cycle 检测；
- confidence/speculative 过滤；
- context cancellation。

## 6. 双向搜索和 Top Paths

### 6.1 双向搜索

当前“每个访问节点只保留一条最佳前缀”的实现可能丢失不同关系族、置信度
或投影来源下的更优完整路径。改造时：

1. 将搜索状态拆分为节点、深度、关系约束和评分信息；
2. 两侧使用同一个 `edgeAllowed`；
3. 合并 meeting node 时重新校验全局深度和状态预算；
4. 将两侧截断状态合并到最终结果；
5. 使用稳定 tie-breaker，保证相同输入结果顺序稳定。

建议评分顺序：

1. 路径长度；
2. 用户指定的 confidence/成本；
3. unresolved/speculative 数量；
4. 原子 EdgeKind 字典序；
5. 节点 ID 字典序。

### 6.2 `ReturnTopPaths`

`ReturnTopPaths` 必须保留不同的节点序列或边序列，不能只按起点和终点去重。
去重键至少包含：

```text
节点 ID 序列 + 原子 EdgeKind 序列
```

`MaxPaths`、最大深度和状态预算必须同时生效。

### 6.3 必须覆盖的混合路径

- `provides -> route_to_handler -> calls`；
- `implements -> method_dispatch_to -> calls`；
- `writes -> value_flow -> arg_of`；
- `imports -> references -> aliases`；
- 正向和反向的同一 family 查询；
- 一个 family 与一个精确 `EdgeKind` 同时配置。

## 7. Seed 和 calls 专用逻辑

### 7.1 Seed relation policy

当前 seed resolver 若只扫描 `EdgeCalls`，应抽象为显式策略：

```text
SeedRelations = [EdgeCalls] // 默认
```

调用方可以显式增加：

- `instantiates`；
- `provides`/`implements`；
- `reads`/`writes`；
- `typed_as`/`aliases`；
- `value_flow`/`arg_of`。

默认不能把所有 outgoing edge 都当作 callable target，避免把字段、类型或配置
节点误当作调用目标。

### 7.2 Exact relation-site matching

将 `exactCallSiteMatch` 泛化为 relation-site matching：

- 输入显式的关系集合；
- 默认集合仍为 `EdgeCalls`；
- 匹配时校验原子 EdgeKind、SourceFile、Line、端点和必要元数据；
- 不允许只因端点相同就把不同关系合并。

### 7.3 Context 字段边界

`Callers`、`Callees`、调用参数和调用站点字段继续保留为 execution-only。
非执行关系使用通用关系上下文，不污染调用专用字段。

## 8. 结构化关系上下文

为查询结果新增可选的 relation context，推荐包含：

```text
AtomicKind       EdgeKind
Family           RelationFamily
Origin           EdgeOrigin
Confidence       float64
Via              string
SourceFile       string
Line             int
IsUnresolved     bool
IsSpeculative    bool
ProjectionSource EdgeKind/metadata
```

原则：

- 原子 kind 以 `Edge.Kind` 为准；
- family 由集中映射计算，不允许调用方自行猜测；
- projection source 只描述派生关系，不覆盖原始 kind；
- 旧客户端不读取该字段时，结果 JSON/序列化保持兼容。

## 9. 兼容和发布策略

### 阶段 A：内部实现

- 增加 policy 字段和统一过滤器；
- 保持默认调用查询完全不变；
- 增加 feature flag，默认关闭宽 family 查询；
- 只在测试和内部调用方启用。

### 阶段 B：灰度启用

- 允许显式 family 查询；
- 输出诊断和截断统计；
- 记录性能指标；
- 对旧 API 做结果快照对比。

### 阶段 C：稳定发布

- family 查询默认可用，但仍需显式配置；
- calls 仍为 calls 专用 API 的默认关系；
- 删除仅用于实验的开关前，完成性能和兼容性评审。

禁止事项：

- 改变空 policy 的旧语义；
- 将 `AllowedKinds` 改为 family-only 语义；
- 改变 reverse path 的节点/边顺序；
- 丢弃 unresolved、origin、confidence 或 projection 元数据；
- 在 GraphQuery 复制 parser 的关系映射。

## 10. 测试实施矩阵

### 10.1 单元测试

| 测试组 | 必须验证 |
| --- | --- |
| policy | 空筛选、精确 kind、family、并集、未知 family |
| filter | confidence、origin、speculative、unresolved、projection |
| outgoing/incoming | 正向/反向方向和相同过滤结果 |
| reverse path | 源到汇顺序、边对象不变、端点不交换 |
| bidirectional | 交汇、预算、截断、稳定 tie-breaker |
| top paths | 多条不同边序列、MaxPaths、去重和排序 |
| seed | calls 默认、显式非 calls、错误端点拒绝 |
| context | family、origin、via、line、projection source 保留 |

### 10.2 集成测试

至少建立以下 fixture：

1. route：`provides -> route_to_handler -> calls`；
2. inheritance：`implements -> method_dispatch_to -> calls`；
3. dataflow：`writes -> value_flow -> arg_of`；
4. type：`imports -> aliases -> typed_as`；
5. unresolved：未解析目标仍可按 family 遍历；
6. mixed：同一图中同时存在执行、类型、访问和数据流关系。

每个 fixture 都要同时验证：

- 原子 EdgeKind；
- family 过滤结果；
- 正向和反向路径；
- 节点/边顺序；
- relation context；
- 默认 calls 查询结果未变化。

### 10.3 兼容性测试

- 旧 `AllowedKinds` 查询的结果快照不变；
- 旧 `Callers/Callees` 只返回 calls 关系；
- 无 GraphQuery family 配置时不增加路径；
- 序列化结果中原有字段保持兼容；
- parser 全量回归测试继续通过。

## 11. 性能和可观测性

必须记录以下指标，并按 exact kind 与 family 查询分别比较：

- 查询总耗时；
- visited state 数量；
- 实际遍历边数；
- family 展开后的 edge kind 数量；
- 最大 fan-out；
- unresolved 边数量；
- projection 数量；
- 截断原因和发生 frontier；
- 峰值内存。

验收建议：

- exact `EdgeCalls` 查询性能不能明显退化；
- family 查询的开销必须可观测；
- 超过预算时必须稳定截断，不允许无界扩张；
- reverse/bidirectional 不得因 family 过滤产生数量级异常状态增长。

## 12. 分阶段任务清单

### P0：兼容基础

- [x] 确认 sibling GraphQuery 当前 Policy、GraphView、SearchResult 和序列化边界。
- [x] 引入 `AllowedFamilies`，不改变现有字段语义。
- [x] 实现统一边过滤（当前实现名为 `Evaluate`）。
- [x] 为 exact kind 查询建立旧结果回归测试。
- [x] 增加未知 family 诊断和单元测试。

### P1：遍历一致性

- [x] 接入 Outgoing/Incoming、forward/reverse 所有入口。
- [x] 接入 projection 和 bidirectional 两侧。
- [x] 修正 reverse path 的顺序和原始边保留。
- [x] 完善双向 meeting state、预算和稳定排序。
- [x] 实现 `ReturnTopPaths` 的序列级去重。

### P1：Seed 与关系上下文

- [x] 将 calls-only seed 抽象为显式 `SeedRelations`。
- [x] 泛化 exact relation-site matching。
- [x] 增加非执行 relation context。
- [x] 保持 Callers/Callees execution-only。

### P2：性能和完成验收

- [x] 增加 family 查询 benchmark。
- [x] 增加 fan-out/state/memory 指标。
- [x] 完成关键边界回归测试和全量测试。
- [x] 评审是否默认开放 family 查询。

以下发布治理项不纳入当前内部 GraphQuery 方案：

- feature flag 和灰度日志：当前为内部稳定库，没有必要引入额外运行时配置。
- 旧 API 快照和回滚验证：本次不改变持久化格式；现有兼容回归测试已覆盖必要边界。

## 13. 完成标准

全部满足以下条件后，才能将 GraphQuery 任务标记为已完成：

1. exact kind 查询结果与基线回归测试兼容；
2. family 查询支持正向、反向、投影和双向路径；
3. `Edge.Kind`、端点、方向、origin、confidence、unresolved 和 via 信息完整；
4. `ReturnTopPaths` 不因端点相同而错误合并不同路径；
5. seed 默认仍只解析 calls，并可显式配置其他关系；
6. 未知 family 有诊断且不会放开全部边；
7. 混合关系族 fixture 和反向路径测试全部通过；
8. 性能指标、预算截断和兼容策略已验证；
9. parser、codeindex、mgsast 全量测试均通过。

## 14. 实施验证记录

2026-08-16 完成最终验证：

- benchmark：`exact_kind` 约 `198315 ns/op`、`355394 B/op`、`1547 allocs/op`；`relation_family` 约 `287280 ns/op`、`381435 B/op`、`1818 allocs/op`（20 次运行基线）。
- 关键边界测试覆盖未知 family、未解析边保留与统计、状态预算截断。
- `parser`：`go test ./...` 通过。
- `codeindex`：`go test ./...` 通过。
- `mgsast`：`go test ./...` 通过。

## 15. 实施顺序建议

推荐严格按以下顺序：

```text
Policy/edgeAllowed
    -> forward/reverse
    -> projection/bidirectional
    -> seed/relation-site
    -> relation context
    -> top paths
    -> benchmark/feature flag
    -> 灰度发布
```

不要在 `AllowedFamilies` 和统一过滤器稳定前直接修改双向搜索或扩大默认遍历范围。
> RouteToHandler note: `route_to_handler` is a query-time projection derived from `provides`; it is not persisted by parser or codeindex.
