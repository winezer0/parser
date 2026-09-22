# Node 访问边界结构化实施方案

> 状态：核心协议已实施并完成跨模块编译回归；当前进行提交、文档和质量门禁收口。语言包规模拆分暂缓，不影响本协议迁移。
> 依赖：[多语言函数候选属性过滤设计与实施方案](<[已实施]多语言函数候选属性过滤设计与实施方案.md>)

## 1. 目标

将访问边界从 `Node.Meta` 提升为 `Node` 的强类型结构化字段，形成唯一权威数据链：

```text
Parser 提取声明边界
→ Indexer 补全身份并追加容器边界
→ Node 结构化持久化
→ Resolver 读取候选 Node 并过滤
```

`ToNode` 和 `Edge` 不复制目标声明的访问边界。

## 2. 数据模型

```go
type AccessBoundaryScope string
type AccessBoundaryOrigin string
type AccessBoundaryState string
type AccessGrantOrigin string

type AccessGrant struct {
    Identity string            `json:"identity"`
    Origin   AccessGrantOrigin `json:"origin"`
}

type AccessBoundaryFact struct {
    Scope    AccessBoundaryScope  `json:"scope"`
    Root     string               `json:"root,omitempty"`
    Identity string               `json:"identity,omitempty"`
    Grants   []AccessGrant        `json:"grants,omitempty"`
    Origin   AccessBoundaryOrigin `json:"origin"`
}

type Node struct {
    // Existing fields...
    AccessBoundaries []AccessBoundaryFact `json:"access_boundaries,omitempty"`
    AccessBoundaryState AccessBoundaryState `json:"access_boundary_state,omitempty"`
}
```

`AccessBoundaryState` 取值：

- `unknown`：尚未执行边界规范化；只允许出现在临时节点、旧测试输入或损坏数据判定中。
- `parsed`：Parser 已完成声明事实提取，Indexer 尚未补全身份；仅允许在 Parser→Indexer 的内存交接阶段出现。
- `complete`：Indexer 已完成补全或确认无需边界。
- `incomplete`：Indexer 无法获得必要身份，但事实本身合法；允许持久化，Resolver 必须返回 `Indeterminate`。

生产持久化节点只允许 `complete` 或 `incomplete`，禁止持久化 `unknown` 和 `parsed`。只有 `State=complete` 且边界为空才表示 unrestricted；空切片本身不代表 unrestricted。

JSON 缺失 `access_boundary_state` 或解码得到空值时统一视为 `unknown`，不得根据空边界推断为 `complete`。对不适用访问边界但会持久化的生产节点，Indexer 必须明确写入 `complete` 与空边界。

### 2.1 Scope

- `file`
- `package`
- `module`
- `project`
- `compilation_module`
- `assembly`
- `crate`
- `directory_subtree`

`State=complete` 且没有边界表示 unrestricted，不持久化 `unrestricted`。`invalid` 仅用于运行时保守判定，不允许持久化。

### 2.2 Origin

- `declaration`：源码声明产生的约束。
- `container`：目录或语言容器产生的约束。

约束来源不包含 `configuration`。配置只授予访问权，不能创建新的限制边界。

### 2.3 Grant

`AccessGrant` 表示某个身份可以绕过其所属边界的同域限制，单独记录来源：

- `declaration`：C# `InternalsVisibleTo`、Kotlin 原生 friend module 等源码或构建声明授权；
- `configuration`：`FriendProjects` 等用户配置授权。

同一边界内，调用方满足边界自身 identity 或任一 grant 即通过该边界。grant 不得脱离边界独立存在，也不得作为新的 AND 约束追加。

grant identity 必须使用其所属 boundary scope 的同一身份命名空间和集中构造器，不允许将 project identity 与 assembly、compilation module 或 crate identity 交叉比较。无法构造同 scope 精确身份的 grant 必须校验失败，不得降级为其他 scope。

Grant 适用范围：

- assembly、compilation module、crate、project 允许声明或配置 grant；
- package、module 仅在语言规范或构建系统明确支持时允许 grant；
- file、directory subtree 默认禁止配置 grant，避免绕过源码定义的文件和目录隔离；
- 不支持 grant 的 scope 出现 grant 时，校验失败，不能静默忽略。

### 2.4 适用节点

