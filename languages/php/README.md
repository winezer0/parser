# PHP 语言解析器

PHP 语言代码图解析器，基于 tree-sitter 从 PHP 源文件中提取语义图节点和边。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `ReturnsToProcessor` + `FrameworkProcessor` optional interfaces

## Features

### P0 (Completed)

- 命名空间定义提取
- 类、接口、trait、枚举定义提取
- 顶层函数、类属性定义提取
- namespace use 导入、require/include 导入提取
- 函数调用、成员方法调用、静态调用、new 表达式采集
- 属性访问表达式采集

### P1 (Completed)

- 命名空间支持：namespace 声明和 use 导入
- Trait 支持：trait 定义和组合

### P2 (Completed)

- 数据流边发射
- 调用边解析和发射
- 字段读取/写入边发射
- 类型环境构建

### Framework

- Laravel 路由检测

## Files

| File                   | Description                                             |
|:-----------------------|:--------------------------------------------------------|
| `handler.go`           | NodeHandler + staged flow + FrameworkProcessor 实现 |
| `extractor.go`         | Pipeline 转发器（Extractor 接口，含调用捕获函数）                      |
| `nodes.go`             | 节点发射逻辑                                                  |
| `edges.go`             | 边发射逻辑                                                   |
| `imports.go`           | 导入解析逻辑                                                  |
| `dataflow.go`          | 数据流遍历入口                                                 |
| `dataflow_expr.go`     | 表达式级数据流处理                                               |
| `dataflow_handlers.go` | 数据流处理回调                                                 |
| `writes.go`            | 写入边发射                                                   |
| `reads.go`             | 读取边发射                                                   |
| `routes.go`            | Laravel 路由检测                                            |
| `laravel.go`           | Laravel 框架支持                                            |
| `function_shape.go`    | 函数签名结构化                                                 |
| `type_env.go`          | 类型环境构建                                                  |
| `types.go`             | 类型定义                                                    |
| `attributes.go`        | 属性处理                                                    |
| `phpdoc.go`            | PHPDoc 处理                                               |
| `helpers.go`           | 辅助函数                                                    |
| `queries.go`           | tree-sitter 查询定义                                        |
