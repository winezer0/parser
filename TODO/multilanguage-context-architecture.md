# 多语言 Parser Context 与 Graph Scope 实施方案

> 最终实施基线（2026-08-17）：本方案保留扁平 Graph 模型，不新增公开 `SourceFacts` 或通用项目对象树。`ParserContext` 中的 scope 是解析提示，indexer 是最终持久化 scope 的唯一权威；`ProjectIndex` 和 codeindex 内部模块索引提供统一的项目/模块查询。

实施顺序固定为：`ProjectID` 基线 → 项目模块索引 → parser/indexer scope 收敛 → fallback 清理 → ImportBinding/resolver → 索引重建与多语言验收。除非对应阶段测试通过，不跨阶段删除兼容逻辑。

## 1. 最终决策

本方案采用参考实现验证过的扁平模型：

```text
统一 Graph 模型：Node + Edge + WorkspaceID + RepoPrefix + ProjectID
语言差异：语言适配器 + Node/Edge Meta
导入关系：ImportBinding
构建模块：manifest/codeindex 内部上下文
最终身份：indexer 统一注入和校验
```

不实施通用的 `Project -> BuildUnit -> Package -> ImportRef` 对象树，也不一次性扩展 parser 公共 API。多语言语义并不形成固定层级，强行建模会增加字段重复、ID 迁移和跨语言适配成本。

## 2. 字段职责

```text
WorkspaceID   工作空间隔离边界
RepoPrefix    仓库身份
ProjectID     仓库内物理项目 scope
ModuleName    构建模块路径或模块标识
PkgName       现有 package、namespace 或外部目标兼容字段
ImportBinding 导入路径、别名和绑定关系
Meta          语言专用 namespace、class、static 等事实
```

必须保持：

```text
ProjectID  不等于 ModuleName
ModuleName 不等于 PkgName
PkgName    不自动推导 ProjectID 或 WorkspaceID
```

### 2.1 ProjectID

`ProjectID` 表示当前仓库内物理项目根目录的相对路径：

```text
services/order -> services/order
services/api   -> services/api
tools/api      -> tools/api
仓库根项目     -> .
```

使用相对路径可以区分同名目录。它是当前仓库索引中的稳定 scope，不承诺跨目录移动或跨仓库的永久业务身份。

不新增 `ProjectKey`，避免与 `ProjectID` 重复。

### 2.2 ModuleName

`ModuleName` 保留为构建模块路径或模块标识：

- Go：`go.mod` module path
- npm：`package.json.name`
- Maven/Gradle：module 或 artifact identity
- Cargo：package/crate identity
- Composer：package name
- C/C++、C#：可使用 build target、project 或 assembly identity

没有可靠构建模块概念的语言保持为空。禁止使用 `ProjectID` 作为 `ModuleName` fallback。

`ModuleContext.ModuleName` 只表示构建模块路径或模块标识，不再作为 resolver 的 package hint。语言 extractor 必须自行输出真实 `PkgName`；没有 package 概念的语言保持为空。新的 ProjectModuleIndex 不得因此把 `ProjectID` 写入 `ModuleName`。

### 2.3 PkgName、Namespace 与 ImportPath

不新增通用 `Node.PackageName`、`Node.Namespace` 或 `Node.ImportPath` 字段。原因是现有 parser、resolver、节点 ID 和数据库已经依赖 `PkgName`，且不同语言对 package、namespace 和 import path 的关系并不一致。

规则如下：

- 本地符号继续使用 `PkgName` 表达现有 package/namespace 事实。
- 外部 import path 继续通过现有 `ToNode.PkgName` 兼容表示。
- C++、C#、Java、PHP 等语言的 namespace-specific facts 写入 `Meta`，由对应 resolver 处理。
- 新的导入关系优先使用 `ImportBinding`，不从 `ModuleName` 或 `ProjectID` 猜测 import path。

## 3. 保持现有 ParserContext

不新增公开的 `BuildUnitContext`、`SourceFacts`、`ImportRef` 或额外的 `ProjectContext`。保留现有结构：

