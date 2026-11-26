# 多语言统一导入信息与 CodeUnit 实施方案

## 1. 背景与结论

当前导入链路已经形成以下主流程：

```text
语言 Parser
→ ImportBindingFact
→ CodeIndex Indexer
→ graph_store.ImportBinding
→ import_bindings
→ ResolverContext.importAliasesByFile
→ 调用与类型目标解析
→ mgsast/WebUI 查询展示
```

现有模型可以表达大多数“局部名称绑定到导入路径”的场景，但仍混用了以下概念：

- 源代码中的原始导入路径；
- 语言逻辑上的包、模块、命名空间、crate 或头文件；
- 物理目录和目标文件；
- Resolver 产生的目标与解析状态。

包名、逻辑路径和物理目录不能互相替代。例如 Go 的导入路径、目录和 `package` 声明名可以不同；C/C++ 甚至没有统一的包概念。

最终采用语言无关的 `CodeUnit` 身份模型。第一阶段不新增 `code_units` 数据表，而是在现有 Parser、Node、ImportBinding 和 ResolverContext 上建立统一契约与运行时索引。旧数据库、旧字段语义和旧回退逻辑不保留兼容层，升级后要求完整重建索引。

## 2. 目标

1. 准确回答每个文件导入了哪些包、模块或代码单元。
2. 支持普通导入、别名、默认导入、命名导入、通配符、纯副作用导入、动态导入、re-export 和 include。
3. 正确区分逻辑包身份、声明包名、导入路径、物理目录和目标文件。
4. Resolver 能精确处理导入符号、本包跨文件函数、类型和 receiver 方法。
5. 所有匹配必须携带完整项目作用域，禁止按 basename、相似包名或目录相似度确定目标。
6. 唯一候选才能升级为 resolved；多候选必须保留 ambiguous 和候选证据。
7. mgsast 只消费 CodeIndex 查询契约，不重复实现路径解析、SQLite 查询或图遍历。

## 3. 非目标

- 不实现旧数据库迁移。
- 不保留旧版 ImportBinding 推断兼容入口。
- 不保证变量驱动的运行时动态导入能够静态解析。
- 不把 C/C++ include 强行解释为传统包。
- 不在 Parser 中读取依赖清单、扫描文件系统或选择 Resolver 候选。
- 第一阶段不新增独立 `code_units`、`package_files` 或候选关系表。

## 4. 统一概念

### 4.1 CodeUnit

`CodeUnit` 表示一种语言中可承载和解析符号的逻辑单元：

| 语言 | CodeUnit 含义 |
|---|---|
| Go | module 下的 package directory |
| Java/Kotlin | package |
| Python | module 或 package |
| JavaScript/TypeScript | resolved module 或 package subpath |
| Rust | crate module |
| C/C++ | resolved header unit |
| C# | project/assembly 下的 namespace |
| PHP | Composer 映射下的 namespace unit |

统一结构：

```go
type CodeUnitIdentity struct {
    UnitID       string
    UnitKind     string
    Language     string
    Ecosystem    string
    ModuleID     string
    LogicalPath  string
    DisplayName  string
    PhysicalDir  string
    WorkspaceID  string
    RepoPrefix   string
    ProjectID    string
    ScopeID      string
    ModuleClass  ModuleClass
}
```

字段约束：

- `UnitID` 是 Resolver 使用的稳定逻辑身份，不是展示名称。
- `LogicalPath` 是语言适配器规范化后的包或模块路径。
- `DisplayName` 是包名、命名空间、crate 名或头文件显示名。
- `PhysicalDir` 是仓库相对目录，可为空，只作为定位证据。
- `UnitID` 必须包含语言和完整项目作用域，禁止跨语言或跨项目碰撞。

推荐身份材料：

```text
ScopeID + ProjectID + Language + UnitKind + ModuleID + LogicalPath
```

### 4.2 ImportPath、PackageName 与 PhysicalDir

三个字段必须保持正交：

```text
ImportPath   = 源代码导入目标的规范化表达
PackageName  = 语言声明或展示名称
PhysicalDir  = 实际目录，可为空
```

任何 Resolver 规则都不得仅根据 `PackageName == 目录末段` 判定目标。

## 5. 最终 ImportBinding 契约

### 5.1 记录粒度

一条记录表示一个导入绑定；没有局部绑定的导入语句也必须产生一条记录。

```text
import "pkg"                 → side_effect/package 记录
from pkg import A, B         → 两条 named 记录
import pkg as p              → 一条 package 记录
import * as ns               → 一条 namespace 记录
from pkg import *            → 一条 wildcard 记录
import(expr)                 → 一条 dynamic 记录
export { A as B } from "pkg" → 一条 re_export 记录
#include <vector>            → 一条 include 记录
```

