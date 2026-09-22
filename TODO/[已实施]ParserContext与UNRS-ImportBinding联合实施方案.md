# ParserContext 与 UNRS/ImportBinding 联合实施方案

## 一、目的

本文档统一安排以下两份方案的实施顺序和跨模块边界：

- `parser/TODO/ParserContext上下文应用收敛方案.md`
- `codeindex/TODO/UNRS与ImportBinding优化实施方案.md`

两项工作都会修改 `ToNode`、`EdgeSpec`、Edge 身份、语言解析器和下游图消费逻辑，不能作为互不相关的大型重构同时推进。本方案以依赖关系拆分阶段，并要求每个阶段形成可编译、可测试、可回退的检查点。

项目处于开发阶段：不保留旧构造 API、旧字段双写、旧 SQLite schema 或数据迁移兼容。

## 二、实施基线

开始前必须先合并并验证 `refactor/edge-emitter`：

1. Tree-sitter 解析器统一复用已有 `*NodeEmitter`；
2. Node 和 Edge 只通过 `Node(NodeSpec)`、`Edge(EdgeSpec)` 构造；
3. `PrepareNode`、`PrepareEdge`、`MakeEdge`、`MakeEdgeWithMeta` 已删除；
4. 已知 `Meta`、`Vias`、`SourceFile`、Alias、Origin 和解析字段在 Spec 中提供；
5. UNRS target 统一由 `ToNode.ToNodeID()` 生成；
6. 仅动态推导阶段允许对已构造 Edge 做必要后处理；
7. parser、semantic、codeindex、mgsast 基线测试全部通过。

如果上述条件未满足，不开始本方案。

## 三、最终架构决策

### 3.1 ParserContext

- `basetypes` 是 ParserContext 字段映射的唯一所有者；
- 保留 Node、ToNode、Edge 三个类型安全的 Context 函数；
- `NodeEmitterConfig` 在 emitter 创建时接收 Context；
- emitter 保存 Context 的深拷贝私有快照，不暴露可写 Context；
- `ApplyParserContextToToNode` 负责 target 结构化身份；
- `ApplyParserContextToEdge` 只负责 Edge workspace/module Meta；
- Edge Context 不解析、补充或重新编码 `Edge.To`；
- Direct Parser 必须先应用 ToNode Context，再生成 target ID。

### 3.2 Node 生命周期

自动生成 Node ID 时采用唯一顺序：

```text
应用 emitter 默认值
→ 写入 NodeSpec
→ 提升临时分类
→ 应用 ParserContext
→ 生成最终 QualName
→ 生成 Node.ID
```

`QualName` 参与 `InitNodeID()`，生成 ID 后不得修改身份字段。

`NodeSpec.ID` 表示调用方已生成的权威 canonical identity，不由 emitter 重算。所有生产调用点必须审计；可解析的显式 ID 必须通过测试证明与最终 Node 身份一致，但不改变 `Node()` 返回签名。

### 3.3 Edge 生命周期

```text
补充 ToNode 默认 Language
→ 对 ToNode 应用 ParserContext
→ 首次生成 canonical target ID
→ 一次写入 EdgeSpec 全部已知字段
→ 填充默认 Origin/ResolutionState/ResolverReason
→ 应用只写 Meta 的 Edge Context
→ 清理 parser 临时分类 Meta
```

不得依赖 Edge 构造后的 Context 修正 target。

### 3.4 参数位置

统一使用 `MetaArgIndex`，删除 `MetaArgPosition`、双写和同步逻辑。

该变更必须作为 parser、codeindex 及实际受影响消费端的原子修改，不能先删除同步逻辑再迁移消费者。

### 3.5 UNRS

- UNRS 是未解析引用实例，只能作为未解析 Edge 的 `To`；
- UNRS 不持久化为 Node，不作为普通关系的 `From`；
- source-derived UNRS 保留 `FilePath/StartLine/StartCol`；
- synthetic UNRS 可以无位置，但必须有 Origin、ResolverReason 或 ResolutionEvidence；
- 每个引用实例保留独立位置，不用 SymbolKey 取代 `Edge.To`。

### 3.6 ImportBinding

字段唯一语义：

