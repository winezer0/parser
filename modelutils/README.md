# modelutils

`modelutils` 提供面向解析图模型的通用操作。该目录以 `basetypes` 中定义的数据结构和契约为基础，集中承载可跨解析器、存储实现和处理阶段复用的模型操作，避免调用方重复实现复制、校验与整理逻辑。

## 包结构

### graphcopy

`graphcopy` 用于创建可独立修改的图模型副本。

- `CloneEdge`：复制边及其参数数量、来源链和元数据，返回与原对象互不影响的副本。
- `CloneMeta`：递归复制图元数据中受支持的映射和切片类型。

该包适用于调用方需要保留原始图数据，同时对副本执行修改的场景。

### edgemutation

`edgemutation` 用于准备和校验原子化的边变更。存储实现按照变更前快照区分 upsert 的新增与更新计数；replacement 始终计为逻辑更新。

- `Prepare`：复制变更内容并完成结构校验，避免调用方后续修改影响待执行变更。
- `Validate`：检查旧边标识、新边结构和重复删除；新身份允许按确定顺序合流。
- `NewEdges`：按变更顺序提取全部替换边和新增边。
- `OldKeys`：按校验顺序提取全部待替换和待删除的边标识。

该包只处理与存储实现无关的变更规则；具体的落库、事务和并发控制由存储层负责。

### callable

`callable` 提供可调用对象身份计算，以及访问边界的读取、归一化和校验。

### dynamicdispatch

`dynamicdispatch` 负责动态调用事实与边元数据之间的转换、动态调用边判断和统计。

### edgededup

`edgededup` 负责提取结果中的边归一化、重复边合并，以及待解析数据流事实的分离。`ExtractionResult` 与其索引所需的基础边标识、合并逻辑仍由 `basetypes` 维护。

### edgevalidation

`edgevalidation` 根据 `basetypes` 定义的语义契约校验边端点、边集合和参数归属关系。

### importclassification

`importclassification` 管理解析期间使用的临时导入分类元数据，并将其提升为节点的类型化字段。

## 依赖边界

依赖方向为：

```text
调用方 -> modelutils -> basetypes
```

- `basetypes` 定义图模型、标识和值对象等基础契约。
- `modelutils` 实现围绕这些契约的可复用操作。
- 语言专属的语法解释、Tree-sitter 节点处理和框架识别仍应保留在 `languages/langutils` 或相应语言包中。

新增子包时应按明确能力命名，并保持对具体解析器和存储实现无依赖。
