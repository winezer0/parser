# C 语言解析器

C 语言代码图解析器，基于 tree-sitter 从 C 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` optional interfaces

## Features

### P0 (Completed)

- 函数定义和函数原型提取
- 结构体、枚举、typedef 类型定义提取
- 函数指针 typedef 提取
- #include 预处理指令导入提取
- #define 宏定义和函数宏提取
- 全局变量和 const 常量提取
- field 表达式采集（延迟处理）
- 调用表达式采集（延迟处理）

### P1 (Completed)

- const 检测：区分 const 和非 const 全局变量

### P2 (Completed)

- 数据流边发射（EdgeValueFlow）
- 调用边解析和发射
- 字段读取/写入边发射
- 类型环境构建（局部变量→类型）

## Files

| File                   | Description                        |
|:-----------------------|:-----------------------------------|
| `handler.go`           | NodeHandler + staged flow 实现 |
| `extractor.go`         | Pipeline 转发器（Extractor 接口）         |
| `nodes.go`             | 节点发射逻辑                             |
| `dataflow.go`          | 数据流遍历入口                            |
| `dataflow_expr.go`     | 表达式级数据流处理                          |
| `dataflow_handlers.go` | 数据流处理回调                            |
| `writes.go`            | 写入边发射                              |
| `reads.go`             | 读取边发射                              |
| `fields.go`            | 结构体字段遍历                            |
| `function_shape.go`    | 函数签名结构化                            |
| `type_env.go`          | 类型环境构建                             |
| `types.go`             | 类型定义                               |
| `tonode_helpers.go`    | ToNode 辅助函数                        |
| `helpers.go`           | 辅助函数                               |
| `queries.go`           | tree-sitter 查询定义                   |