- 函数、方法、构造器、类型、字段、属性、变量、常量等可被解析器选为声明候选的节点保存访问边界。
- 容器类型的边界必须保留，因为公开成员不能绕过受限 owner。
- 文件、目录、package/module 容器节点不复制其子声明边界。
- unresolved 与 candidate projection 不持久化边界，在被解析为真实候选 `Node` 前保持 `unknown` 并返回 `Indeterminate`。会持久化的纯 synthetic 节点若不适用边界，必须显式使用 `complete` 与空边界。
- 外部 catalog 不伪造语言边界；只有 catalog 契约明确标记为公开时，适配层才可构造 `State=complete` 且边界为空的临时候选 `Node`。未标记或契约损坏时保持 `unknown` 并返回 `Indeterminate`。
- `ToNode`、Edge 和查询投影禁止保存目标声明边界。

## 3. Node ID 不变量

`AccessBoundaries` 是非身份属性，禁止参与：

- Node ID 和 canonical declaration identity；
- `ToNodeID` 和 unresolved ID；
- Edge ID 和端点；
- ScopeID 编码。

`Node.ScopeID` 与 `ToNode.ScopeID` 继续使用 `string` 并参与身份隔离。`AccessBoundaryScope` 与 `ScopeID` 是不同概念，禁止复用类型。

边界、origin 或 grant 变化只能影响 Node 内容 fingerprint、策略缓存键和增量失效，不能导致节点换 ID。

## 4. ToNode 与 Edge 边界

`ToNode` 只保存目标定位所需的名称、包、类型、位置、语言、参数和 ScopeID，不添加 `AccessBoundaries`。

Resolver 使用 `ToNode` 定位候选后，必须从真实候选 `Node.AccessBoundaries` 读取权威访问约束。Edge 只保存调用点事实、过滤结果和诊断，不复制目标边界。

## 5. 阶段职责

### 5.1 Parser

Parser 只生成不依赖索引上下文的声明边界：

- C/C++ 顶层 `static` → file；
- Go 小写声明 → package；
- Java 默认可见性 → package；
- Kotlin `internal` → compilation module；
- C# `internal` → assembly；
- Rust `pub(crate)` → crate；
- Rust private/module visibility → 未解析 module subtree marker；
- JavaScript/TypeScript 未导出声明 → module。

Parser 不计算 UnitID、ProjectID 或最终 Identity。成员级 private、protected 和 friend owner 继续作为关系型声明事实。

Parser 完成文件级后处理后统一生成边界并设置 `AccessBoundaryState=parsed`，避免 JavaScript/TypeScript export 后处理与边界生成顺序冲突。Parser 不直接写 `MetaAccessBoundaries`。

### 5.2 Indexer

Indexer 在代码单元和项目身份稳定后：

1. 解析 declaration 边界身份；
2. 解析 Rust module root marker；
3. 追加 Go `internal` 等 container 边界；
4. 注入并合并带来源的 grants；
5. 规范化顺序、路径和重复事实；
6. 校验后持久化。

身份来源：

| Scope | 权威身份提供者 | 缺失处理 |
| --- | --- | --- |
| file | 统一路径规范化器产生的 workspace/repo 相对文件身份 | `incomplete` |
| package | 语言代码单元扫描产生的 package UnitID | `incomplete` |
| module | JS/TS/PHP 等模块解析器产生的 module UnitID | `incomplete` |
| compilation_module | Gradle/Kotlin 构建上下文或显式配置 | `incomplete` |
| assembly | `.csproj`、AssemblyName 或显式配置 | `incomplete` |
| crate | Cargo workspace、package、target 三元组；无构建适配器时由 Rust crate 根 code-unit identity 统一派生 | `incomplete` |
| project | 统一 `WorkspaceID + RepoPrefix + ProjectID` 构造器 | `incomplete` |
| directory_subtree | project identity + 规范化项目相对 Root | `incomplete` |

所有 identity 必须通过 `basetypes` 或索引上下文中的集中构造函数生成，禁止在 Parser、Resolver 或测试中手工拼接协议字符串。`module` 表示语言模块，`compilation_module` 表示构建单元，二者不得复用。

路径身份与 subtree root 必须由同一词法路径规范化器生成：转换为 workspace/repository 或项目相对路径，分隔符统一为 `/`，折叠 `.` 和重复分隔符，拒绝绝对路径、未消解的 `..` 及越出项目根的路径。规范化不解析 symlink 或 junction，避免索引结果依赖当前机器文件系统状态。大小写规则由 workspace/repository identity 协议决定，不得仅根据当前运行系统推断。