```go
type ParserContext struct {
    Workspace *WorkspaceContext
    Module    *ModuleContext
}

type WorkspaceContext struct {
    Root        string
    RepoPrefix  string
    WorkspaceID string
    ProjectID   string
}
```

`ModuleContext` 继续承载 parser 运行所需的：

- `Root`
- `Language`
- `ModuleName`
- `Dependencies`
- `WorkspacePkgs`
- `PathAliases`
- `ImportNames`

`WorkspaceContext` 和 `ModuleContext` 中的 scope/module 信息属于 parser 运行提示，不是最终身份裁决。parser 可以用它生成同一批结果内一致的 Node、ToNode 和 Edge；indexer 必须使用同一个 `ProjectIndex` 再次校验、规范化并重建最终 ID。

不新增公开 `SourceFacts`。文件级事实继续由 `ExtractionResult`、`Node/Edge.Meta` 和 `ImportBinding` 承载；项目/模块级事实由 codeindex 内部的 ProjectModuleIndex 承载。

manifest scanner 可以在 codeindex 内部维护更丰富的构建信息，但不把内部结构扩展为 parser 必须依赖的公共 API。

## 4. 职责边界

```text
projectindex
    扫描项目标记文件并计算 ProjectID

manifest
    解析构建模块、依赖和别名
    为 ParserContext.Module 提供必要提示

parser
    解析 AST，产出 Node、Edge 和现有 Meta
    使用 ParserContext 作为解析提示，不拥有最终 graph scope 裁决权

indexer
    是唯一的最终 graph scope 注入边界
    注入 WorkspaceID、RepoPrefix、ProjectID
    重建 Node.ID、Edge.From、Edge.To 和 ConstValue.NodeID
    校验 scope 一致性

resolver
    消费 ImportBinding 和语言专用 Meta
    按语言规则解析 namespace、package、alias 和外部目标

graph
    持久化规范化后的 Node、Edge 和 ImportBinding
```

`applyIdentityScope` 保留为 indexer 的最终边界校验层。当前实现已采用“以 ProjectIndex 为权威、校验优先、必要时修复并统计不一致”：本地节点和引用使用当前项目 scope，明确的外部目标保留外部 scope；同时统一节点、边和常量事实中的路径分隔符为 `/`。它不是 parser 的业务 fallback，不能在语言覆盖矩阵完成前删除。

当前 `beforeAddBatchScopeCheck` 已使用 `validateScopedBeforeAddBatch` 作为生产默认校验；语言 extractor 必须在进入 indexer 写入边界前携带完整 scope。

## 5. ProjectIndex 实施

修改 `codeindex/precontext/projectindex`：

1. 继续扫描 `go.mod`、`package.json`、`Cargo.toml`、`pom.xml`、`pyproject.toml`、`composer.json` 等项目标记。
2. 将项目 ID 从 `filepath.Base(projectRoot)` 改为仓库相对路径 `RelRoot`。
3. 根项目使用 `.`。
4. 嵌套项目使用最长路径匹配。
5. 保证 `services/api` 与 `tools/api` 产生不同的 `ProjectID`。
6. 无项目标记时不无条件伪造 `.`；是否按单项目处理由明确配置或仓库模式决定。

ParserContext 的生产构建路径必须使用同一个 `ProjectIndex` 结果：

```text
relPath -> ProjectIndex.LookupRelPath -> Workspace.ProjectID
```

indexer 的兼容 scope 修复也必须调用同一索引，不得使用另一套目录推导规则。

codeindex 另维护内部 `ProjectModuleIndex`，按 `ProjectID` 保存项目根、语言、`ModuleName`、依赖和别名。`parserctx.Build` 只接收构造 `ModuleContext` 所需的结果，不暴露该索引类型给 parser 公共 API。嵌套项目必须按项目根分别扫描 manifest，禁止只使用仓库根 manifest 作为所有文件的模块上下文。

## 6. 多语言适配策略

各语言保持现有 extractor 入口，只补充语言专用事实和测试：

