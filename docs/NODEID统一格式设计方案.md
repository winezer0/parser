# NODE ID 统一格式

> 状态：已实施；核对日期：2026-09-16。实现位于 `basetypes/tonode.go` 和
> `basetypes/tonode_id.go`，本文件只描述当前契约。

## 1. 目标

Node 和边目标统一使用可往返解析的 `NODE` / `UNRS` 编码。解析器不得手工拼接
目标字符串；索引器在写图前负责补齐 scope。

## 2. ToNode 字段

基础编码包含节点状态、类型、名称、文件路径、起始行列；非空扩展字段按当前编码器
顺序写入。扩展字段来自 `ToNode`：

```text
ImportType, PkgName, SystemLayer, RepoPrefix, WorkspaceID, ProjectID,
ScopeID, TypeName, Method, Alias, ArgCount, PosIndex, Language, Ecosys, Version
```

未解析目标可以没有文件位置，但仍保留调用方可提供的包、类型、方法、语言和 scope
证据。解析器输出的 `ID` 可能暂时不带 scope；Indexer 写图前会生成最终 ID。

## 3. 当前 API

```go
id := target.ToNodeID()
target.InitToNodeID()
decoded := basetypes.ToNodeFromID(id)
rescope := basetypes.RescopeToNodeID(id, scopeID)
key := basetypes.UnresolvedSymbolKey(target)
```

- `ToNodeID` 对规范的已解析 ID 原样返回，否则按字段重新编码；
- `InitToNodeID` 写入当前字段对应的规范 ID；
- `ToNodeFromID` 只接受规范编码，旧短格式和畸形值返回空 `ToNode`；
- `RescopeToNodeID` 保留方法、别名、版本等扩展字段并替换 scope；
- `UnresolvedSymbolKey` 删除位置字段，便于按符号聚合 unresolved 目标。

## 4. 编码示例

```text
NODE::[function]::[GetUser]::[main.go]::[12]::[5]::[Language:go]
UNRS::[method]::[ping]::[]::[0]::[0]::[TypeName:User]::[Language:go]
```

带 scope 的目标由同一编码器生成，示意如下：

```text
UNRS::[method]::[run]::[]::[0]::[0]::[WorkspaceID:workspace-a]::[RepoPrefix:repo-a]::[ProjectID:.]::[ScopeID:s_xxx]
```

示例中的 `s_xxx` 仅为占位符；真实值必须来自 `scope.BuildScopeID`，不能自行命名。

## 5. 生成与校验边界

语言提取器应使用 `NodeEmitter.Node`、`NodeEmitter.Edge` 和 `em.ToNodeID`，并通过
`ImportBindingFact` 表达导入。禁止以下做法：

```text
prefix + node.ID
prefix + edge.To
strings.TrimPrefix(id, "UNRS::")
为旧 CALL/FUNC/METH/IMPORT 等格式增加兼容分支
```

Indexer 的 scope 注入流程负责重写本批次节点映射、`Edge.From`、`Edge.To` 和必要
辅助 ID；图存储只接收规范结果。

## 6. 兼容策略与测试

当前不承诺旧 ID 兼容。必须测试：

- NODE 与 UNRS 的编码/解析往返；
- 所有扩展字段保留；
- 规范校验拒绝非规范字符串；
- unresolved key 对位置变化保持稳定；
- scope 重写后 WorkspaceID、RepoPrefix、ProjectID、ScopeID 一致；
- Edge.To、导入绑定和外部目标不会被误写成本地节点。