`directory_subtree` 必须在 CallerProject 与 boundary identity 相等后，按路径段判断 CallerFile 是否等于 Root 或位于 Root 之下；禁止使用纯字符串前缀，例如 `src/a` 不能匹配 `src/ab`。空 Root 非法；如需表示整个项目，必须使用 `project` scope。

不得用较粗的 project identity 冒充 assembly、compilation module 或 crate。精确身份缺失时保留准确 scope、空 identity 并设置 `AccessBoundaryState=incomplete`；该事实可以证明“可能同域”，但不能据此证明跨域冲突。

### 5.3 Resolver

Resolver 只消费真实 `Node` 上的权威边界：候选声明边界来自候选 `Node.AccessBoundaries`，owner 容器边界来自真实 owner `Node.AccessBoundaries`。不得将 owner 边界复制到成员节点。

```text
生成候选
→ 读取候选 Node
→ 按 owner 关系读取全部受限 owner Node
→ 检查全部边界
→ 任一确定冲突：Rejected
→ 无冲突但信息不足：Indeterminate
→ 全部满足：Compatible
```

组合规则：

- 不同边界之间是 AND：调用方必须满足全部边界。
- 单个边界内是 `same identity OR any grant`。
- `Rejected` 优先于 `Indeterminate`，`Indeterminate` 优先于 `Compatible`。
- `State=complete` 且边界为空为 `Compatible`；`unknown`、`parsed`、`incomplete` 均不能因边界为空而放行。
- 同 scope、不同 identity/root 的边界允许共存并继续按 AND 求值，例如多个目录子树约束。
- `incomplete` 不会遮蔽已知事实：先评估全部可求值边界，任一明确冲突仍为 `Rejected`；没有冲突但存在未完成边界时才返回 `Indeterminate`。
- 候选存在 owner 关系但 owner 节点缺失、状态非 `complete` 或边界损坏时，该 owner 判定为 `Indeterminate`；仍需继续评估其他已知边界，以保留 `Rejected` 优先级。

调用方身份映射：

| Scope | CallContext 权威字段 |
| --- | --- |
| file | CallerFile |
| package | CallerPackage |
| module | CallerModule |
| project | CallerProject |
| compilation_module | CallerCompilationModule |
| assembly | CallerAssembly |
| crate | CallerCrate |
| directory_subtree | CallerProject + CallerFile |

不得继续使用一个泛化的 `CallerUnit` 同时表达 package、assembly、compilation module 和 crate。适配层缺少对应精确身份时，该边界为 `Indeterminate`。

禁止从 visibility 或 `ToNode` 重建容器边界。以下关系型规则继续由 Resolver 判断：

- private owner；
- protected subtype；
- `protected internal`；
- `private protected`；
- C++ friend owner；
- static/instance dispatch；
- constructor compatibility。

## 6. 去重与授权语义

边界主键为：

```text
scope + root + identity + origin
```

同主键边界稳定合并 `Grants`。grant 主键为 `identity + origin`，去除空值和重复项并按稳定规则排序。不同 origin 的相同约束边界独立保留，以便审计约束来源，但不得改变 AND 组合结果。

不同 identity/root 的边界不是通用冲突。仅以下情况属于协议冲突：完全相同主键出现不可合并内容、同一语义来源对同一声明产生互斥事实、非法 scope/origin/grant 组合，或规范化后出现身份含义不一致。冲突检测必须依据完整事实和语言规则，禁止仅按 scope 判断。

需要区分 C# `InternalsVisibleTo`、Kotlin friend module、语言原生授权和用户配置授权；用户配置统一使用 `AccessGrantOriginConfiguration`。

## 7. 校验

提供两个明确入口：

```go
ValidateParsedAccessBoundaries(node)
ValidateIndexedAccessBoundaries(node)
```

协议数据模型、状态常量和跨层可复用的基础类型归属 `parser/basetypes`。访问边界的 callable 操作、规范化、深拷贝、身份构造和阶段校验归属 `parser/languages/langutils/callable`，作为唯一权威实现；Indexer 只负责提供身份上下文并调用它们，Resolver 只负责求值，Graph Store 负责持久化入口包装。校验返回可通过 `errors.Is/errors.As` 判定的协议错误，至少区分非法 state、scope/origin/grant 组合、身份缺失、路径非法、重复/冲突事实和残留 marker；持久化层不得静默丢弃错误类别。

Parser 校验允许 declaration identity 未解析。Indexer 持久化前要求：

