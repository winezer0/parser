# `parser/memstore` — 内存图存储

## 概述

`memstore` 提供一个进程内、线程安全的节点和边存储实现。它通过 `MemoryStore` 实现 `Store` 接口，为语义增强、解析后处理和测试场景提供轻量级图数据访问能力，不依赖具体的数据库或 `graph_memory` 包。

## 核心能力

- 使用 `New()` 创建空存储，或使用 `NewMemoryStore(nodes, edges)` 从已有图数据构建存储。
- 支持节点和边的新增、批量写入、查询、删除及边目标变更后的索引重建。
- 维护文件路径、短名称、仓库前缀和限定名索引。
- 同时维护出边和入边索引，支持按节点或边类型遍历。
- 通过 `Snapshot()` 导出当前数据，通过 `Clone()` 创建包含独立节点、边及 `Meta` 映射的深拷贝。
- 使用读写锁保护存储状态；`ResolveMutex()` 提供解析相关边变更的专用互斥锁。

## 使用示例

```go
package example

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/parser/memstore"
)

func useMemoryStore() {
	store := memstore.New()

	node := &basetypes.Node{
		ID:       "func:main",
		Name:     "main",
		FilePath: "cmd/main.go",
	}
	store.AddNode(node)

	fmt.Println(store.GetNode("func:main").Name)
}
```

## 行为约定

- `AddNode` 按节点 ID 覆盖已有节点，并同步更新所有节点索引。
- `AddEdge` 按完整 `EdgeKey`（端点、类型、位置、参数范围、导入别名和结构化关系槽）覆盖重复边；同端点同类型的不同源码位置会分别保留，出边和入边索引指向同一条边。
- `RemoveEdge` 是按 `(From, To, Kind)` 删除全部匹配关系的宽粒度操作；已有具体边对象时应使用 `RemoveEdgesByKeyContext` 精确删除。
- 查询方法返回切片的浅拷贝，节点和边本身仍为共享指针。需要隔离数据时使用 `Clone()`。
- `GetNode`、`GetNodeByQualName` 等单项查询在找不到结果时返回 `nil`；集合查询在没有结果时返回 `nil` 切片。
- 构造函数和批量写入会忽略 `nil` 节点或边。

## 接口关系

`Store` 定义语义增强层所需的最小存储能力。除 `MemoryStore` 外，实现该接口的其他存储后端也可以直接接入依赖 `Store` 的处理流程。

## 文件结构

| 文件 | 职责 |
|------|------|
| `store.go` | `Store` 接口定义 |
| `memory.go` | `MemoryStore` 及节点、边操作 |
| `memory_clone.go` | 快照与深拷贝 |
| `memory_helpers.go` | 索引和切片操作辅助函数 |

## 测试

运行本包测试：

```bash
go test ./parser/memstore
```