| 字段 | 语义 |
|---|---|
| `LocalName` | 当前文件/作用域中的本地绑定名或 alias |
| `ImportPath` | 规范化模块或包路径 |
| `ImportedName` | named/default import 显式导入符号 |
| `DeclaredPackageName` | 模块实际声明的包名 |
| `BindingKind` | package/named/default/dot/side-effect 等类型 |
| `StartLine/StartCol` | import 声明位置 |

Indexer 不得使用 `ImportedName` 代填 `DeclaredPackageName`，也不得从 Edge 反推 ImportBinding。

普通调用目标只从 `ToNode.Name/Method` 获取。普通调用不得读写 `MetaImportedName`；import/re-export 和动态候选必须按 Edge 类型单独审计，不得机械删除。

### 3.7 Edge occurrence 与 SymbolKey

- 给 `Edge`、`EdgeSpec`、存储和输出增加 `SourceCol`；
- `EdgeKey` 和 Edge hash 包含 `SourceCol`；
- 同一行、不同列的相同调用必须保留为不同 occurrence；
- `UnresolvedSymbolKey(ToNode)` 不包含文件和位置，只用于缓存、聚合、统计和 LLM 批处理；
- SymbolKey 缓存命中后仍需验证 import、scope、receiver 和 arity 约束。

## 四、模块职责

### 4.1 parser

- 实现 Context 深拷贝和唯一字段映射；
- 引入 `NodeEmitterConfig`，删除构造后 `em.Context = pc`；
- 删除语言包直接调用 `ApplyParserContextToXxx`；
- 修正自动 Node ID 与 QualName 顺序；
- 原子迁移 `MetaArgIndex`；
- 增加 `Edge.SourceCol/EdgeSpec.SourceCol`；
- 完善 `ImportBindingFact.DeclaredPackageName`；
- 清理普通调用 `MetaImportedName`；
- 保证 UNRS 位置、PkgName、Name/Method 和 ScopeID 语义正确；
- 实现 `UnresolvedSymbolKey`。

### 4.2 codeindex

- 正确映射和独立持久化 ImportBindingFact；
- 删除 `DeclaredPackageName: ImportedName` 的错误代填；
- SQLite Edge schema、查询、快照和索引加入 `SourceCol`；
- MemoryStore/SQLiteStore 使用包含列号的 EdgeKey；
- resolver/calltarget 只从 ToNode 读取目标名称；
- `applyImportBinding` 只负责 LocalName 到 ImportPath 的绑定；
- 删除普通调用对 `MetaImportedName` 的读写和 fallback；
- 唯一候选且满足结构化约束时才把 UNRS retarget 为 NODE；
- 多候选和无候选保留 UNRS，并记录证据和原因；
- 引入严格 SymbolKey 内存缓存，但不把它作为唯一绑定依据。

### 4.3 semantic

- 检查 Edge clone、enrich、替换和重索引是否保留 SourceCol；
- 更新 EdgeKey 比较、排序、去重和 snapshot；
- 不将 UNRS 物化为 Node 或作为普通 Edge.From；
- 如无 ImportBinding 生产逻辑，只做消费端适配和回归测试。

### 4.4 mgsast

- GraphEdge、SQLite、快照、遍历和输出贯通 SourceCol；
- 更新路径 key、排序和去重；
- UNRS 判断使用 canonical target 语义；
- 验证 Memory Graph 与 SQLite Graph 一致。

### 4.5 Direct Parser

- MyBatis 等 Direct Parser 不依赖 Tree-sitter emitter；
- extraction state 保存 Context，并复用 basetypes 类型安全函数；
- 先处理 ToNode，再生成 target ID；
- 不复制 Context 映射、ID 编码或 Edge 规范化规则。

## 五、实施阶段

### Phase 0：合并并固定基线

1. 合并 `refactor/edge-emitter`；
2. 检查工作树和子模块指针；
3. 运行四模块完整测试；
4. 提交独立基线检查点。

### Phase 1：固定 ParserContext 行为契约

只增加或修正测试，不先改变生产行为：

