# Node 访问边界后续修复与反思方案

## 1. 文档目的

本文档记录 Node 访问边界结构化改造完成后的剩余问题、方案反思和后续实施计划。

本文档不是旧字段兼容方案。项目仍处于开发阶段，旧数据库和旧版访问边界数据均通过重建解决。

## 2. 当前实施情况

当前已完成：

- `Node.AccessBoundaries` 和 `AccessBoundaryState` 成为唯一结构化访问边界字段。
- Parser 语言处理器产生语言声明边界事实和 parser marker，不计算索引身份；`parser/basetypes` 只维护通用合同。
- `codeindex/indexer/language` 只承担需要索引上下文的 Rust 代码单元、crate identity 和 module-root marker 解析，不再重新推导 Parser 声明事实。
- Indexer 负责补全 file、package、module、project 和 crate 身份。
- Graph Store 只负责通用规范化、状态校验和持久化校验。
- Memory、SQLite、Resolver 已使用结构化访问边界。
- Parser、Semantic、Codeindex、Mgsast 的 workspace 编译回归已通过；历史完整测试、静态检查和差异检查曾通过，但当前工作树仍有未提交迁移修改，最终验收需重新执行。

访问边界功能实现已经完成。真实 MSBuild、Gradle 或其他编译工具适配器不再属于目标：核心 Parser、Indexer 和 mgsast 功能代码禁止调用语言编译器或构建工具，构建身份仅做静态配置读取，并在配置缺失或不完整时保守降级。部分历史大包的整体覆盖率仍低于公共规范要求，详见第 14 节；不能表述为整个相关包均已达到 80%。

## 3. 方案反思

### 3.1 正确的设计结论

语言特定逻辑不应放在以下通用层：

- `parser/basetypes`：该包只应定义通用模型、状态和 marker 常量及跨层数据合同。
- `graph/graph_store`：该包不应知道 Rust、C#、Kotlin 等语言语义。
- `common` 或职责不明确的通用工具包：容易形成无法维护的杂物包。

`parser/languages/langutils` 允许承载多语言共用的解析辅助能力、跨语言声明语义统一映射，以及需要集中维护的语言差异规则；它不得依赖 Indexer、Graph Store 或外部编译器。`codeindex/indexer/language` 只承载必须依赖索引上下文的语言身份解析，两者职责不同。

### 3.2 原方案需要修正的地方

原先的统一 `Adapter` 接口职责过宽，容易同时承担代码单元解析、边界解析和构建身份解析。最终实现没有引入该接口层，而是由现有职责包直接提供窄能力：

```text
parser/languages/langutils.MaterializeDeclarationBoundary
indexer/language.ResolveRustCodeUnit / ResolveRustCrateIdentity / ResolveRustAccessRoot
indexer/buildidentity.Provider
```

Indexer 入口通过 `IndexContext` 显式传入 workspace、repository、project、路径和构建身份提供器，保证身份计算一致。

## 4. 目标架构

### 4.1 依赖方向

```text
parser/languages/langutils/callable → basetypes

parser               → callable, basetypes
indexer              → callable, basetypes
graph_store          → callable, basetypes
resolver             → callable, basetypes
indexer/language      → basetypes
indexer/buildidentity → basetypes
```

禁止以下依赖：

- `basetypes → indexer`
- `graph_store → indexer`
- `language → graph_store`
- `buildidentity → language` 形成循环依赖

### 4.2 包职责

#### `parser/basetypes`

负责：

- 访问边界结构体和状态。
- marker 常量。
- 访问边界结构体、状态和 marker 常量。
- 跨层共享的数据合同。

不负责：

- Rust、C#、Kotlin 的身份推导。
- manifest 或构建文件解析。
- Graph Store 持久化。

#### `parser/languages/langutils/callable`

负责：

- callable identity 构造和解析。
- 边界的防御性读写、合并、规范化和 fingerprint。
- Parser/Indexer 阶段边界校验。
- 边界校验 sentinel error。

不负责：

- Indexer 上下文身份推导。
- 构建 manifest 解析。
- Graph Store 持久化。

#### `codeindex/indexer/language`

负责：

- Rust 代码单元解析。
- Rust crate identity 构造。
- Rust module-root marker 到索引路径的解析。

不负责声明可见性映射，也不规划仅为目录对称而增加 C#、Kotlin 或 registry 文件。C#、Kotlin 构建身份属于 `indexer/buildidentity`。

#### `codeindex/indexer/buildidentity`

负责：

- `.csproj/.sln` assembly identity。
- Gradle/Maven Kotlin compilation module identity。
- 构建配置错误和缺失信息诊断。

语言包只消费构建身份，不直接解析构建文件。

#### `codeindex/graph/graph_store`

负责：