### 5.2 字段

```go
type ImportBindingFact struct {
    RawImportPath       string
    ImportPath          string
    LocalName           string
    ImportedName        string
    ExportedName        string
    DeclaredPackageName string
    UnitHint            CodeUnitHint
    StartLine           int
    StartCol            int
    BindingOrdinal      int
    BindingKind         string
    ResolutionSource    string
    Origin              string
    ModuleClass         ModuleClass
    ResolutionState     ResolutionState
}
```

Indexer 持久化后的 `graph_store.ImportBinding` 在上述字段基础上增加：

```text
WorkspaceID
RepoPrefix
ProjectID
ScopeID
FilePath
Language
TargetUnitID
```

SQLite `import_bindings` 最终字段：

```text
workspace_id
scope_id
repo_prefix
project_id
file_path
language
raw_import_path
import_path
local_name
imported_name
exported_name
declared_package_name
target_unit_id
start_line
start_col
binding_ordinal
binding_kind
resolution_source
origin
module_class
resolution_state
```

主键保持位置身份：

```text
(scope_id, project_id, file_path, start_line, start_col, binding_ordinal)
```

建议索引：

```text
(scope_id, project_id, file_path, local_name)
(scope_id, project_id, file_path, start_line, start_col)
(scope_id, project_id, target_unit_id)
(scope_id, project_id, import_path)
```

### 5.3 校验规则

- `scope_id`、`project_id`、`file_path`、`language`、`binding_kind` 必填。
- 静态普通导入要求 `import_path` 非空。
- `dynamic` 允许 `import_path` 为空，但必须保留 `raw_import_path` 或原始表达式。
- `package/default/named/namespace/static_member` 要求 `local_name` 非空。
- `side_effect/dynamic/include/wildcard/re_export` 允许 `local_name` 为空。
- `TargetUnitID` 只有唯一解析时才能填写。
- `ResolutionStateAmbiguous` 和 `ResolutionStateUnresolved` 不得携带伪造的确定目标。

## 6. Parser 提取职责

Parser 只负责语法事实，不负责访问依赖清单或解析物理目标。

统一输出：

- 原始导入路径；
- 规范化但仍属于语法层的导入路径；
- 局部名、导入名、导出名；
- BindingKind；
- 精确起始位置；
- 语言可以直接确认的 UnitHint；
- 初始模块分类和事实来源。

禁止行为：

- 从 Import Edge、ToNode 或文本回退反推缺失的 ImportBindingFact；
- 根据目录末段猜测包名；
- 在 Parser 中搜索目标文件；
- 多候选时选择第一个结果。

## 7. 各语言提取规则

### 7.1 Go

- `ImportPath` 保存完整 import path。
- `DeclaredPackageName` 保存 `go/packages` 或上下文确认的目标包声明名。
- `_` 导入输出 `side_effect`，`.` 导入输出 `wildcard`，不得丢弃。
- 当前文件 CodeUnit 由 module path、项目相对包目录和 `package` 声明共同构建。
- `PackageName` 只用于源语言名称绑定，不能定位目录。

### 7.2 Java/Kotlin

- 普通 import 必须拆分 package path 和 imported symbol。
- static member 使用 `static_member`。
- `*` 使用 `wildcard`，不得伪造具体符号。
- CodeUnit 以 package 全限定名为核心，source root/目录只用于物理映射。

### 7.3 Python

- `import a.b as c`：`ImportPath=a.b`，`LocalName=c`。
- `from a.b import C as D`：`ImportPath=a.b`，`ImportedName=C`，`LocalName=D`。
- `from a.b import *` 必须输出 wildcard 记录。
- 相对导入保留层级信息，在 Indexer 根据 module root 和源文件位置规范化。
- `__init__.py`、namespace package 和配置的 source root 由 Indexer/enrich 处理。

### 7.4 JavaScript/TypeScript

- 支持 default、named、namespace、side-effect、require、dynamic 和 re-export。
- 字符串字面量动态导入可解析；表达式动态导入保留 unresolved 事实。
- Indexer 按 package.json、exports/imports、tsconfig paths/baseUrl 和模块解析规则生成 UnitID。
- npm package root、package subpath 和最终模块文件必须区分。

### 7.5 Rust

- crate、self、super 和绝对模块路径分别规范化。
- grouped use 展开为叶子 binding。
- alias、wildcard 和 re-export 保留独立记录。
- CodeUnit 使用 crate ID 与 module path 组合。