1. Node、ToNode、Edge 只填空值且不覆盖显式值；
2. Node workspace identity 不重复进入 Meta；
3. Edge workspace/module Meta 完整；
4. ToNode 在序列化前获得 ScopeID；
5. Edge Context 最终不得修改 target；
6. Context 快照不受原始对象后续修改影响；
7. 自动 ID 包含最终 QualName；
8. 显式 NodeSpec.ID 符合权威身份契约。

### Phase 2：原子迁移 MetaArgIndex

1. 枚举 parser 和所有下游读写点；
2. parser 只生产 `MetaArgIndex`；
3. codeindex 等消费端只读取 `MetaArgIndex`；
4. 删除 `MetaArgPosition`、双写和兼容测试；
5. 从 `ApplyParserContextToEdge` 删除参数同步；
6. 同一提交内完成编译和相关测试。

### Phase 3：收敛 ParserContext 与 NodeEmitter

1. 引入 `parserContextValues` 和 `CloneParserContext`；
2. `ApplyParserContextToEdge` 改为只写 Meta；
3. 删除 Edge.To 事后重编码；
4. 引入 `NodeEmitterConfig`，保存私有 Context 快照；
5. 一次性迁移生产代码和测试，不保留五参数构造兼容入口；
6. 删除语言包直接 Context 调用；
7. 修正自动 Node ID 的 QualName 顺序；
8. 审计显式 NodeSpec.ID 调用点；
9. 增加静态检查。

### Phase 4：ParserContext 检查点

1. parser 完整测试；
2. semantic、codeindex、mgsast 完整测试；
3. 检查旧入口、可写 Context、重复映射和参数双字段均已清除；
4. 更新 parser 文档和 implementation-notes；
5. 提交可独立回退的检查点。

只有 Phase 4 通过后，才开始 UNRS/ImportBinding 修改。

### Phase 5：共享数据契约

在同一阶段保持四模块始终可编译：

1. parser/basetypes 增加 Edge.SourceCol、EdgeKey.SourceCol 和 hash；
2. EdgeSpec 增加 SourceCol；
3. ImportBindingFact 增加 DeclaredPackageName；
4. 实现 UnresolvedSymbolKey；
5. codeindex、semantic、mgsast 同步完成结构适配；
6. 不保留旧 schema 或字段兼容。

### Phase 6：parser 语义迁移

1. 各语言填充 Edge SourceFile/Line/SourceCol；
2. source-derived UNRS 填充准确引用位置；
3. synthetic UNRS 填充来源和原因；
4. PkgName 使用规范包路径，不保存本地 alias；
5. ImportBindingFact 使用唯一字段语义；
6. 普通调用移除 MetaImportedName；
7. 已知信息在 EdgeSpec 构造时提供；
8. 按 Go、JavaScript/TypeScript、Python、Java、C#、PHP、Ruby、Rust 顺序完成语言回归。

### Phase 7：Indexer、存储和 resolver

1. ImportBinding 独立持久化及重新加载；
2. SQLite 和 MemoryStore 贯通 SourceCol；
3. crash-pool、增量索引和重建路径保留 ImportBindingFacts；
4. resolver 统一 ToNode → ImportBinding → constrained candidates 流程；
5. callfilter 使用显式分类字段，不借用 FilePath 或 MetaImportedName；
6. 多候选/无候选保持 UNRS；
7. 动态调用与普通强解析分离；
8. 删除第二套普通 UNRS resolver 和旧 fallback。

### Phase 8：semantic 与 mgsast 适配

1. 所有 Edge 重写保留 SourceCol；
2. 所有 EdgeKey、排序、路径和去重逻辑包含 occurrence；
3. SQLite/Memory/GraphProvider 输出一致；
4. Web UI、审计流和路径查询正确展示或保留 UNRS。

### Phase 9：最终清理与验收

1. 删除依赖旧 MetaImportedName、MetaArgPosition、旧 UNRS 或旧 schema 的 fixture；
2. 更新四模块 implementation-notes；
3. 更新根级图谱规范和相关解析器文档；
4. 删除旧索引并全量重建；
5. 运行快速及完整 workspace 测试；
6. 再次执行静态检索，确认没有第二套实现。

## 六、提交边界

推荐提交顺序：

