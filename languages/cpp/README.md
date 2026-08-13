# C++ 语言解析器

C++ 语言代码图解析器，基于 tree-sitter 从 C++ 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` + `FrameworkProcessor` optional interfaces

## Features

### P0 (Completed)

- 命名空间定义提取
- 类、结构体、枚举类型定义提取
- 函数定义、类方法定义（内联和类外）
- 成员函数、限定名函数提取
- operator 运算符重载提取
- #include 预处理指令导入提取
- #define 宏定义和函数宏提取
- 成员调用、限定名调用、普通调用、new 表达式采集

### P2 (Completed)

- 数据流边发射
- 延迟调用边解析和发射
- 字段读取/写入边发射
- 命名空间映射和类型环境构建

### Framework

- Qt 信号/槽框架边检测

## Files

| File                   | Description                                             |
|:-----------------------|:--------------------------------------------------------|
| `handler.go`           | NodeHandler + staged flow + FrameworkProcessor 实现 |
| `extractor.go`         | Pipeline 转发器（Extractor 接口）                              |
| `nodes.go`             | 节点发射逻辑                                                  |
| `calls.go`             | 调用边发射                                                   |
| `dataflow.go`          | 数据流遍历入口                                                 |
| `dataflow_expr.go`     | 表达式级数据流处理                                               |
| `dataflow_handlers.go` | 数据流处理回调                                                 |
| `writes.go`            | 写入边发射                                                   |
| `reads.go`             | 读取边发射                                                   |
| `fields.go`            | 字段处理                                                    |
| `function_shape.go`    | 函数签名结构化                                                 |
| `namespace.go`         | 命名空间处理                                                  |
| `generic_params.go`    | 泛型参数处理                                                  |
| `type_env.go`          | 类型环境构建                                                  |
| `framework.go`         | 框架语义边发射                                                 |
| `tonode_helpers.go`    | ToNode 辅助函数                                             |
| `helpers.go`           | 辅助函数                                                    |
| `queries.go`           | tree-sitter 查询定义                                        |
