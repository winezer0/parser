# KindGRPC 统一为 Contract 契约节点实施方案

> 状态：已实施（2026-09-14）。本文件记录的代码、索引版本、契约元数据和测试同步已完成。

## 1. 背景

当前图模型同时存在两套 gRPC 语义：

- `KindContract` + `contract_type=grpc`：表示协议契约、服务或方法端点。
- `KindGRPC`：独立节点类型，主要出现在节点类型声明、路由绑定和少量兼容判断中。

契约类型常量已经包含 `ContractGRPC = "grpc"`，gRPC 契约 ID 也已经采用 `grpc::...` 形式。两套节点类型会导致节点筛选、契约关系展示和路由绑定语义不一致。

### 1.1 现状确认结果

- `KindGRPC` 目前只出现在节点类型声明、有效性注册、图存储 parity 检查和 3 处“可调用路由节点”判断中，未发现生产代码实际创建 `KindGRPC` 节点的入口。
- 工作区内的 SQLite 索引和 JSON fixture 未发现 `kind=grpc` 存量节点，因此本方案不需要编写旧 `KindGRPC` 节点转换器。
- `KindEvent` 不是重复的契约节点：路由事件和 WebSocket/DI 事件会作为解析事实保留，并由 `codeindex/separser/synthesis` 额外生成规范的 `KindContract` 节点。
- `KindEvent + event_kind=pubsub` 仍承担 `emits`、`listens_on` 等事件关系；系统从事件边生成 `topic` 契约，但不应删除事件节点。
- `KindString`、`KindConfigKey`、`KindTable`、`KindResource` 是字符串、配置或资源节点，不属于协议契约节点。

## 2. 最终决策

统一使用以下模型：

```text
kind          = contract
contract_type = grpc
contract_id   = grpc::<service-or-method-identity>
```

gRPC 实现代码仍使用普通代码节点：

```text
function / method / type / closure
```

`KindGRPC` 退役，不新增兼容节点类型。

以下 gRPC 调用证据继续保留，因为它们描述调用实现而不是节点身份：

- `ViaGRPCStub`
- `MetaGRPCService`
- `MetaGRPCMethod`
- 带有 gRPC stub 语义的 `calls` 边

## 3. 迁移边界

虽然当前仓库没有实际 `KindGRPC` 存量，外部输入或历史 fixture 必须在导入边界完成事实分类，禁止在运行时保留双类型兼容：

| 旧节点事实 | 目标类型 | 处理方式 |
|---|---|---|
| 存在 `contract_id`、契约类型或契约角色 | `KindContract` | 补齐标准契约元数据 |
| 只有源码位置、类型或方法信息 | `KindType` / `KindMethod` / `KindFunction` | 恢复为普通实现节点 |
| 两类信息都缺失 | 无 | 拒绝生成并记录诊断 |

以下节点不参与本次迁移：

- `KindEvent + event_kind=route`：保留为路由解析事实，由合成阶段生成 `KindContract`。
- `KindEvent + event_kind=pubsub`：保留为事件/消息事实，由事件边生成 `contract_type=topic` 契约。
- `KindString`、`KindConfigKey`、`KindTable`、`KindResource`：保留各自资源语义。

契约字段统一使用以下元数据键：

- `MetaContractID`
- `MetaContractType`
- `MetaRole`
- `MetaContractOrigin`
- `MetaContractBindingStatus`
- `MetaContractBindingReason`
- `MetaContractMeta`

### 3.1 契约类型元数据统一

规范化后的 `KindContract` 节点统一使用 `MetaContractType` 保存协议类型。需要同步调整：

- `codeindex/separser/synthesis/contract_graph.go` 的契约节点写入。
- `mgsast/graphprov/sqlite/reader_helpers.go` 的 WebUI 投影。
- 路由、入口点和契约解析中读取协议类型的代码。