- state、scope、origin 和 grant origin 合法；
- `parsed` 状态不得持久化；
- `complete` 状态下所有要求 identity 的边界身份完整；
- `incomplete` 状态下至少存在一项可识别但未补全的合法边界；
- subtree 在 complete 状态下 identity、root 非空；
- root 是规范化项目相对路径；
- grants identity 非空、去重且来源明确；
- 不存在残留 marker；
- 不存在重复或冲突边界。

非法边界不得持久化。合法但身份不足的边界以 `incomplete` 明确持久化。Resolver 遇到 unknown、incomplete、损坏或缺失事实时返回 `Indeterminate`，禁止默认放行。

状态转换固定为：

```text
unknown → parsed → complete
                 ↘ incomplete
incomplete → complete（后续获得精确身份时）
```

禁止 complete 回退到 parsed/unknown。状态写入分为两类：

- authoritative replacement：完整重新索引或 Indexer 获得缺失的精确身份后，用新的已校验快照整体替换旧边界，允许 `incomplete → complete`，也允许权威地删除已不存在的边界。
- ordinary/partial merge：用于非权威部分事实聚合，按 `incomplete > complete > parsed > unknown` 的保守优先级合并；不得删除旧事实，也不得仅因一份 `complete` 输入而将旧 `incomplete` 升级。

两类入口必须分离命名并在合并或替换后重新校验。只有所有边界均已解析或权威确认不存在边界时，才能得到 `complete`。

## 8. 持久化与增量更新

访问边界沿用 Node 结构化 JSON 持久化路径，不建立独立业务表或平行序列化架构。若 SQLite 当前按列保存 Node 字段，则增加 `access_boundaries_json` 和 `access_boundary_state`，并通过一个 codec 统一 marshal、unmarshal、校验和规范化。实施前必须以实际 schema 审查结果确认最终列名并记录到 `codeindex/implementation-notes.md`。

需要同步修改：

- Node clone 和 merge；
- Memory Graph；
- SQLite schema、insert/upsert、select/scan、update；
- shadow/reindex；
- JSON DTO；
- backend parity；
- policy cache key；
- 内容 fingerprint 和增量失效。

clone 必须深拷贝 boundaries 与 grants。merge 必须以边界主键合并、按保守规则合并 state 并执行冲突检查，结果不依赖输入顺序。重复 Parser/Indexer 执行必须幂等。

Node ID、ToNode ID 和 Edge ID 生成器禁止读取访问字段；Node 内容 fingerprint 必须读取规范化后的 state、boundaries 和 grants。策略缓存同时包含调用方上下文、候选访问 fingerprint 和 owner 容器访问 fingerprint。

项目处于开发阶段，数据库直接重建，不实现旧 `MetaAccessBoundaries` 的迁移或兼容读取。

## 9. 测试矩阵

### 9.1 身份稳定性

- 新增、补全或修改边界后 Node ID 不变；
- origin 和 friend 变化后 Node ID 不变；
- `ToNodeID` 不受访问边界影响；
-边端点在边界补全前后保持一致；
- policy cache key 和内容 fingerprint 随边界变化。

### 9.2 协议与持久化

- append、merge、去重和 defensive copy；
- unknown/parsed/complete/incomplete、nil、empty、非法 scope/origin/grant origin；
- JSON round-trip；
- Memory/SQLite parity；
- insert/get/update/reindex；
- 非法协议拒绝持久化；
- grants 顺序及 fingerprint 稳定；
- 重复提取、重复索引和不同输入顺序结果一致。

### 9.3 多语言集成

- Go 同包、跨包及 `internal` 内外；
- Kotlin 同 module、跨 module；
- C# 同 assembly、跨 assembly 和 friend assembly；
- Rust 同 crate、跨 crate 和嵌套 module；
- Java 同包、跨包；
- JS/TS 同 module、跨 module；
- C/C++ 文件边界；
- private/protected 等关系规则回归。

所有跨文件、跨包和跨模块 fixture 统一放在 `vulndemo/others/callable-visibility`。模块内部只保留孤立协议单元测试。

### 9.4 状态与授权

- complete + empty 明确 unrestricted；
- unknown、parsed、incomplete 不得自动 resolved；
- 多边界 AND、单边界 identity/grant OR；
- declaration grant 与 configuration grant 行为一致但审计来源不同；
- 相同身份不同 grant origin 不丢失；
- 同 scope 多约束按 AND 共存，真正互斥或非法事实被校验拒绝；
- owner 类型边界不能被公开成员绕过。

## 10. 实施顺序

