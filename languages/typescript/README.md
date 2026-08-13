# TypeScript 语言解析器

TypeScript 语言代码图解析器，基于 tree-sitter 从 TS/TSX 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `GrammarRouter` + `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` + `ClosureProcessor` optional interfaces

## Features

### P0 (Completed)

- 函数定义、箭头函数、对象箭头函数提取
- 类、接口、类型别名、枚举定义提取
- 方法、class 属性提取
- import / re-export 导入语句解析
- 调用表达式采集（member / 普通 / new）
- 类型注解变量类型推断
- 顶层变量声明提取

### P1 (Completed)

- TSX 支持：通过 GrammarRouter 自动选择 TS/TSX 语法
- 类型推断：从变量声明中推断类型

### P2 (Completed)

- 数据流边发射
- 调用边解析和发射
- JSX render 边发射
- class 成员遍历
- 注解边发射

### Closure

- 闭包捕获节点发射

## Files

| File                               | Description                                                           |
|:-----------------------------------|:----------------------------------------------------------------------|
| `handler.go`                       | NodeHandler + GrammarRouter + staged flow + ClosureProcessor 实现 |
| `extractor.go`                     | Pipeline 转发器（Extractor 接口）                                            |
| `nodes.go`                         | 节点发射逻辑                                                                |
| `edges.go`                         | 边发射逻辑                                                                 |
| `reexport.go`                      | 重导出处理                                                                 |
| `dataflow.go`                      | 数据流遍历入口                                                               |
| `dataflow_expr.go`                 | 表达式级数据流处理                                                             |
| `dataflow_handlers.go`             | 数据流处理回调                                                               |
| `dataflow_utils.go`                | 数据流工具函数                                                               |
| `jsx.go`                           | JSX render 边发射                                                        |
| `closures.go`                      | 闭包节点发射                                                                |
| `orm.go`                           | ORM 框架边                                                               |
| `nestjs.go` \| `nestjs_helpers.go` | NestJS 框架支持                                                           |
| `function_shape.go`                | 函数签名结构化                                                               |
| `helpers.go`                       | 辅助函数                                                                  |
| `tonode_helpers.go`                | ToNode 辅助函数                                                           |
| `queries.go`                       | tree-sitter 查询定义                                                      |
