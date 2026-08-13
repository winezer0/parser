# Java 语言解析器

Java 语言代码图解析器，基于 tree-sitter 从 Java 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` + `FrameworkProcessor` optional interfaces

## Features

### P0 (Completed)

- 类、接口、枚举、匿名类定义提取
- 方法、构造函数、字段、枚举成员提取
- import 导入语句解析
- 成员调用、普通调用表达式采集
- 字段访问表达式采集
- 局部变量和字段类型推断
- ExtractJavaFabricManagers (Java Fabric 组件)

### P1 (Completed)

- 可见性分析：public/private/protected/package
- 文档提取：Java 文档注释
- 接口方法列表收集

### P2 (Completed)

- 数据流边发射
- 调用边解析和发射
- 字段访问边发射
- 值引用候选和函数值引用候选扫描
- Temporal 工作流信号/查询/启动调用解析

### Framework

- Temporal invoker 边检测

## Files

| File                   | Description                                             |
|:-----------------------|:--------------------------------------------------------|
| `handler.go`           | NodeHandler + staged flow + FrameworkProcessor 实现 |
| `extractor.go`         | Pipeline 转发器（Extractor 接口）                              |
| `nodes.go`             | 节点发射逻辑                                                  |
| `edges.go`             | 边发射逻辑                                                   |
| `dataflow.go`          | 数据流遍历入口                                                 |
| `dataflow_expr.go`     | 表达式级数据流处理                                               |
| `dataflow_handlers.go` | 数据流处理回调                                                 |
| `fields.go`            | 字段/局部变量处理                                               |
| `implements.go`        | implements 边处理                                          |
| `function_shape.go`    | 函数签名结构化                                                 |
| `flat_methods.go`      | 扁平方法处理                                                  |
| `helpers.go`           | 辅助函数                                                    |
| `temporal.go`          | Temporal 工作流边                                           |
| `orm.go`               | ORM 框架边                                                 |
| `spring_config.go`     | Spring 配置检测                                             |
| `react_native.go`      | React Native 模块                                         |
| `types.go`             | 类型定义                                                    |
| `tonode_helpers.go`    | ToNode 辅助函数                                             |
| `queries.go`           | tree-sitter 查询定义                                        |
