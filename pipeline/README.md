# `parser/pipeline` 解析提取管道

## 概述

`pipeline` 定义语言解析器接入统一提取流程所需的接口、阶段配置和 Tree-sitter 语法树生命周期管理。它连接解析树、语言处理器、节点发射器和语义处理阶段。

## 核心组件

- `NodeHandler`：语言解析器的主处理接口。
- `ParseTree`：带引用计数的语法树句柄，统一管理 Tree-sitter 树、源代码和语言信息。
- `ExtractOptions`：控制可选提取阶段；零值默认关闭完整 `FullValueFlow`，其他已实现阶段按能力运行。
- 各类处理器接口：覆盖节点提取、结构事实、契约、值流、调用、闭包、SQL、路由、配置、框架和可观测性等语义阶段。
- 阶段运行器：按约定顺序组织解析和后处理流程。

## 阶段接口

`NodeHandler` 是每种 pipeline 语言的必选接口，负责基础节点提取。以下接口按语言能力选择性实现：

| 接口 | 阶段 | 默认状态 | 责任 |
| --- | --- | --- | --- |
| `ContractProcessor` | `StageContracts` | enabled | 外部入口和契约事实 |
| `StructuralProcessor` | `StageStructuralFacts` | enabled | reads、writes、实例化和引用事实 |
| `APIFlowProcessor` | `StageAPIFlow` | enabled | API/framework event observations |
| `CallProcessor` | `StageCalls` | enabled | 调用边 |
| `ClosureProcessor` | `StageClosures` | enabled | 闭包节点和捕获关系 |
| `BaseValueFlowProcessor` | `StageBaseValueFlow` | enabled | 简单赋值、参数和返回流 |
| `ReturnsToProcessor` | `StageReturnsTo` | enabled | 无 BaseValueFlow 时的 returns-only fallback |
| `FullValueFlowProcessor` | `StageValueFlow` | disabled | 复杂值传播 |
| `SQLProcessor` | `StageSQL` | enabled | SQL/RPC 调用点 |
| `PubSubProcessor` | `StagePubSub` | enabled | 消息队列事件 |
| `ObservabilityProcessor` | `StageObservability` | enabled | 监控和遥测 |
| `RouteProcessor` | `StageRoutes` | enabled | 路由注册 |
| `WebSocketProcessor` | `StageWebSocket` | enabled | WebSocket 升级 |
| `ConfigProcessor` | `StageConfig` | enabled | 配置键和环境变量 |
| `FlagProcessor` | `StageFlags` | enabled | 功能标志 |
| `FrameworkProcessor` | `StageFramework` | enabled | 框架语义 |

通过 `ExtractPipeline.SupportsStage` 检查单个能力，通过 `SupportedStages` 获取按执行顺序排列的能力列表。`StageBaseValueFlow` 只表示真正实现了 `BaseValueFlowProcessor` 的 handler；仅实现 `ReturnsToProcessor` 的 handler 通过 `StageReturnsTo` 表示。

实际执行顺序为：

```text
Contracts -> StructuralFacts -> APIFlow -> Calls -> Closures ->
BaseValueFlow/ReturnsTo -> FullValueFlow -> SQL -> PubSub ->
Observability -> Routes -> WebSocket -> Config -> Flags -> Framework
```

`forest` 提取器直接实现 `basetypes.Extractor`，只提供通用签名、节点和导入提取，不实现上述 pipeline 阶段。

## 生命周期约定

`ParseTree` 创建后持有一个引用。长期保存时调用 `Acquire`，使用完成后调用 `Release`；引用归零后底层资源才会释放。源代码切片由调用方提供并保持只读。

## 测试

```bash
go test ./pipeline
```
