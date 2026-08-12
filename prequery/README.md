# `parser/prequery` 预编译查询工具

## 概述

`prequery` 封装 Tree-sitter 的语法树解析、查询预编译和查询结果遍历，用于语言提取器的高频匹配路径。它通过复用解析器和查询游标降低大量文件解析时的分配与 cgo 调用开销。

## 主要 API

- `ParseFile`：使用指定语言解析源代码并返回语法树。
- `PreparedQuery`：保存可复用的预编译查询对象。
- `NewPreparedQuery`：编译查询并返回错误；`MustPreparedQuery` 适合编译期固定的查询。
- `EachMatch`：遍历查询结果并为每个捕获结果调用回调。
- `NodeText`：从源代码中提取语法节点对应的文本。

## 使用注意

预编译查询可以在多个 goroutine 间复用。`EachMatch` 回调中的捕获结果来自复用内存，只能在当前回调中同步使用；需要延迟处理时必须先复制所需数据。

解析成功后应按 Tree-sitter 的生命周期规则关闭语法树。解析失败的底层解析器不会重新放回池中，以避免复用已取消平衡状态的原生对象。

## 测试

```bash
go test ./prequery
```