### 7.6 C/C++

- `#include` 始终输出 include 记录。
- `RawImportPath` 保留尖括号或引号语义。
- Indexer 根据 compile_commands、include directories 和当前文件目录解析头文件。
- CodeUnit 类型为 header，不设置伪造包名。

### 7.7 C#

- 支持 using、alias、global using、static using。
- CodeUnit 使用项目/assembly 身份和 namespace。
- namespace 与目录不得直接等同。

### 7.8 PHP

- use、group use、function/const use、require/include 均输出事实。
- Composer PSR-4/PSR-0 映射由 Indexer/enrich 解析。
- namespace、Composer package 和物理目录分别保存。

## 8. Indexer 与 Enrich 职责

Indexer 接收 Parser 事实后执行：

1. 校验和稳定排序 ImportBindingFact。
2. 按文件位置分配 `BindingOrdinal`。
3. 加载项目级语言配置和依赖清单。
4. 为当前文件和导入目标生成 CodeUnitIdentity。
5. 将当前文件的 `UnitID/UnitKind` 写入文件节点和所属符号节点。
6. 唯一确认目标 CodeUnit 时填写 `TargetUnitID`。
7. 多候选时保持 ambiguous，并保留候选证据。
8. 原子替换文件所属 ImportBinding。

同一文件中的所有函数、方法、类型和包级变量必须继承文件 CodeUnit。UnitID 不进入第一阶段节点 ID 计算，避免无必要扩大节点身份变更；它作为独立的确定性查询字段和分析契约字段。

## 9. Resolver 结构

### 9.1 ResolverContext 索引

新增：

```go
type ResolverContext struct {
    nodesByUnitAndName map[string]map[string][]*Node
    filesByUnit        map[string][]*Node
    bindingsByFile     map[ImportBindingFileKey][]ImportBinding
    bindingsByLocal    map[ImportBindingFileKey]map[string][]ImportBinding
}
```

索引键必须包含完整作用域：

```text
ScopeID + ProjectID + Language + UnitID
```

### 9.2 导入符号解析

```text
Source scope + Source file + LocalName + ReferencePosition
→ ImportBinding candidates
→ 唯一有效 binding
→ TargetUnitID + ImportedName
→ nodesByUnitAndName
→ 唯一目标节点
```

同名 binding 的处理：

- 查询必须返回候选集合，不得 `LIMIT 1` 静默选首条。
- 有词法位置规则的语言，选择引用位置前最近且作用域有效的 binding。
- 无法证明唯一时返回 ambiguous。
- `user_config` 只能作为显式高优先级证据，不能覆盖互相冲突的结构化事实。

### 9.3 本包函数解析

本包调用不经过 ImportBinding：

```text
Caller.UnitID + Language + SymbolName + SymbolKind + Arity
→ nodesByUnitAndName
→ 唯一函数或方法
```

优先级：

1. 同一函数词法作用域内的局部声明；
2. 同一源文件；
3. 同一 UnitID；
4. 显式 ImportBinding 的 TargetUnitID；
5. 有界候选证据；
6. unresolved。

不得使用 `PkgName`、`RepoPrefix` 或目录相同作为确定解析条件。这些字段只能在缺乏 UnitID 时生成候选证据，第一阶段完成后删除旧确定性回退逻辑。

### 9.4 导入文件函数

保留现有精确目标文件能力：

```text
Import Edge 已唯一解析到 FileID
→ 文件内唯一函数优先
→ 若模块由多个文件组成，再使用 TargetUnitID
```

TargetFileID 和 TargetUnitID 的职责不同：

- TargetFileID：精确模块文件导入；
- TargetUnitID：包或模块包含多个文件时的逻辑范围。

## 10. CodeIndex 查询契约

新增或调整的查询能力：

```go
ListImportBindingsForFile(scope, filePath)
FindImportBindingCandidates(scope, filePath, localName, position)
ListImportedUnitsForFile(scope, filePath)
FindSymbolsInUnit(scope, unitID, symbolQuery)
```

`ListImportedUnitsForFile` 按 `TargetUnitID` 聚合；目标尚未解析时按语言和规范化 `ImportPath` 生成只读分组键，但不得将该分组键当作已解析 UnitID。

mgsast/WebUI 只能调用上述 CodeIndex 契约，不直接执行 SQLite 聚合。

## 11. WebUI 展示

“导入信息”页面保持绑定明细，并增加两级视图：

```text
文件
└── 导入 CodeUnit
    └── ImportBinding 明细
```

文件/CodeUnit 汇总展示：