`MetaType` 保留为通用节点类型元数据，不再作为契约协议类型的规范来源。当前仓库没有旧格式存量，因此运行时不提供 `MetaType` fallback；未来接入历史数据时必须在导入边界转换一次，重建后不得写入旧格式。

## 4. 代码修改范围

### 4.1 基础类型

- 删除 `parser/basetypes/const_node_kind.go` 中的 `KindGRPC`。
- 删除 `parser/basetypes/const_node_kind_valid.go` 中的 `KindGRPC` 注册。
- 更新 `codeindex/graph/graph_store/parity_audit_test.go`，删除 `KindGRPC` 的类型断言。
- 保留 `ContractGRPC` 及其他 `ContractType` 常量。
- 检查所有节点类型校验、节点 kind 列表和序列化测试。

### 4.2 路由和契约解析

处理以下文件中的 `KindGRPC` 分支：

- `parser/graphrelations/route_dispatch.go`
- `codeindex/resolver/contracts/route_bind.go`
- `codeindex/separser/synthesis/from_events.go`

这些位置的 `KindGRPC` 当前用于判断“可作为路由处理器的实现节点”。删除后只保留真实可调用实现：

```text
function / method / closure / type
```

不能用 `KindContract` 替代，因为契约节点不是路由处理器实现。

契约节点本身应通过 `provides`、`consumes`、`matches` 和路由关系连接到实现节点。

### 4.3 契约生成

所有 gRPC 服务和方法契约生成逻辑必须保证：

1. 节点 `Kind` 为 `KindContract`。
2. `MetaContractType` 为 `ContractGRPC`，不再只写 `MetaType`。
3. `MetaContractID` 使用稳定的 `grpc::...` 规范格式。
4. `MetaRole`、来源、绑定状态和绑定原因按现有契约规范写入。
5. 实现函数、方法和类型保持普通代码节点身份。

路由型和 pub/sub 型 `KindEvent` 不在此处转换；它们通过现有合成流程生成对应的 HTTP、WebSocket、DI 或 topic 契约节点。

## 5. 节点 ID、索引和版本

契约元数据规范变化可能导致投影结果和查询结果变化，禁止在旧图上局部修补。

当前工作区未发现 `kind=grpc` 存量节点，因此不需要执行 `KindGRPC` 到 `KindContract` 的数据转换；迁移重点是删除死类型引用并统一契约元数据。

实施时必须：

1. 提升 `codeindex/analysiscontract/revision.go` 中的 `ParserContractRevision`。
2. 让旧分析索引因版本不匹配而被拒绝或自动重建。
3. 整体重建节点、边和契约关系索引。
4. 禁止新生成 `kind=grpc` 节点，并检查所有边端点均指向当前图中的有效节点。
5. 重建后验证 `KindEvent` 路由事实、pub/sub 事实和派生 `KindContract` 均按预期共存。

项目处于开发阶段，不增加旧 `KindGRPC` 的长期兼容层。

## 6. WebUI 同步

### 6.1 节点和筛选

- 删除 WebUI 节点类型列表中的 `grpc`。
- gRPC 节点统一显示为 `contract`。
- 协议类型显示为 `contract_type=grpc`。
- 契约页面和节点搜索继续支持 gRPC 契约。

### 6.2 边侧栏

对 `provides`、`consumes`、`matches` 边增加条件式“契约关系”分组。

默认显示：

- 关系方向和类型
- Contract ID
- 协议类型
- 端点角色
- 契约来源
- 绑定状态

高级信息默认折叠：

- 契约符号
- 绑定原因
- 契约元数据

契约页面选中关系时，需要同时传递 `from_node` 和 `to_node`，不能只传递 `relation.edge`。普通图谱边没有契约端点上下文时不显示该分组。

节点侧栏保留完整契约信息：

- `KindContract` 节点显示“契约信息”。
- 普通代码节点关联契约时显示“契约绑定”。

## 7. 测试计划

### 7.1 Go 测试

补充或更新以下测试：