1. 审查 Node clone、merge、SQLite schema、JSON codec、fingerprint 和全部 ID 生成入口，记录实际落点；
2. 增加强类型 scope、origin、state、grant origin、`AccessGrant` 和 `Node.AccessBoundaries`；
3. 先增加 Node/ToNode/Edge ID 不变量、状态语义及规范化顺序测试；
4. 在 basetypes 固化结构字段和状态合同，在 `langutils/callable` 实现边界操作、规范化、身份构造及 Parser/Indexer 校验；
5. 在同一变更中迁移 Parser 写入、Indexer 补全、Resolver 读取，禁止提交一端读新字段而另一端仍写 Meta 的中间状态；
6. 同步 clone、merge、Memory/SQLite、shadow/reindex、内容 fingerprint 和策略缓存；
7. 补齐九种语言（Go、Kotlin、C#、Rust、Java、JavaScript、TypeScript、C 和 C++）、单包/跨包、多边界、授权和 backend parity 测试；
8. 删除 `MetaAccessBoundaries`、`[]any` 动态解码和全部兼容路径；
9. 更新 snapshot、专项规范、设计说明和各模块 implementation notes；
10. 全仓检查旧入口、重复模型、手工 identity 拼接和硬编码值；
11. 检查文件行数、包文件数、依赖方向和循环依赖；
12. 执行完整 workspace、必要 race、vet 和差异检查。

实施采用单次原子协议切换：允许在本地工作树中分步骤编译，但最终提交必须保证 Parser、Indexer、存储和 Resolver 同时使用结构字段。项目处于开发阶段，不提供双写、回读或旧数据库迁移。

## 11. 修改规模

预计影响：

| 范围 | 文件数 | 调整代码量 |
| --- | ---: | ---: |
| parser/basetypes | 5–8 | 180–300 行 |
| parser 与语言测试 | 4–8 | 80–180 行 |
| indexer 身份与校验 | 4–7 | 120–220 行 |
| Memory/SQLite 持久化 | 6–10 | 180–340 行 |
| resolver | 3–5 | 净减少 20–80 行 |
| 测试与文档 | 10–15 | 280–500 行 |

总计约修改 28–45 个文件，新增或调整 800–1500 行，删除 80–180 行旧 Meta 解码、重复模型和兼容代码，净增加约 650–1250 行。主要增量来自状态/授权协议、持久化一致性与测试。

## 12. 预期效果

- 访问边界成为强类型、唯一权威的 Node 属性；
- unrestricted、未规范化和身份不完整不再由空切片混淆；
- Node ID、ToNode ID 和边端点格式保持不变；
- 删除弱类型 `MetaAccessBoundaries`、`[]any` 解码和重复 DTO；
- 约束来源与授权来源分离，配置授权不会错误增加限制；
- Parser、Indexer、Resolver 职责完全分离；
- 多边界、多模块候选过滤精度提高；
- Memory 与 SQLite 行为一致；
- 配置或访问边界变化只触发内容更新和策略缓存失效，不导致节点换 ID；
- 编译器能够发现 ScopeID、边界 scope 和 origin 的误用。

## 13. 验收标准

- `Node.AccessBoundaries` 是唯一权威字段；
- `AccessBoundaryState` 能区分 unknown、parsed、complete 和 incomplete，且只有 complete + empty 表示 unrestricted；
- `ToNode` 和 Edge 不保存目标访问边界；
- 访问边界不参与任何 Node/ToNode/Edge ID；
- Resolver 不包含容器边界推导逻辑；
- 多边界 AND、单边界 identity/grant OR 及决策优先级有统一实现；
- incomplete 状态不会遮蔽其他边界产生的明确 Rejected；
- 配置授权使用 grant provenance，不作为边界 origin；
- grant scope 白名单和非法组合校验已实现；
- Resolver 使用各 scope 的专用 caller identity，不再复用泛化 CallerUnit；
- 精确语言身份缺失时返回 indeterminate，不使用 project identity 冒充；
- 不存在旧 Meta 兼容读取；
- Memory 与 SQLite round-trip 和 parity 通过；
- 多语言、多边界和异常路径测试通过；
- 新增或修改的访问边界代码覆盖率不低于 90%；相关模块总覆盖率按项目公共规范维护，既有历史未覆盖 API 需单独列入后续基线治理，不归因于本次边界协议改造；
- `go vet`、`git diff --check`、必要 race 测试和完整 workspace 测试全部通过。

## 14. 实施验证记录