- 源文件；
- 语言；
- CodeUnit 类型；
- 逻辑路径；
- 包或模块显示名称；
- 物理目录；
- binding 数量；
- resolved/ambiguous/unresolved 数量。

明细继续展示 `import_bindings` 全部字段。包筛选必须由后端 CodeIndex 查询契约处理，不能只把筛选参数传到前端。

## 12. 无兼容升级策略

1. 修改 Parser、Node、ImportBinding 和 SQLite schema。
2. 删除旧的 edge metadata/ToNode 回退提取。
3. 删除 Resolver 中按 `PkgName`、RepoPrefix 或目录直接确认目标的逻辑。
4. 提升 parser/import/resolver/schema/analysis contract 版本。
5. 旧数据库打开时返回明确的“需要重建索引”错误。
6. 不实现 ALTER TABLE、字段双写、旧字段映射或运行时兼容分支。

## 13. 分阶段实施

### 阶段 A：契约与 Parser

- 新增 CodeUnitIdentity/CodeUnitHint。
- 扩展 ImportBindingFact 与校验规则。
- 补齐各语言 package-only、wildcard、dynamic、re-export、include 事实。
- 统一 Java/Kotlin 等语言的 package path 与 imported symbol。
- 更新 parser 文档和 implementation-notes。

### 阶段 B：Indexer 与持久化

- 扩展 Node、graph_store.ImportBinding 和 SQLite schema。
- 实现项目配置驱动的语言 CodeUnit 解析器。
- 写入文件/符号 UnitID 和 ImportBinding.TargetUnitID。
- 原子替换文件事实，提升分析契约版本。

### 阶段 C：Resolver

- 构建 unit/file/binding 索引。
- 导入查询从单条首选改为候选集合与位置判定。
- 本包函数使用 UnitID 查询。
- 删除旧包名、仓库名和目录确定性回退。
- 保留并强化歧义候选证据。

### 阶段 D：mgsast/WebUI

- 增加文件导入 CodeUnit 查询。
- 页面增加文件和 CodeUnit 分组。
- 保留完整 binding 字段详情。
- 实现后端分页、筛选和统计，避免先全量加载再分页。

## 14. 测试矩阵

### 14.1 Parser

每种语言至少覆盖：

- 普通导入；
- 多符号导入；
- alias；
- wildcard；
- side-effect/include；
- re-export（语言支持时）；
- 动态字面量和动态表达式（语言支持时）；
- 包名与目录不同；
- 路径规范化；
- 重复事实与稳定 ordinal。

### 14.2 Indexer

- 一个 CodeUnit 多文件；
- 同名包位于不同项目、scope 和目录；
- 同目录存在不同逻辑包；
- manifest/config 变化触发全量重建保护；
- ImportBinding 原子替换；
- SQLite 与 Memory 结果一致。

### 14.3 Resolver

- 同文件函数；
- 本包跨文件函数；
- 导入文件函数；
- 包含多个文件的导入 CodeUnit；
- 同名函数跨包、跨项目和跨 scope；
- 同名 alias 冲突；
- alias 遮蔽与引用位置；
- receiver 方法和类型导入；
- wildcard 与 re-export；
- dynamic/unresolved 不误解析；
- 多候选返回 ambiguous，不按顺序选择。

### 14.4 WebUI

- 当前项目作用域隔离；
- 文件 → CodeUnit → binding 分组；
- 全字段展示；
- package/unit 筛选；
- 后端分页；
- loading/error/empty/ambiguous 状态。

## 15. 效果分析指标

实施前后使用同一跨语言 fixture 对比：

```text
ImportBinding 覆盖率
TargetUnitID 唯一解析率
本包跨文件函数解析率
导入函数解析率
ambiguous 数量
错误 resolved 数量
每文件 binding 查询次数
Resolver 构建与执行耗时
SQLite 查询次数和总耗时
WebUI 项目导入查询内存占用
```

核心验收目标：

- 所有支持语言的静态导入语句都有 ImportBindingFact。
- side-effect、Go `_/.`、Python wildcard、JS/TS dynamic/re-export 不再丢失。
- 本包跨文件函数不依赖 ImportBinding，能通过 UnitID 唯一解析。
- 包名相同但目录或逻辑单元不同的节点不会误绑定。
- 多候选场景不产生错误 resolved。
- Resolver 单次会话内每个文件的持久化 binding 最多读取一次。
- mgsast 项目导入查询不再全量加载后分页。

## 16. 完成标准