- gRPC 契约节点的 `Kind` 为 `KindContract`。
- `contract_type` 为 `grpc`，并由 `MetaContractType` 规范写入。
- `contract_id` 格式和稳定性正确。
- provider、consumer 和 matches 关系正确。
- 路由处理器仍绑定到 function/method/type 等实现节点。
- 不再生成 `kind=grpc`。
- 路由型 `KindEvent` 仍保留，且能够生成对应 `KindContract`。
- pub/sub 型 `KindEvent` 仍保留，且能够生成 topic 契约。
- `MetaType` 不再作为规范化契约类型来源。
- 旧索引因分析契约版本变化而触发重建。
- 所有生成边的端点均存在。

重点检查现有测试和 fixture：

- `parser/graphrelations`
- `codeindex/separser`
- `codeindex/resolver/contracts`
- `codeindex/indexer`
- `mgsast/webui`

### 7.2 前端测试

- 节点列表不再把 `grpc` 当作独立 kind。
- gRPC 契约显示为 `contract`，协议类型为 `grpc`。
- 契约关联边显示“契约关系”分组。
- 普通 `calls`、`reads`、`value_flow` 边不显示契约分组。
- 契约关联边的端点信息能够正确显示。
- 长契约符号可截断并保留完整值查看能力。

## 8. 实施结果

1. 已确认无 `KindGRPC` 生产入口和存量 fixture；路由/pubsub Event 未迁移。
2. 已统一契约节点输出为 `KindContract + MetaContractType`，包括 gRPC 在内的协议类型均由 `contract_type` 表达。
3. 已同步契约投影、路由解析、入口点和契约解析读取逻辑，移除 `MetaType` fallback。
4. 已删除 `KindGRPC` 常量、校验和路由处理器兼容分支。
5. 已将 `ParserContractRevision` 从 14 提升至 15，强制旧索引重建。
6. 已更新 Go 测试、fixture 和节点类型 parity 检查；契约边仍保留边级 `MetaType` 协议证据。
7. WebUI 的契约节点/契约边分组改造已在同一阶段完成。

## 8.1 验证结果

- 定向 Go 测试全部通过：`parser/graphrelations`、`codeindex/separser/synthesis`、`codeindex/resolver/contracts`、`codeindex/resolver/contracts/matching`、`codeindex/indexer`、`codeindex/graph/graphquery/traverse`、`codeindex/graph/graph_sqlite`、`mgsast/graphprov/sqlite`、`codeindex/analysiscontract`。
- 已补充 gRPC 合成节点验收测试，直接断言 `KindContract`、`MetaContractType=grpc`、稳定 `grpc::...` ID，并确认不写入旧 `MetaType`。
- `KindGRPC` 在源码中已无残留引用。
- 契约节点生产代码统一写入 `MetaContractType`；契约边的 `MetaType` 仅用于边关系协议证据。

## 9. 验收标准

以下条件必须全部满足：

```text
生产代码中不再创建或依赖 KindGRPC 节点
图数据中不再出现 kind=grpc
gRPC 契约统一使用 kind=contract + contract_type=grpc
规范化契约节点统一使用 MetaContractType
gRPC 实现代码仍保持 function/method/type 等节点类型
provides/consumes/matches 关系完整保留
ViaGRPCStub 和 gRPC 调用证据不丢失
旧索引会被版本校验强制重建
路由和 pub/sub Event 事实节点未被误迁移
WebUI 能区分契约节点、契约绑定和普通 gRPC 调用
```

## 10. 风险与处理

- **旧节点 ID 变化**：通过整库重建和版本门禁处理，不做局部兼容。
- **实现节点误转为契约节点**：执行第 3 节的事实分类规则，并增加负向测试。
- **契约类型字段缺失**：在契约生成入口统一规范化，不在 UI 层猜测。
- **普通 gRPC 调用被误显示为契约关系**：只有契约边类型或明确契约端点才显示契约分组。
- **旧测试仍使用 `kind=grpc`**：统一更新 fixture，不保留双类型断言。