- 已完成：Parser、codeindex、mgsast 与 semantic 的 workspace 编译回归；统一使用 `GOCACHE=C:\ISEC\Deving\mgcodesec\go-build`、`GOMODCACHE=C:\ISEC\Deving\mgcodesec\gomod`、`GOTMPDIR=C:\ISEC\Deving\mgcodesec\go-tmp`、`GOWORK=off`，避免受限环境的临时目录权限差异。
- 已完成：Parser 受影响包回归（basetypes/pipeline/languages）、codeindex 受影响包回归（indexer、callablepolicy、calltarget、Memory/SQLite）、parser/codeindex `go vet`、`git diff --check`、Memory/SQLite round-trip、Resolver 多语言访问策略和 JSON 缺省状态测试。
- 已完成：旧 `MetaAccessBoundaries`、`[]any` 动态解码和 `FriendIdentities` 入口清理；Node JSON、SQLite 和 CLI JSON 输出均携带结构化边界与状态。
- 已完成：Parser 与 Resolver/Graph 相关 race 测试；访问边界校验路径已有 sentinel error 和 `errors.Is` 测试。包整体覆盖率仍需按公共规范单独治理，不将历史大包基线混入本次协议验收。
- 已验证：C#/Rust 跨文件真值、Rust `pub(crate)` 跨模块身份、owner 缺失/状态不完整的保守决策及 grant provenance。
- 已完成：routemap 单元测试及 semantic Go toolchain 集成测试；前者使用显式路由事实夹具，后者通过固定 `GOTMPDIR` 规避受限环境的临时目录权限问题。
- 已完成：为无 scope 的 parser-only 图夹具增加内存/SQLite 写入时的状态物化（`parsed` 转为 `complete`/`incomplete`）；生产 scope 节点仍严格禁止持久化 `parsed`。
- 已完成：仓库自动发现仅在目标目录属于 Git 已跟踪内容时继承父仓库 remote，临时未跟踪目录正确回退到目录名。

## 15. 本轮修复与反思记录

- 已修复：解析器边界根路径统一拒绝绝对路径与 `..` 穿越，保留 Rust marker；重复边界合并 grants，空 grant 不再被规范化阶段静默吞掉。
- 已修复：Indexer 不再覆盖规范化失败产生的 `incomplete` 状态；对无法计算 code unit 的 scoped parser 节点执行显式状态物化。
- 已修复：Resolver 先评估全部已知边界，`Rejected` 优先于 `Indeterminate`；非法状态、非法路径和缺失精确身份均保守返回 `Indeterminate`。公共方法在缺失 owner 且无自身边界的兼容夹具上保留既有放行规则，避免破坏现有跨文件解析；该例外不适用于已有边界或不完整候选事实。
- 已修复：SQLite schema 升级到 8，强制检查访问边界两列；读写两端统一规范化并拒绝 `unknown/parsed` 持久化状态，旧库需重建。
- 已修复：Rust 多 crate 路径按最近的 `src` 根区分 `crates/*/src` 布局；workspace 测试脚本统一使用固定 `go-build`、`gomod`、`go-tmp` 路径。
- 反思：C# assembly 与 Kotlin compilation module 仍需真实构建适配器提供精确 identity，不能用 namespace/project identity 冒充；`InternalsVisibleTo` 与 Kotlin friend module 的声明提取仍是后续任务。当前方案宁可 `incomplete/Indeterminate`，不扩大访问权限。
- 已完成：`ValidateIndexedAccessBoundaries` 及边界根路径、形状和 grant 校验均通过 `ErrAccessBoundaryInvalid` 等 sentinel error 保留可判断分类；Memory/SQLite 继续共享同一结构化 codec 和 Graph Store 包装。

## 16. 当前收口状态

- 已完成：`MetaAccessBoundaries` 和旧动态解码路径清理；Parser、Indexer、Graph Store、Resolver 已统一使用结构化字段。
- 已完成：`go-compile-workspace.ps1` 已接入 `go-test-workspace.ps1`，完整测试入口默认先执行四模块编译回归，可用 `-SkipCompileRegression` 显式跳过。
- 待完成：当前 Parser 和 Codeindex 仍有未提交的 callable/access-boundary 迁移修改，需完成差异审查后按模块拆分提交。
- 待完成：默认 `check_spec.ps1` 仍报告 11 个语言包超过 15 个生产文件；本轮暂不拆分语言包，后续单独治理。
- 待完成：在当前工作树最终稳定后重新执行完整 workspace 测试、race、vet、`git diff --check` 和规范检查。
