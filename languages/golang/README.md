# Go 语言解析器

Go 语言代码图解析器，基于 tree-sitter 从 Go 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` + `ClosureProcessor` + `FrameworkProcessor` optional interfaces

## Features

### P0 (Completed)

- 函数、方法、类型、接口定义提取
- 结构体字段、变量、常量、枚举成员（iota）提取
- 导入语句解析
- 函数参数、泛型类型参数提取
- 调用表达式采集

### P1 (Completed)

- 类型推断：从变量声明和短变量声明中推断类型
- 文档提取：从注释中提取文档字符串
- 可见性分析：基于命名约定判断公开/私有
- 复杂度分析：圈复杂度和认知复杂度计算

### P2 (Completed)

- 数据流边发射（EdgeValueFlow/EdgeArgOf/EdgeReturnsTo）
- 调用边解析和发射（含 gRPC stub 识别）
- 类型引用和值引用边
- 写入边和读取边
- SQL 检测（emitGoSQLEvents/emitGoSQLCallsiteEdges）
- 发布/订阅事件检测（emitGoPubsubEvents）
- 可观测性检测（emitGoObservabilityEvents）
- 功能标志检测（emitGoFlagChecks）
- WebSocket 检测（emitGoWebSocketEvents）
- 配置键检测（emitGoConfigKeys）
- Gin 路由检测（emitGoGinRoutes）
- 字符串观察检测（emitGoStringEvents）
- 闭包捕获节点和边
- 函数值引用候选和值引用候选扫描

### Framework

- Gin 中间件链（mineGinMiddleware）
- WebSocket 升级边

## Files

| File                         | Description                                                                |
|:-----------------------------|:---------------------------------------------------------------------------|
| `handler.go`                 | NodeHandler + staged flow + ClosureProcessor + FrameworkProcessor 实现 |
| `extractor.go`               | Pipeline 转发器（Extractor 接口，含 SetEnvHelperNames）                             |
| `query_walk.go`              | 查询调度 + 回调分发                                                                |
| `nodes.go`                   | 节点发射逻辑                                                                     |
| `edges.go`                   | 通用边发射                                                                      |
| `call_edges.go`              | 调用边发射                                                                      |
| `type_edges.go`              | 类型引用边发射                                                                    |
| `write_edges.go`             | 写入边发射                                                                      |
| `struct_fields.go`           | 结构体字段遍历                                                                    |
| `imports.go`                 | 导入解析                                                                       |
| `dataflow.go`                | 数据流遍历                                                                      |
| `dataflow_expr.go`           | 表达式级数据流遍历                                                                  |
| `dataflow_walk.go`           | 数据流 walk 辅助                                                                |
| `function_shape.go`          | 函数签名结构化                                                                    |
| `generic_params.go`          | 泛型参数                                                                       |
| `edge_types.go`              | 边类型常量                                                                      |
| `closures.go`                | 闭包节点发射                                                                     |
| `channels.go`                | channel 边                                                                  |
| `temporal.go`                | Temporal 工作流检测                                                             |
| `orm.go` \| `orm_helpers.go` | ORM 表名覆盖                                                                   |
| `sql.go`                     | SQL 事件检测                                                                   |
| `pubsub.go`                  | 发布/订阅事件                                                                    |
| `observability.go`           | 可观测性事件                                                                     |
| `flags.go`                   | 功能标志检测                                                                     |
| `gin.go`                     | Gin 路由检测                                                                   |
| `grpc.go`                    | gRPC stub 调用                                                               |
| `configs.go`                 | 配置键检测                                                                      |
| `strings.go`                 | 字符串观察检测                                                                    |
| `websocket.go`               | WebSocket 事件                                                               |
| `helpers.go`                 | 辅助函数                                                                       |
| `helpers_doc.go`             | 文档注释提取                                                                     |
| `helpers_complexity.go`      | 复杂度计算                                                                      |
| `tonode_helpers.go`          | ToNode 辅助函数                                                                |
| `type_env.go`                | 类型环境                                                                       |
| `queries.go`                 | tree-sitter 查询定义                                                           |