- 调用 `langutils/callable` 完成 `complete/incomplete` 状态校验和结构化边界规范化。
- SQLite/Memory 写入前校验。
- 持久化错误包装。

生产 Graph Store 不得解析语言 marker，也不得将 `parsed` 自动转换为可持久化状态。

## 5. 统一 Indexer 入口

新增统一的 Indexer 阶段入口，使用显式上下文：

```go
type IndexContext struct {
    WorkspaceID           string
    RepoPrefix            string
    ProjectID             string
    ScopeID               string
    RepositoryRoot        string
    ProjectRoot           string
    BuildIdentityProvider buildidentity.Provider
}
```

处理顺序：

1. 复制或构造待索引节点。
2. 调用构建身份提供器补全 assembly/compilation identity。
3. 解析 project、code-unit、file、package、crate 和 Rust module-root 等索引身份。
4. 将解析结果写回 Parser 已产生的边界事实。
5. 规范化并校验所有边界事实。
6. 全部成功后设置 `complete`；身份缺失但事实存在时设置 `incomplete`。
7. 失败时不提交部分 `complete` 状态，并返回结构化错误。

状态提交必须具备原子性，禁止先写入 `complete` 再在后续步骤中回滚。

## 6. C# Assembly 修复方案

### 6.1 信息来源优先级

1. `.csproj` 的 `AssemblyName`。
2. `.sln` 项目关系和项目路径。
3. 项目默认名称。
4. `RootNamespace` 只能作为辅助信息，不能冒充 assembly identity。

### 6.2 Canonical identity

建议格式：

```text
workspace::repo::project::assembly::<assembly-name>
```

### 6.3 缺失和异常处理

- manifest 缺失：保持 `incomplete`。
- 多目标框架：访问控制按明确的 assembly name 合并；不同 `AssemblyName` 必须形成不同身份。
- assembly 重名：按 workspace、repository 和 project 隔离；同一项目中不同 `AssemblyName` 形成不同 identity。
- target framework 不参与 assembly identity；同一项目的多 target framework 在 `AssemblyName` 相同时共享 identity。
- namespace 与 assembly 不一致：以 assembly identity 为准。

## 7. Kotlin Compilation Module 修复方案

### 7.1 信息来源

1. Gradle Kotlin source set 和 module 配置。
2. Maven module 和 Kotlin 编译配置。
3. 显式 module name。
4. 项目路径只能作为 fallback 定位信息，不能直接作为模块身份。

### 7.2 Canonical identity

建议格式：

```text
workspace::repo::project::compilation::<module-name>
```

### 7.3 缺失和异常处理

- 找不到 source set 或 module：保持 `incomplete`。
- 多平台目标：按 target/source set 区分身份。
- package name 不得替代 compilation module identity。

## 8. Fixture 与生产路径隔离

生产路径：

- Parser 输出 `parsed`。
- Indexer 完成身份和 marker 解析。
- Graph Store 只接受 `complete/incomplete`。

测试 fixture 路径：

- 通过明确的 `testutil` 或测试入口调用语言适配器。
- 不在 Graph Store 内部增加语言分支。
- 不允许 fixture 兼容逻辑扩散到生产 API。

## 9. 错误体系

当前已经实现以下可判断错误：

```text
callable.ErrAccessBoundaryInvalid
callable.ErrAccessBoundaryStateInvalid
callable.ErrAccessBoundaryIdentityIncomplete
callable.ErrAccessBoundaryMarker
buildidentity.ErrIdentityInvalid
buildidentity.ErrManifestUnavailable
buildidentity.ErrManifestAmbiguous
buildidentity.ErrManifestInvalid
graph_store.ErrPersistedAccessBoundary
```

错误归属：

- 通用边界形状、状态、身份完整性和 marker 错误：`parser/languages/langutils/callable`；底层模型和状态类型来自 `basetypes`。
- 构建身份及 manifest 错误：`indexer/buildidentity`；Rust marker 无法形成完整事实时由 Indexer 将状态降为 `incomplete`。
- 持久化错误包装：`graph_store`。

所有上层判断必须使用 `errors.Is/errors.As`，不得匹配错误文本。

## 10. 已完成的分阶段实施

### 阶段一：契约和入口收敛

- 固化 identity 格式、状态转换和失败语义。
- 确立 Parser 声明映射、Indexer 身份补全和 `BuildIdentityProvider` 的职责边界。
- 确认依赖方向和上下文结构。

### 阶段二：Indexing 入口原子化

- 增加统一 Indexer 上下文。
- 将需要索引上下文的 Rust 身份和 marker 解析接入 `indexer/language`。
- 实现失败不提交 `complete` 的原子流程。

### 阶段三：构建身份适配

