# C# 语言解析器

C# 语言代码图解析器，基于 tree-sitter 从 C# 源文件中提取语义图节点和边。

词法绑定目前处于 C1 结构整理阶段，尚未启用权威词法快照。根包负责编排；`framework` 负责框架事实，`declarations` 负责声明可见性与闭包节点，`syntax` 提供语法遍历。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `FrameworkProcessor` optional interfaces

## Features

### P0 (Completed)

- 命名空间定义提取
- 类、接口、结构体、记录、枚举类型定义提取
- 方法、构造函数、字段、属性提取
- 事件声明、indexer 声明提取
- using 导入指令提取
- 调用表达式采集（member / 普通调用）
- 局部变量类型推断

### P1 (Completed)

- .NET System/Microsoft 命名空间识别
- C# 9 record 类型声明支持

### P2 (Completed)

- 数据流边发射
- 调用边解析和发射（成员调用 via 类型索引）
- 字段读取/写入边发射
- 事件/indexer 边发射
- 类型环境构建

### Framework

- ASP.NET 框架边检测（AspNetEdges）
- EFCore ORM 边检测

## Files

| File                   | Description                                             |
|:-----------------------|:--------------------------------------------------------|
| `handler.go`           | NodeHandler + staged flow + FrameworkProcessor 实现 |
| `extractor.go`         | Pipeline 转发器（Extractor 接口）                              |
| `nodes.go`             | 节点发射逻辑                                                  |
| `imports.go`           | 导入解析逻辑                                                  |
| `dataflow.go`          | 数据流遍历入口                                                 |
| `dataflow_expr.go`     | 表达式级数据流处理                                               |
| `dataflow_handlers.go` | 数据流处理回调                                                 |
| `writes.go`            | 写入边发射                                                   |
| `reads.go`             | 读取边发射                                                   |
| `events.go`            | 事件边发射                                                   |
| `function_shape.go`    | 函数签名结构化                                                 |
| `helpers.go`           | 辅助函数                                                    |
| `aspnet.go`            | ASP.NET 框架边检测                                           |
| `efcore.go`            | EFCore 框架边检测                                            |
| `tonode_helpers.go`    | ToNode 辅助函数                                             |
| `queries.go`           | tree-sitter 查询定义                                        |
