# Implementation Notes

本文件记录实现过程中规范未明确说明而必须做出的决策、需修改的内容、权衡取舍以及其他需要了解的信息。

---

## 迁移记录 #001：文件节点统一使用 canonical Node ID

**决策日期**：2026-07-18  
**状态**：已实施，待测试验证  
**影响模块**：`pipeline/handler.go`、`forest/extractor.go`、`direct/mybatis/extractor.go`

### 背景

三个文件节点入口曾直接把 `filePath` 写入 `Node.ID`。裸路径不是由 `ToNode` 编码的 canonical ID，导致文件节点与函数、类型、边目标处于不同的 ID 命名空间。

### 决策

1. 三个入口均在构造 `KindFile` 节点后调用既有的 `Node.InitID()`。
2. `Node.InitID()` 内部使用 `ToNode.InitID()` 生成 ID，因此文件节点也统一经 `ToNode` 生成 canonical 字符串。
3. 不新增任何 `ToNode`、`Node` 或 Node ID 字段。
4. 不保留裸 `filePath` ID 的兼容分支；已有索引数据需要由上游 indexer 重建。
5. `WorkspaceID`、`ProjectID` 由 indexer 在 parser 之后添加，继续作为索引作用域元数据，不进入 parser 阶段 canonical ID。

### 取舍

- 选择 `Node.InitID()` 而非在三个入口重复构造 `ToNode`，以复用现有统一编码规则并避免字段顺序漂移。
- 本次不处理跨文件 unresolved resolver、图持久化或边回写；当前仓内没有对应的全局实现，不能在 parser 内猜测上游索引协议。

### 验证要求

- 文件节点 ID 必须具有 canonical `NODE::` 前缀，且不等于原始 `filePath`。
- 由文件节点发出的边必须使用该 canonical ID 作为 `From`。
- 所有相关测试使用硬编码源码和完整 ID 字符串断言。