- 实现 C# `.csproj/.sln` 解析。
- 实现 Kotlin Gradle/Maven module 解析。
- 增加多目标和缺失 manifest 处理。

### 阶段四：收紧 Graph Store

- 生产写入严格拒绝 `parsed`。
- 将 parser-only 兼容逻辑迁移到测试 helper。
- 保持 Memory/SQLite 行为一致。

### 阶段五：错误与测试完善

- 补充并验证 callable 边界 sentinel errors；上层使用 `errors.Is/errors.As`，不匹配错误文本。
- 增加正常、缺失、异常、跨项目和重复身份测试。
- 完成 parser → indexer → store → resolver 全链路测试。

### 阶段六：验收和提交整理

- 执行 parser、codeindex 和完整 workspace 回归。
- 执行 `go vet`、必要的 race 测试和 `git diff --check`。
- 按 parser、codeindex、文档拆分提交。

## 11. 验收标准

- `basetypes` 和 Graph Store 不包含语言特定分支。
- 单语言语法提取位于 `parser/languages/<language>`，多语言共用辅助和声明映射位于 `parser/languages/langutils`，通用合同位于 `parser/basetypes`。
- Rust 索引身份和访问根解析位于 `indexer/language`，C#、Kotlin 构建身份解析位于 `indexer/buildidentity`。
- Graph Store 和 Resolver 不包含语言声明映射。
- 生产 Graph Store 不接受 `parsed`。
- 缺失构建身份只能产生 `incomplete/indeterminate`，不能扩大访问权限。
- Memory 与 SQLite round-trip 行为一致。
- 新增代码测试覆盖率不低于 80%。
- Parser、codeindex、workspace 全量测试通过。
- 边界主错误均可通过 sentinel 或包装类型判断，不依赖错误文本。
- 文档、代码和提交历史能够明确区分本次改造与历史修改。

## 12. 风险控制

- 不使用 namespace/project identity 冒充 assembly 或 compilation module。
- 不在通用层增加语言判断以修复单个测试。
- 不恢复旧 `Meta` 访问边界兼容读取。
- 不通过增加 `utils/common/helper` 文件规避职责拆分。
- 构建信息不足时始终选择保守的 `incomplete/indeterminate`。

## 13. 实施进度

### 已完成：阶段一——契约和上下文收敛

- 新增 `codeindex/indexer.IndexContext`，集中承载 workspace、repository、project 和 scope 身份。
- 节点批量 scope 改写前执行上下文校验。
- 上下文错误不再被忽略，统一向上层返回。
- 新增 IndexContext 正常、空身份和 nil 节点测试。

### 已完成：错误契约收敛

- `parser/languages/langutils/callable` 提供 malformed fact、invalid state、incomplete identity 和 parser marker sentinel errors；边界模型和状态类型仍来自 `basetypes`。
- Graph Store 通过 `ErrPersistedAccessBoundary` 保留底层错误分类。
- 新增 `errors.Is` 分类测试，保持原错误文本可读性。
- Resolver 不再使用 namespace、package 或 generic `UnitID` 冒充 assembly/compilation identity，缺失构建身份保持保守决策。

### 已完成：构建身份注入契约

- 新增 `indexer/buildidentity.Provider`、请求上下文和身份结果类型。
- `IndexConfig` 支持注入构建身份提供器。
- `IndexContext` 在节点身份物化前调用提供器，并只写入专用 assembly/compilation metadata。
- 未配置提供器时不推导构建身份，继续保持保守状态。
- 新增 manifest provider：支持单项目 C# `.csproj` 和 Kotlin Gradle/Maven；多项目、多目标或格式错误时保持保守失败。
- `DefaultConfig` 默认启用 manifest provider，同时保留自定义 provider 注入能力。

### 已完成：阶段一至阶段六

- `FriendProjects` 仅作用于 Project 边界，不再污染 assembly、compilation module 或 crate。
- Indexer 节点身份物化采用 clone-then-commit，失败时不修改原节点。
- Graph Store 生产路径拒绝 `parsed`，同时允许结构合法的 `complete/incomplete`；fixture 转换迁入 `graph_store/testutil`。
- Project identity 由 `scope.BuildProjectIdentity` 统一构造，assembly/compilation identity 使用同一项目元组并执行格式校验。
- ProjectRoot 使用 Phase 0 ProjectIndex 的真实路径；`.csproj`、Gradle 多项目目录按最长项目根匹配。
- C# 多 target framework 共享明确的 assembly identity；Kotlin 按 `src/<source-set>` 区分 compilation identity。
- 缺失、非法和歧义构建身份分别进入保守状态或 typed diagnostic。
- 新增多项目 fixture，覆盖 parser → indexer → Memory Graph → Resolver，并由 store conformance 验证 Memory/SQLite 状态一致性。

### 已完成的后续增强