| 语言 | ModuleName 来源 | PkgName/Meta 来源 |
| --- | --- | --- |
| Go | `go.mod` module path | package declaration、receiver metadata |
| Java/Kotlin | Maven/Gradle module | package declaration、class metadata |
| JavaScript/TypeScript | `package.json.name`、path aliases | directory package、import binding、namespace metadata |
| Python | project/distribution metadata | import package、module metadata |
| Rust | Cargo package/crate | crate/module path |
| C/C++ | CMake/Bazel target，可为空 | namespace metadata、include binding |
| C# | project/assembly identity | namespace metadata |
| PHP | Composer package | namespace、`use` alias metadata |
| C | build target，可为空 | 无 package 时保持为空 |

语言适配器不得为了填充字段而复制其他层级的值：

```text
ProjectID  不填入 ModuleName
ModuleName 不填入 PkgName
PkgName    不填入 WorkspaceID
```

## 7. ImportBinding 与 Resolver

继续使用现有 `ImportBinding` 作为跨文件导入事实的统一存储，不新增全局 `ImportRef` API。

绑定至少保持以下信息：

```text
RepoPrefix
ProjectID
FilePath
Language
ImportPath
LocalName
ImportedName
DeclaredPackageName
BindingKind
StartLine
StartCol
ResolutionSource
Confidence
```

导入查询隔离使用：

```text
RepoPrefix + ProjectID + FilePath
```

resolver 规则：

1. 优先使用结构化 `ImportBinding`。
2. 旧的 canonical `ToNode.PkgName` 作为兼容输入。
3. namespace-specific resolution 由语言 resolver 分派。
4. 不使用 `ModuleName` 代替项目 scope。
5. 不使用 `PkgName` 推导 `ProjectID` 或 `WorkspaceID`。

参考的语言专用 metadata 示例：

```text
scope_ns
scope_class
scope_parent
scope_static
scope_kind
scope_arg_types
scope_use_aliases
```

## 8. 兼容字段和禁止删除项

在所有消费者迁移完成前保留：

- `Node.PkgName`
- `ToNode.PkgName`
- `ModuleContext.ModuleName`
- `MetaModuleName`
- `applyIdentityScope`
- 现有 `ImportBinding` API

禁止新增以下 fallback：

```text
ModuleName -> PkgName
PkgName    -> ProjectID
PkgName    -> WorkspaceID
ProjectID  -> ModuleName
Contract.PkgName -> ProjectID
```

`Contract.EffectiveProject()` 不得把 `PkgName` 当作项目身份。对于缺失项目 scope 的旧数据，应使用明确的 repo-level fallback，并记录其兼容语义。

## 9. ID 与持久化策略

将 `ProjectID` 从目录 basename 改为相对路径会改变部分节点 ID。实施规则：

1. 不在线原地修改已有节点 ID。
2. 通过索引版本或重建索引完成迁移。
3. 更新 Node/ToNode round-trip 测试。
4. 更新 SQLite 唯一索引、ImportBinding 和重复索引测试。
5. 旧 `PkgName` ID 仅作为输入兼容，不作为新输出规范。
6. `ModuleName` 和 import path 默认不加入本地节点 ID，避免构建元数据变化造成符号身份漂移。

## 10. 分阶段实施

### Phase 1: ProjectID 基线（已完成）

- 固定字段语义并更新 implementation notes。
- ProjectIndex 使用仓库相对路径作为 ProjectID。
- 增加根项目、嵌套项目和同名项目测试。
- 验证 codeindex 生产路径传入 ParserContext。

### Phase 2: ParserContext 与注入边界（已完成）

- 保持现有 ParserContext 公共 API。
- 清理 ProjectID、ModuleName、PkgName 之间的错误 fallback。
- 统一 parserctx builder 和 indexer 使用 ProjectIndex。
- `applyIdentityScope` 已改为校验优先，并在 indexer 写入前执行严格校验。

### Phase 3: ImportBinding 与语言 metadata（基础能力已完成，矩阵持续补齐）

