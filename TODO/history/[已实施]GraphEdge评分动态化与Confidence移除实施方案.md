# GraphEdge 评分动态化与 Confidence 移除实施方案

## 1. 目标

移除 `GraphEdge.Confidence` 和 `GraphEdge.ConfidenceSource`，避免把动态评分结果误认为图边事实。

最终规则：

```text
持久化事实：Origin、必要的 evidence/reason
运行时派生：State、OriginScore、candidate rank
GraphEdge：不包含 Confidence
```

`confidence` 和可推导的 `State` 只能在查询、路径计算、扫描或报告生成阶段动态派生，不能写入 SQLite 或作为 GraphEdge 的固定字段。

## 2. 当前状态

当前 SQLite `edges` 表保存 `origin`，没有边级 `confidence` 列。`mgsast` 在读取图边时根据 `Origin` 生成 `GraphEdge.Confidence`，并在过滤、路径排序和 Web UI 中继续使用该字段。

因此当前主要问题是 API 模型中存在一个派生字段，而不是数据库已经保存了错误的评分事实。

## 3. 评分契约

### 3.1 唯一评分入口

使用 `parser/basetypes` 中的 `OriginScore(origin)` 作为唯一 Origin 到数值评分的映射。

禁止：

- 在 mgsast、codeindex、Web UI 中重复维护 Origin 分数表；
- 使用 `evidence_level` 或 `evidence_source` 直接计算第二套分数；
- 将候选临时分数写入数据库；
- 将 `MetaScore` 等业务分数当作图边可信度。

### 3.2 评分与证据的职责

```text
EvidenceSource/EvidenceLevel：解释证据来源和类型
Origin：最终边可信度等级
OriginScore：由 Origin 动态派生的数值
```

硬约束必须在评分前执行：

```text
硬约束过滤
  -> 确定 Origin
  -> OriginScore(origin)
  -> 查询过滤或路径排序
```

`OriginScore` 是排序和过滤权重，不是统计概率。候选 `Rank` 只是运行时排序序号，不是第二套评分机制，也不持久化。

## 4. 代码改造范围

### 4.1 GraphEdge 模型

修改：


- `mgsast/graphprov/models.go`

删除：

- `GraphEdge.Confidence`；
- `GraphEdge.ConfidenceSource`。

GraphEdge 保留 `Origin` 和边的结构事实；如果对外需要 `State`，应由读取或查询阶段动态计算。

### 4.2 数据读取和转换

修改：

- `mgsast/graphprov/sqlite/reader_helpers.go`；
- `mgsast/scanengine/codeindexquery/engine.go`；
- 其他把 `basetypes.Edge` 转换为 `GraphEdge` 的适配器。

要求：

- 不再向 GraphEdge 写入评分；
- 不从 SQLite 读取边级 confidence；
- 保留 Origin 原值；
- 未知 Origin 统一由评分函数按 `OriginUnknown` 处理。

### 4.3 查询和过滤

修改以下位置，将 `edge.Confidence` 改为统一动态评分：

- `mgsast/webui/confidence.go`；
- `mgsast/webui/flow_paths.go`；
- `mgsast/webui/reference_routes.go`；
- `mgsast/scanengine/engine/path_retention.go`；
- `mgsast/scanengine/pathmatch`；
- `mgsast/scanengine/regexscan`；
- `mgsast/scanengine/codeindexquery`。

所有边评分必须通过统一 helper 调用 `basetypes.OriginScore`，业务代码不得自行建立 Origin 到分数的映射。

### 4.4 路径和报告评分

路径级评分可以保留，因为它是一次查询的动态结果，不是边的持久化属性。

要求：

- 路径评分根据路径中各边的 Origin 动态计算；
- 明确区分 `PathConfidence` 和 Edge Origin；
- 安全 finding 的 confidence 属于业务评分，不能与图边评分混用。

### 4.5 SQLite 和 codeindex

检查并保持：

- `codeindex/graph/graph_sqlite/schema.go` 不增加边级 confidence；
- `store.go`、edge update、reindex 路径不写入 confidence；
- `origin` 只能使用 `basetypes.Origin*` 常量；
- `MetaScore` 等字段不参与图边可信度计算；
- 候选临时评分不持久化。

## 5. 实施顺序

### 阶段一：冻结契约

- 增加 OriginScore 动态计算测试；
- 增加未知 Origin 测试；
- 增加 SQLite schema 不含边级 confidence 的测试；
- 确认路径级评分和 finding confidence 的边界。

### 阶段二：移除 GraphEdge 字段

- 删除 GraphEdge 两个字段；
- 清理 GraphEdge 构造和 SQLite reader；
- 清理 mock 和模型测试；
- 解决编译错误。

### 阶段三：迁移调用方

- 改造 Web UI 过滤；
- 改造路径保留和排序；
- 改造 scanengine 和报告适配；
- 保持现有 Origin 过滤语义不变。

### 阶段四：清理重复评分机制

- 搜索并删除重复 Origin 分数表；
- 禁止直接访问 `GraphEdge.Confidence`；
- 区分图边评分、路径评分和安全 finding 评分；
- 检查 JSON 输出和 API 文档。

### 阶段五：全量验证

执行：

- `parser` 全量测试；
- `codeindex` graph/resolver/indexer 全量测试；
- `mgsast` graphprov、scanengine、webui 全量测试；
- 根仓库集成测试；
- `go vet ./...`；
- `git diff --check`。

## 6. 兼容性影响

删除字段会影响：

- mgsast 内部 Go API；
- GraphEdge JSON 输出；
- 依赖 GraphEdge 的测试和外部调用方。

建议作为一次明确的接口变更同步完成，不保留旧的 confidence 字段，否则会形成两套评分机制。

如果必须兼容旧客户端，应通过 API 版本或独立的查询响应 DTO 过渡，不应恢复 GraphEdge 字段。

## 7. 验收标准

- 代码中不存在 `GraphEdge.Confidence` 和 `GraphEdge.ConfidenceSource`；
- SQLite `edges` 表不存在边级 confidence；
- 所有边评分均由 Origin 动态派生；
- 同一数据库可以在不同评分策略下得到不同查询结果；
- `ConfidenceFilter` 仍能正确工作；
- 路径评分仍然正确；
- finding confidence 不受图边字段移除影响；
- 动态语言、弱候选和 unresolved 边仍可按 Origin 正确筛选。

## 8. 风险控制

### API 兼容风险

先完成全仓库搜索和测试迁移，再删除字段；不保留隐式兼容字段。

### 评分逻辑分散

只允许 `OriginScore` 作为 Origin 数值映射入口，增加静态检查或测试防止新增重复映射。

### Origin 变更导致历史结果变化

Origin 作为稳定字符串事实保存。评分权重变化只影响查询结果，不要求重建数据库；必要时在查询响应中记录评分策略版本。

### 多候选边评分不一致

每条候选边只保存自己的 Origin，候选排序和路径评分均在运行时根据当前策略计算。