- 同目录多个 `.csproj` 按显式 `Compile Include` 确认唯一文件归属；SDK 默认 glob 重叠无法证明归属时继续保持歧义。
- Kotlin 自定义 source-set 目录和显式 `associateWith` friend compilation 已进入构建身份提供器。
- C# `InternalsVisibleTo` 项目事实已映射为 Assembly friend grant。
- manifest unavailable/ambiguous/invalid 已改为非致命结构化结果，文件节点和边继续写入并记录 partial 诊断。

### 第二轮完善实施

- [x] manifest unavailable/ambiguous/invalid 的 Parser → Indexer → Memory/SQLite E2E 保留性验证。
- [x] 主构建身份与 friend 解析 issue 分离，局部失败不再清除已确认身份。
- [x] C# friend 仓库模型缓存、并发单次填充及 `Reset` 失效。
- [x] 显式 `Compile Include/Remove/Exclude`、通配符、路径分隔符和条件项的保守处理。
- [x] Kotlin 注释过滤、自定义 source-set 冲突检测和 friend 去重。
- [x] 删除 MSBuild/Gradle Tooling 进程桥接；`codeindex`、`parser`、`mgsast` 生产代码禁止调用编译器、构建工具或构建模型进程，仅做静态读取与保守降级。
- [x] 删除可执行任意外部程序的 `TransformRules`，堵住通过配置间接调用编译器或构建工具的路径；保留纯内存源码规范化。
- [x] 完整 workspace 测试通过；新增 Memory/SQLite E2E 为 1.65 秒，无需短模式跳过。
- [x] 构建身份、Indexer、Memory/SQLite 路径定向 race 通过；四模块全量 vet 与最终差异检查通过。

### 第三轮架构收敛

- [x] 声明可访问范围的语言映射集中在 `parser/languages/langutils`，由 Parser 语言处理器产出事实；Indexer 只消费事实并补全身份，`parser/basetypes` 仅保留通用状态、事实和数据合同，边界算法由 `langutils/callable` 统一维护。
- [x] Resolver 不再把缺失的访问边界状态直接视为 `complete`。
- [x] 无任何声明或容器限制的节点在持久化边界被规范化为空的 `complete` 合同；`parsed/unknown` 以及有事实但无状态仍被拒绝。
- [x] `BuildIdentityProvider` 使用 `context.Context`，Indexer 的 Phase 1 取消信号贯穿身份解析。
- [x] Manifest 解析不再持有全局锁执行 I/O；相同身份解析、清单读取和 friend 扫描均按资源键合并，不同资源可并行，`Reset` 通过代际隔离拒绝旧 in-flight 结果回填或误删新调用。
- [x] `precontext/repoindex` 删除 Git CLI 依赖，仓库名称静态降级为 manifest 或目录名称。
- [x] HTTP 审计 E2E 在读取结果前等待 Run 进入 `succeeded`，消除 admission 与结果文件写入之间的时序竞态。

## 14. 覆盖率验收记录

本轮由 `parser/languages/langutils/callable/callable_access_test.go` 覆盖边界读写、规范化、状态校验、错误分类和根路径异常；语言声明映射测试另按语言处理器维护。覆盖率命令使用固定 `GOCACHE`、`GOMODCACHE`。

| 包 | 覆盖率 |
| --- | ---: |
| `parser/languages/langutils` | 51.4% |
| `parser/basetypes` | 71.7% |
| `parser/pipeline` | 81.3% |
| `codeindex/indexer/language` | 86.4% |
| `codeindex/indexer/buildidentity` | 83.8% |
| `codeindex/indexer` | 78.5% |
| `codeindex/resolver/callablepolicy` | 88.4% |
| `codeindex/resolver/calltarget` | 80.1% |
| Graph Store、Memory、SQLite | 整体低于 80%，属于历史大包覆盖缺口 |

访问边界新增和修改路径已有单元测试、Parser E2E、Indexer E2E、Memory/SQLite 一致性测试及 Resolver 策略测试。全包 80% 仍是独立质量治理任务，不应通过大量低价值测试混入本次架构提交。

## 15. 当前收口项

- 当前最终职责为：`basetypes` 保存模型和状态合同，`langutils/callable` 保存 callable/access-boundary 算法，Indexer 补全索引身份，Graph Store 负责持久化校验，Resolver 负责求值。
- workspace 编译回归已接入 `go-test-workspace.ps1`，默认在完整测试前执行；必要时可使用 `-SkipCompileRegression` 跳过重复编译。
- 当前仍有 Parser、Codeindex 未提交迁移修改，需要先完成原子提交整理，再进行最终全量测试和文档归档。
- 默认包规模检查仍有 11 个语言包违规；本轮暂不拆分语言包，后续作为独立治理任务处理。
