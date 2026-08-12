# `parser/tsemitter` Tree-sitter 节点发射器

## 概述

`tsemitter` 为语言提取器提供统一的节点和边构造辅助工具。它依赖 Tree-sitter AST，但将具体的对象构造、文件上下文补充和元数据处理集中封装，减少各语言解析器之间的重复代码。

## 核心组件

- `NodeEmitter`：持有当前文件、语言和解析上下文，负责构造解析结果。
- `NodeSpec`：描述待生成节点的结构化输入。
- `EdgeSpec`：描述待生成边的来源、目标和关系类型。
- `Node`、`Edge`：构造对象并应用默认字段，但不隐式追加到结果集合。
- `PrepareNode`、`PrepareEdge`：为已有对象补充文件、语言、上下文和来源元数据。
- 导入上下文辅助：规范化导入路径并推断导入来源。

## 设计约定

节点和边应通过结构化的 `NodeSpec`、`EdgeSpec` 或 `basetypes.ToNode` 构造，避免在语言解析器中直接拼接目标字符串。构造完成后由提取器决定何时追加到 `ExtractionResult`。

## 测试

```bash
go test ./tsemitter
```