1. Parser、CodeIndex、Resolver、mgsast 的定向和全量测试通过。
2. 新增跨语言 `vulndemo` 或等价完整项目测试。
3. 所有新增导出函数具备英文注释。
4. 所有代码文件保持在 400 行以内，包文件数量符合项目规范。
5. implementation-notes 和解析器规范同步更新。
6. schema 与 analysis contract 版本已提升，旧索引明确拒绝加载。
7. 不存在旧字段双写、旧数据库迁移或旧查询兼容分支。

## 17. 第一阶段实施结果（2026-09-06）

- Parser 已统一输出 `RawImportPath/ImportPath/LocalName/ImportedName/ExportedName/UnitHint/BindingKind`，11 种语言均已适配；JavaScript/TypeScript 同时覆盖动态字面量与动态表达式导入。
- CodeIndex 已生成节点 `UnitID/UnitKind`，并将 `UnitHint` 四字段及 `TargetUnitID` 持久化到 schema v3；旧库直接拒绝，不提供迁移与兼容层。
- Resolver 已按活动项目作用域预加载 ImportBinding 快照，调用点不再查询数据库；本单元和导入单元均按 `UnitID` 唯一解析，多候选保持 unresolved，陈旧 `TargetUnitID` 会被清除。
- mgsast 已按“代码入口”同级菜单提供当前项目导入信息，并展示 ImportBinding 全部字段（含 UnitHint 四字段）。
- 回归结果：Parser 全量测试通过；CodeIndex SQLite 193 项、Resolver 153 项、CodeUnit/跨文件真值 6 项通过；mgsast Go 312 项、前端页面 1 项与生产构建通过。

## 18. 第二阶段实施结果（2026-09-06）

- `UnitID` 纳入 `ModuleID`；目标单元解析改为一次构建精确索引，不再按每条 binding 全量扫描节点，也删除路径后缀猜测。
- `ImportBinding` 增加排序后的 `CandidateUnitIDs`，schema 升至 v4；唯一候选写入 `TargetUnitID`，多候选保留证据并标记 ambiguous。
- Resolver 按调用位置选择最近可见 binding，用户配置保持最高优先级；持久化 binding 与 import edge 证据合并，继续支持目标文件和 re-export 查询。
- mgsast 增加存储层过滤、计数和分页，支持 language、package/import path、target unit 条件；WebUI 按“文件 → CodeUnit → binding”分组并保留全部字段。
- 模块提示只有在索引节点也具有权威模块标识时参与隔离；节点缺少模块元数据时只允许同 scope、project、language family、unit kind、精确逻辑路径的降级匹配，不恢复后缀或目录猜测。

## 19. 完善阶段实施结果（2026-09-06）

- 修正空模块索引边界：具有其他权威 `ModuleID` 的节点不再参与缺失模块元数据时的降级匹配，防止同逻辑路径跨模块误绑定。
- binding 可见性细化到行、列和 ordinal；同位置冲突仍保持 unresolved。
- 新增 `ListImportedUnitsForFile` 与 `FindSymbolsInUnit` 权威查询，统一文件到 CodeUnit 分组和单元内符号检索。
- CodeUnit 语言族规则统一实现内部 resolver 接口；Parser 继续保持单文件事实提取，跨文件关联仅发生在 Indexer/GraphQuery。
- WebUI 对分页结果进行真正的文件与目标 CodeUnit 聚合，同一页内不再因源码位置不连续重复分组。
- `NodeQuery.UnitIDs` 与 SQLite `nodes_by_scope_unit` 将单元内符号查询下推至数据库；schema 升至 v5，旧索引要求重建。
- 项目导入分页直接返回后端权威分组 DTO，前端已删除基于显示字段的第二套分组规则。
- 项目导入信息改为按文件分页，单页包含所选文件的全部匹配 binding，并分别返回文件总数与 binding 总数。
- `unit_id` 查询同时匹配已解析目标和 ambiguous 候选；SQLite schema v6 使用规范化候选关系表及精确索引，前端直接使用后端提供的稳定分组身份和显示字段。
- 导入分页的计数与明细已绑定同一只读快照，UnitID 查询使用目标/候选双索引 UNION；跨 Scope 同路径文件不会合并，候选侧表纳入一致性检查。
- API 明确区分 `hint_*` 与真实目标身份，稳定序列化全部字段和空数组；单页超过 8 MiB 时返回明确错误，前端切换项目时清空旧数据并自动纠正越界页码。
- 候选侧表一致性校验已接入 SQLite 打开流程；分组目标、候选和解析状态不再因零值省略，前端在项目或筛选变化时立即清空旧数据，并处理零结果下的越界页码。