1. `test: define parser context lifecycle contracts`
2. `refactor: standardize argument index metadata`
3. `refactor: make parser context application single-path`
4. `test: establish parser context migration checkpoint`
5. `feat: add edge occurrence and import binding contracts`
6. `refactor: emit canonical unresolved import-aware targets`
7. `refactor: unify import-aware call target resolution`
8. `refactor: align semantic and graph consumers`
9. `test: cover unresolved import binding resolution end to end`

约束：

- 公共结构修改必须同时提交所有必要编译适配；
- MetaArgIndex 是独立原子提交；
- ParserContext 检查点与 UNRS/ImportBinding 变更不得混在同一提交；
- 不提交仅用于过渡的旧 API 包装；
- 每个提交都必须通过直接受影响包的测试。

## 七、静态检查

生产代码禁止：

- `PrepareNode`、`PrepareEdge`、`MakeEdge`、`MakeEdgeWithMeta`；
- 临时 `NewNodeEmitter(...).Edge(...)`；
- `em.Context = ...` 或读取可写 Context 字段；
- `parser/languages` 直接调用 `ApplyParserContextToXxx`；
- 手工拼接 `NODE::`、`UNRS::`；
- 普通调用读写 `MetaImportedName`；
- `MetaArgPosition`；
- source-derived Edge 缺失可获得的 SourceFile/Line/SourceCol。

允许 basetypes、tsemitter 内部、明确的 Direct Parser 和基础入口调用类型安全 Context 函数；测试可直接调用以验证契约。

## 八、测试矩阵

### parser

- Context nil、部分值、显式值不覆盖和深拷贝；
- ToNode 首次序列化、UNRS 位置和 synthetic 原因；
- 自动/显式 Node ID；
- 同行同目标不同列 Edge；
- ImportBinding package/named/default/dot/side-effect；
- 普通调用无 MetaImportedName；
- 多语言 import、call、receiver、endpoint 和 dataflow。

### codeindex

- ImportBinding 持久化、重载、增量和 crash-pool；
- SQLite/Memory Edge occurrence 一致；
- 唯一、多候选、无候选解析；
- import path、scope、receiver、arity 约束；
- SymbolKey 缓存命中后的约束复核；
- dynamic call 不被普通 resolver 强绑定。

### semantic 与 mgsast

- Edge 重写和重索引保留 SourceCol；
- EdgeKey、排序、路径、snapshot 和去重一致；
- UNRS 不进入 Node 表；
- Memory Graph 与 SQLite Graph 输出一致。

完整、可复用和跨文件 fixture 放入 `vulndemo`；模块内只保留孤立单元测试常量。

## 九、验证命令

固定缓存：

```powershell
$env:GOCACHE = 'C:\ISEC\Deving\mgcodesec\go-build'
$env:GOMODCACHE = 'C:\ISEC\Deving\mgcodesec\gomod'
go env GOCACHE GOMODCACHE
```

阶段内先运行直接受影响包测试，检查点执行：

```powershell
.\script\go-test-workspace.ps1 -Short -CountOne
.\script\go-test-workspace.ps1 -CountOne
```

快速测试必须说明跳过类别；完整测试是阶段验收标准。

## 十、最终验收标准

1. NodeEmitter 只有 Node/Edge 两个构造入口，Context 在构造时深拷贝并固定；
2. ToNode 在首次生成 target ID 前完成 Context 应用；
3. Edge Context 不重写 target、不处理参数位置；
4. 只存在 MetaArgIndex；
5. 自动 Node ID 包含最终 QualName，显式 ID 满足权威身份契约；
6. 普通调用不读写 MetaImportedName；
7. ImportBindingFact 字段语义唯一，DeclaredPackageName 不由 ImportedName 代填；
8. source-derived UNRS 和 Edge 保留准确文件、行、列；
9. 同行重复调用不会被错误去重；
10. UNRS 不持久化为 Node，也不作为普通 Edge.From；
11. 只有满足 import、scope、receiver、arity 等约束的唯一候选才能 retarget；
12. SymbolKey 不改变图身份，也不单独决定绑定；
13. parser、semantic、codeindex、mgsast 和两种图后端结果一致；
14. 不存在旧 API、旧字段、旧 schema 或第二套解析路径；
15. 静态检查、完整索引重建和四模块完整测试全部通过。