- 统一 ImportBinding 的 ProjectID 隔离。
- 为 Go、JavaScript/TypeScript、Python 补充 alias、named import 和相对路径测试。
- Java/Kotlin、Rust、C/C++、C#、PHP 的完整 namespace-specific resolver 矩阵仍按语言能力逐步补齐；本轮已覆盖 Java、PHP、Rust 的 ImportBinding 端到端场景，以及 Java/Kotlin、PHP、Gradle/Composer 的模块上下文识别。
- 保持语言专用字段在 Meta 中，不扩展通用 Node API。

### Phase 4: 持久化与清理（核心能力已完成，验收收敛中）

- 已增加上下文契约标记；过期索引通过 SQLite 仓库级 Shadow 事务整体替换，解析失败时保留旧图。
- `EvictRepo` 已清理节点、边、ImportBinding、mtime、引用事实、常量和 enrichment sidecar，并保留用户配置 ImportBinding。
- SQLite 旧 schema、重复索引和跨项目查询仍需按数据库版本继续扩展回归样本；当前策略是不做破坏性迁移，使用完整重建。
- 完成全语言 scope 测试、真实项目 fixture 和修复统计后，再评估移除 `applyIdentityScope` 兼容修复逻辑。

## 11. 测试矩阵

必须覆盖：

- 单项目仓库。
- 多项目仓库。
- 嵌套项目和同名项目目录。
- 无项目标记文件。
- 各语言 ModuleName 发现。
- package、namespace 和 module 语义不一致的语言。
- import alias、named import、static import、include 和 `use`。
- 相对路径和绝对路径导入。
- 外部依赖和未解析目标。
- 跨项目契约匹配。
- ImportBinding 隔离。
- Node/ToNode ID 往返。
- Edge 和 ConstValue.NodeID 重写。
- SQLite 重建、迁移和重复索引。

验证顺序：

```text
go test ./parser/...
go test ./codeindex/precontext/...
go test ./codeindex/indexer/...
go test ./codeindex/resolver/...
go test ./codeindex/graph/...
go vet ./...
go test ./...
```

全量测试需要设置足够超时；若超时，必须记录未完成范围，不得表述为全量通过。

### 12.1 本轮实施记录（2026-08-17）

- `precontext/moduleindex` 已覆盖 Go、JavaScript/TypeScript、Rust、Python、Java、Kotlin、PHP、Gradle 模块上下文识别，并统一使用 `/` 进行相对路径查询。
- `parserctx.Build` 使用 `ModuleIndex` 提供模块身份和依赖；文件实际语言仍由 indexer 传入，避免 package.json 将 TypeScript 错判为 JavaScript。
- `codeindex/indexer` 已将上下文契约重建接入 scoped shadow load，不再在解析前直接 `EvictRepo`。
- SQLite 的 scoped shadow 事务现在同时提交图数据、生成的 ImportBinding、file mtime 和 RepoIndexState；非 SQLite 持久化后端必须实现同等 scoped replacement 契约，不能回退为先删除旧图。
- `ExtractorVersions` 已记录上下文契约和各语言 extractor revision；extractor 改变节点身份或 scope 语义时必须递增对应版本。
- 已补充 Ruby `Gemfile` 与 Elixir `mix.exs` 的模块名和依赖扫描。
- `ScopeRepairStats` 已按节点、边、目标和路径分类统计，作为未来删除 `applyIdentityScope` 的量化依据。
- 回归测试覆盖 sidecar 清理、Shadow abort 保留旧图、语言模块矩阵、TS 文件语言和 Windows 路径分隔符。

## 12. 验收标准

- `ProjectID` 只表示物理项目相对路径。
- parser 公共 API 没有不必要的通用多语言对象树。
- `ModuleName`、`PkgName` 和 `ProjectID` 不互相伪造。
- ImportBinding 是跨文件导入关系的统一存储边界。
- namespace-specific facts 由语言 metadata 和 resolver 表达。
- parser 不猜测最终 graph scope。
- indexer 是唯一的最终 scope 注入边界。
- resolver 不依赖 `PkgName` 猜测新的 import path。
- 所有语言缺少某个概念时可以安全返回空值。
- 旧字段仅保留明确的兼容用途。
- 新增行为具备 parser、codeindex、resolver 和持久化测试覆盖。
