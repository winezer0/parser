# Kotlin 语言解析器

Kotlin 语言代码图解析器，基于 tree-sitter 从 Kotlin 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` + `FrameworkProcessor` optional interfaces

## Features

### P0 (Completed)

- 类定义、object 声明提取
- 顶层函数、成员方法提取
- 属性声明（val/var）提取
- import 导入语句解析
- 类型化属性类型推断
- 调用表达式采集（member / 普通 / 构造函数）
- 字段读取/写入表达式采集

### P1 (Completed)

- Kotlin object 声明支持
- val/var 属性声明支持

### P2 (Completed)

- 数据流边发射
- 延迟调用边解析和发射
- 字段读取/写入边发射
- Lambda 捕获边（emitKotlinLambdaCaptures）

### Framework

- Spring 框架边检测（emitSpringEdges）
- Ktor 框架边检测（emitKtorEdges）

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
| `closures.go`          | Lambda 捕获处理                                             |
| `spring.go`            | Spring 框架边检测                                            |
| `ktor.go`              | Ktor 框架边检测                                              |
| `function_shape.go`    | 函数签名结构化                                                 |
| `helpers.go`           | 辅助函数                                                    |
| `tonode_helpers.go`    | ToNode 辅助函数                                             |
| `queries.go`           | tree-sitter 查询定义                                        |
