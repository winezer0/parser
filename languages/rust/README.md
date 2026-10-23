# Rust 语言解析器

Rust 语言代码图解析器，基于 tree-sitter 从 Rust 源文件中提取语义图节点和边。

## 词法绑定

`lexical.Build(root, source)` 仅产生共享词法事实；入口通过共享 `Prepare` 建立唯一查询索引。根包依赖 `lexical`，后者只依赖共享事实与语法接口，不依赖图谱消费者。调用、接收者、路径、局部值流和闭包捕获先查询该索引，再按精确声明 token 投影语法或图节点，不维护按名字选择声明的类型环境或别名表。

值使用默认名字空间，类型和宏分别使用显式名字空间。支持 item 全域可见、顺序 let 遮蔽、参数、模块隔离、嵌套函数 item 环境、闭包延迟执行、直接 if let/while let、for 迭代源与模式作用域、match guard、use 别名、self/Self。方法调用的参数形状包含 self，显式实参位置相应跳过 self 槽位。调用结果和实参保留精确调用点及可调用所有者。

无法证明时保留 unknown：glob 导入、宏卫生与文本作用域、let chain、or-pattern、无法判定为常量或构造器的模式、无具体类型的泛型和类型别名。宏语句可能引入声明时，其所在环境保守未知。trait/associated 派发仍由语义层处理；同名源类型或字段存在歧义时不选择任一候选。

## Architecture

- Implements `basetypes.NodeHandler` interface
- Driven by `basetypes.ExtractPipeline` (implements `basetypes.Extractor`)
- Implements `StructuralProcessor` + `BaseValueFlowProcessor` + `FullValueFlowProcessor` + `FrameworkProcessor` optional interfaces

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
