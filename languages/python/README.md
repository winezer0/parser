# Python 语言解析器

Python 语言代码图解析器，基于 tree-sitter 从 Python 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` optional interfaces

## Features

### P0 (Completed)

- 函数定义、类定义提取
- import / from-import / 相对导入语句解析
- 顶层变量声明提取
- 类型注解变量、构造函数推断变量类型推断
- 调用表达式采集（attr / 普通 / subcall）
- raise 异常边发射

### P1 (Completed)

- 类型推断：从变量声明和构造函数调用中推断类型
- 文档提取：从 docstring 中提取文档
- 可见性分析：基于下划线前缀判断公开/私有
- 异常追踪：提取 raise 语句中的异常类型

### P2 (Completed)

- 数据流边发射
- 调用边解析和发射
- 字段访问边发射
- 函数值引用候选和值引用候选扫描
- Databricks 语义补充

## Files

| File                   | Description                        |
|:-----------------------|:-----------------------------------|
| `handler.go`           | NodeHandler + staged flow 实现 |
| `extractor.go`         | Pipeline 转发器（Extractor 接口）         |
| `nodes.go`             | 节点发射逻辑                             |
| `edges.go`             | 边发射逻辑                              |
| `imports.go`           | 导入解析逻辑                             |
| `dataflow.go`          | 数据流遍历入口                            |
| `dataflow_expr.go`     | 表达式级数据流处理                          |
| `dataflow_handlers.go` | 数据流处理回调                            |
| `reads.go`             | 读取边发射                              |
| `closures.go`          | 闭包处理                               |
| `async.go`             | 异步 spawn 边                         |
| `pubsub.go`            | 发布/订阅事件                            |
| `function_shape.go`    | 函数签名结构化                            |
| `helpers.go`           | 辅助函数                               |
| `queries.go`           | tree-sitter 查询定义                   |
