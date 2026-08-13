# JavaScript 语言解析器

JavaScript 语言代码图解析器，基于 tree-sitter 从 JS/JSX 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` optional interfaces

## Features

### P0 (Completed)

- 函数定义、箭头函数、匿名箭头函数提取
- 类定义、对象方法、class 字段/箭头字段提取
- import/export 导入语句解析
- re-export 重导出、require() CommonJS 导入解析
- 顶层变量声明提取
- 调用表达式采集（member / 普通 / new）

### P1 (Completed)

- CommonJS 支持：require() 导入
- ES Module 支持：import/export 语法

### P2 (Completed)

- 数据流边发射
- 调用边解析和发射（含 React Native bridge 识别）
- 字段读取/写入边发射
- JSX render 边发射（emitJSXRenderEdges）
- 框架模板通道（ApplyFrameworkTemplatePasses）
- 类型环境构建

## Files

| File                   | Description                        |
|:-----------------------|:-----------------------------------|
| `handler.go`           | NodeHandler + staged flow 实现 |
| `extractor.go`         | Pipeline 转发器（Extractor 接口）         |
| `nodes.go`             | 节点发射逻辑                             |
| `imports.go`           | 导入解析逻辑                             |
| `dataflow.go`          | 数据流遍历入口                            |
| `dataflow_expr.go`     | 表达式级数据流处理                          |
| `dataflow_handlers.go` | 数据流处理回调                            |
| `dataflow_utils.go`    | 数据流工具函数                            |
| `writes.go`            | 写入边发射                              |
| `reads.go`             | 读取边发射                              |
| `fields.go`            | 字段处理                               |
| `jsx.go`               | JSX render 边发射                     |
| `function_shape.go`    | 函数签名结构化                            |
| `type_env.go`          | 类型环境构建                             |
| `helpers.go`           | 辅助函数                               |
| `tonode_helpers.go`    | ToNode 辅助函数                        |
| `queries.go`           | tree-sitter 查询定义                   |
