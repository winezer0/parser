# Rust 语言解析器

Rust 语言代码图解析器，基于 tree-sitter 从 Rust 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` + `FrameworkProcessor` optional interfaces

## Features

### P0 (Completed)

- 函数定义、结构体、枚举定义提取
- trait 定义、impl 块提取
- enum variant、结构体字段提取
- const 常量、static 静态变量提取
- use 导入语句解析
- 局部变量类型推断
- 调用表达式采集（member / path / 普通）
- 字段读取/写入表达式采集
- index 表达式读取/写入采集
- tracing 宏表达式采集

### P1 (Completed)

- Trait 支持：trait 定义和 impl 块
- 类型推断：从 let 声明中推断类型

### P2 (Completed)

- 数据流边发射
- 延迟调用边解析和发射
- 字段读取/写入边发射（含 index 读写）
- channel 事件检测
- tracing 事件检测

### Framework

- Axum 路由边检测
- Actix Web 路由边检测

## Files

| File                   | Description                                             |
|:-----------------------|:--------------------------------------------------------|
| `handler.go`           | NodeHandler + staged flow + FrameworkProcessor 实现 |
| `extractor.go`         | Pipeline 转发器（Extractor 接口）                              |
| `nodes.go`             | 节点发射逻辑                                                  |
| `edges.go`             | 边发射逻辑                                                   |
| `imports.go`           | 导入解析逻辑                                                  |
| `dataflow.go`          | 数据流遍历入口                                                 |
| `dataflow_expr.go`     | 表达式级数据流处理                                               |
| `dataflow_handlers.go` | 数据流处理回调                                                 |
| `events.go`            | 事件检测（channel/tracing）                                   |
| `function_shape.go`    | 函数签名结构化                                                 |
| `axum.go`              | Axum 框架边检测                                              |
| `actix.go`             | Actix Web 框架边检测                                         |
| `helpers.go`           | 辅助函数                                                    |
| `tonode_helpers.go`    | ToNode 辅助函数                                             |
| `queries.go`           | tree-sitter 查询定义                                        |
