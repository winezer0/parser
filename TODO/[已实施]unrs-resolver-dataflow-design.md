# [已实施] UNRS Resolver 数据流解析设计

> 状态：已实施。后续内容作为验收记录与维护回归依据。

## 1. 背景与目标

当前 go-sec-code 索引数据库中存在 72 条目标为 UNRS 的关联边。其中一部分是真实缺少声明或类型事实，一部分已经存在规范目标但没有完成关联，还有一部分是 Parser、语义提供器和 Resolver 重复产出的残留边。

本方案的目标是复用现有节点、边、导入绑定、候选证据和解析状态，在 Resolver 层引入受作用域约束的调用点分析与有界类型传播，提高常规代码的确定性解析能力，同时满足以下要求：

- 默认未启用 full value flow 时，常规调用、类型和成员场景仍可解析；
- 启用 full value flow 后只增加证据，不改变基础语义和状态含义；
- 不新增另一套解析状态或评分体系；
- 不使用全局同名匹配强行消除 UNRS；
- 保持多语言公共解析框架，语言差异由语言能力适配层提供；
- 不改变 ScanEngine 已有调用流和数据流语义。

## 2. 第一性原理与语义不变量

### 2.1 符号身份

读取和写入关系的规范目标必须是符号声明。赋值出现点、配置来源和表达式节点只能通过 `writes`、`value_flow`、`reads_config` 等关系表达，不能替代声明节点。

### 2.2 单一规范事实

同一个语法事实可能被 Parser、语义提供器和 Resolver 多次发现，但最终图中只能保留一条规范语义边。低置信度 UNRS 边与权威 NODE 边表达相同语义时，应合并或删除残留边。

### 2.3 证据充分性

“候选唯一”不等于“语义唯一”。只有调用点、词法作用域、精确导入、接收者类型或声明类型等结构证据足够时，才能把 UNRS 解析为 NODE。名称和参数数量只能形成候选证据。

### 2.4 状态复用

继续使用现有状态：

- `Resolved`：已确定的项目内目标；
- `External`：已确定的标准库或依赖目标；
- `Ambiguous`：存在多个有效且无法区分的目标；
- `Missing`：语义上应存在，但索引事实缺失；
- `Unresolved`：证据尚不足；
- `Unspecified`：尚未执行解析决策。

候选元数据只描述未完成决策的诊断信息，不能与已解析目标并列计数。

## 3. go-sec-code 当前基线

| 分类 | 数量 | 当前判断 |
| --- | ---: | --- |
| `arg_of` | 14 | 13 条已有同调用点的规范 `calls`，1 条是低价值调用清理遗留 |
| `typed_as` | 24 | 外部类型节点已经存在，普通类型引用解析未稳定复用 |
| `instantiates` | 11 | 外部类型节点已经存在，构造类型关联未稳定复用 |
| 外部成员 `reads/writes` | 10 | 多数可由导入和接收者类型确定，至少 7 条存在重复已解析边 |
| 包级变量读取 | 3 | 分组 `var (...)` 的变量声明节点缺失 |
| 闭包变量读取 | 8 | 闭包参数和局部变量未建立基础绑定 |
| `err.Error()` | 2 | Go 内建 `error` 接口方法目标尚未建模 |
| 合计 | 72 | 包含真实缺失、关联失败和统计误报 |

该数量仅作为回归基线，验收目标不是机械清零，而是正确区分已解析、外部、歧义、缺失和未解析。

## 4. 方案边界

### 4.1 Resolver 应负责

- 根据规范调用边统一 `arg_of` 和 `returns_to` 的 callee 身份；
- 根据词法声明、导入绑定和类型事实解析普通类型引用；
- 沿有限的数据流关系推导 receiver/value 的有效类型；
- 根据 receiver 类型和 method/member set 解析成员调用与成员访问；
- 复用已经物化的外部节点，并设置 `ResolutionExternal`；
- 合并表达相同语义的低置信度残留边；
- 在证据不足时保留已有未解析状态和候选诊断。

### 4.2 Resolver 不应负责

- 凭空生成源代码中缺失的局部或包级声明；
- 把赋值节点、配置键或同名节点冒充符号声明；
- 仅凭名称、参数数量或全局唯一候选确认目标；
- 通过无界图遍历替代 Parser 的作用域建模；
- 在默认模式隐式构建完整的跨过程 value-flow 图。

因此，分组包级变量、闭包参数和闭包局部变量的缺失仍需最小化修复 Parser。

## 5. Resolver 设计

### 5.1 复用现有解析链路

在现有 relation resolver 和 ResolutionState 基础上增加统一的证据查询能力，不创建第二套评价系统。建议能力边界如下：

```text
ResolveCallsiteTarget(callsite)
ResolveDeclaration(reference)
ResolveImportedSymbol(binding, name)
ResolveValueType(node)
ResolveReceiverType(receiver)
```

这些能力只返回现有解析决策所需的目标和证据，由现有决策代码负责写入状态、候选元数据和持久化结果。

### 5.2 调用点身份

`arg_of`、`returns_to` 和低价值调用清理必须共享稳定的 callsite identity。优先级为：

1. Parser 或语义提供器生成的调用表达式身份；
2. 已有 callee target/relation identity 元数据；
3. 文件路径、表达式范围、callee 名称；
4. 仅当同一行只有一个调用时，允许降级为文件路径和行号。

禁止把当前源码包误写到 UNRS 占位目标中的 `PkgName` 作为否决已解析 callee 的依据。

在确认 ScanEngine 中 `arg_of` 的目标契约前，不批量改变其目标语义。若其含义是“实参所属调用”，目标跟随规范 callee；若其含义是“实参流向形参”，则应解析到 parameter，并单独保留调用归属信息。

### 5.3 有界类型传播

默认模式按需遍历以下白名单事实：

- `typed_as`；
- `instantiates`；
- 类型 `references`；
- 函数参数和返回类型；
- `returns_to`；
- 函数内直接赋值/写入关系；
- 明确的闭包 capture；
- 精确 import binding。

遍历必须满足：

- 最大深度有限，初始建议 4～8 层，通过测试确定；
- 记录 visited key，检测循环；
- 默认限制在函数或明确 capture 的词法边界内；
- 跨文件必须具有精确 import/export 或 callable return 证据；
- 多个不等价有效类型返回 `Ambiguous`；
- 搜索截断或证据不足返回 `Unresolved`，不能猜测；
- 对 `(nodeID, relation role, scope)` 缓存结果，避免对每条 UNRS 重复遍历。

### 5.4 full value flow 协作

两种模式共用同一解析入口和证据优先级：

```text
声明与调用点事实
→ 导入与显式类型
→ 有界局部类型传播
→ full value_flow（启用时）
```

full value flow 只追加跨赋值或跨过程证据。它不得覆盖更强的词法、导入和显式类型证据，也不得让默认模式下已确定的目标发生变化。

### 5.5 类型关系职责分离

以下关系可以共用“类型目标选择器”，但副作用必须分离：

- `typed_as`：关联声明类型，不维护继承索引；
- `instantiates`：关联构造类型，不维护继承索引；
- `type_candidate`：保留候选类型证据；
- `extends/implements`：关联父类型，并维护类型层次索引。

不能简单把 `typed_as` 和 `instantiates` 加入当前继承关系判断后统一调用 `setResolvedTypeRelation()`。

### 5.6 外部成员解析

成员调用或成员读取的目标选择顺序为：

1. 精确导入路径；
2. receiver 的显式声明类型；
3. receiver 的构造类型；
4. callable 返回类型；
5. 有界局部类型传播；
6. full value flow；
7. 唯一且作用域兼容的 method/member set；
8. 名称和参数数量候选，仅用于诊断。

已存在的标准库或依赖节点应直接复用，并将边设置为 `ResolutionExternal`。不得因为节点文件路径为空而排除外部目标。

### 5.7 规范化与去重

所有 Parser、Resolver 和语义提供器执行完成后运行规范化。重复判定至少包含：

```text
源语法事实 + 边类型 + 语义角色 + 规范目标
```

规则如下：

- NODE 目标且证据权威的边优先于同语义 UNRS 边；
- `reads`、`reads_config`、`writes` 和 `value_flow` 是不同角色，不按同位置误删；
- 已解析边必须清除不再适用的候选元数据；
- 低价值调用及其从属 `arg_of/returns_to` 根据 callsite identity 一并删除；
- 无法证明为同一语义事实时宁可保留，不做激进去重。

## 6. 必要的 Parser 修复

### 6.1 分组包级变量

Go Parser 必须为 `var (...)` 中的每个变量生成唯一 `KindVariable` 声明。以 `conf.DataSourceName` 为例：

```text
reads -> package variable declaration
writes/value_flow -> assignment/value occurrences
reads_config/reads_env -> config_key
```

Resolver 不应从 `config_key` 和多个赋值节点中选择一个作为读取目标。

### 6.2 闭包基础作用域

Parser 在默认模式也必须生成：

- closure owner；
- closure parameters/results；
- closure locals；
- 内部 reads/writes；
- 明确的 captures。

闭包内部首先查找自身词法声明，只有通过 capture 才能访问外层声明。full value flow 仅在此基础上增加传播边。

### 6.3 稳定 callsite identity

Parser 应为每个调用表达式生成稳定身份，支持同一行多个调用和嵌套调用。身份应由稳定源码位置或语法节点属性构成，不能依赖数据库自增 ID。

## 7. 多语言适配

公共 Resolver 负责：

- 有界图遍历；
- 调用点归一；
- 候选交集和唯一性判断；
- 作用域边界、缓存与循环检测；
- 使用现有解析状态提交决策。

语言能力层负责：

- import/require/use 等导入语义；
- 类型名称规范化；
- 构造表达式识别；
- method/member set 查询；
- builtin 类型与方法目录；
- 语言特有的作用域和可见性规则。

Go 的 `error.Error()` 应通过已有 builtin/catalog 机制建模。只有 receiver 被证明为 `error` 时才能解析，不能仅凭方法名确认。

## 8. 性能与可靠性

### 8.1 运行期索引

单次 Resolver 运行构建并复用以下索引：

- callsite → calls；
- node → type evidence；
- node → local assignments；
- callable → return types；
- import alias → package/symbol；
- type → methods/members。

不引入持久化任务队列。索引应按 ScopeID/WorkspaceID 隔离，并在本次解析结束后释放。

### 8.2 可靠性保护

- 每条传播边都验证 ScopeID、词法 owner 和可见性；
- 跨闭包只允许显式 capture；
- 跨文件只允许精确导入或导出绑定；
- 错误或过期的数据流不能升级为权威证据；
- 解析结果必须幂等，多次运行不产生新重复边；
- Resolver 出错时不得留下部分重定向和旧候选并存状态。

## 9. 分阶段实施

当前实施顺序调整为：先完成启用 Go Analysis 时的 UNRS 收敛和性能验证；默认不启用 Go Analysis 的纯 Parser 收敛作为后续阶段，避免同时改变语义提供器与 Parser 两条证据链。

阶段性验证必须使用相同 provider 参数生成前后数据库。已有的 LSP、Go Analysis 或混合 provider 数据库不能交叉作为数量基线。

### 阶段一：建立基线与契约

1. 保存 go-sec-code 72 条 UNRS 的关系、来源位置、候选和解析状态快照；
2. 增加 SQLite 分类回归测试；
3. 核查 ScanEngine 对 `arg_of`、`returns_to`、`reads/writes` 的查询语义；
4. 固定默认模式和 full value flow 模式的基础结果基线。

### 阶段二：调用点一致性

1. 引入或复用稳定 callsite identity；
2. 让 `arg_of/returns_to` 复用已解析 `calls`；
3. 修复低价值调用从属边清理；
4. 覆盖同一行多调用和嵌套调用测试。

预期处理当前 14 条 `arg_of`，同时避免误关联。

### 阶段三：普通类型引用

1. 抽取无继承副作用的类型目标选择；
2. 接入 `typed_as`、`instantiates` 和 `type_candidate`；
3. 复用精确 import binding 与已有外部类型节点；
4. 保持 `extends/implements` 的类型层次维护职责。

预期处理当前 35 条类型相关 UNRS。

### 阶段四：Parser 基础事实

1. 修复 Go 分组包级变量声明；
2. 修复闭包参数、局部变量、reads/writes 和 captures；
3. 增加稳定调用表达式身份；
4. 确保默认模式不依赖 full value flow。

预期处理当前 3 条包变量和 8 条闭包变量问题。

### 阶段五：有界类型传播与成员解析

1. 建立运行期证据索引；
2. 实现按需有限深度类型传播；
3. 接入外部成员 reads/writes/calls；
4. 接入 full value flow 附加证据；
5. 增加 Go builtin `error.Error()`。

### 阶段六：规范化与指标

1. 合并同语义的 UNRS/NODE 重复边；
2. 清理已解析边上的候选元数据；
3. 修复概览统计，使 endpoint 状态优先于候选元数据；
4. 重新索引 go-sec-code，逐条审计剩余 UNRS。

## 10. 测试设计

完整和跨文件 fixture 统一放在 `vulndemo`，模块测试通过明确路径引用。至少覆盖：

- Go 分组包级变量与多次赋值；
- 闭包参数、局部变量、capture 和变量遮蔽；
- 同一行多个调用与嵌套调用；
- `arg_of/returns_to` 跟随规范 callee；
- 低价值调用及从属边清理；
- 显式类型、构造类型、返回类型和局部赋值传播；
- 同名跨包类型和成员保持歧义或按导入准确区分；
- 标准库、依赖包和项目内目标分别设置正确状态；
- 默认模式与 full value flow 模式基础结果一致；
- full value flow 只增加可证明的解析；
- Resolver 重复运行保持幂等；
- ScanEngine 调用流和污点路径不回退。

测试断言应验证完整目标 ID、边类型、状态、证据和候选清理结果，不能只断言数量。

## 11. 验收标准

- go-sec-code 常规语言结构均生成可解析的规范节点；
- 已有权威 NODE 目标的同语义 UNRS 残留为 0；
- 已解析边上的候选元数据残留为 0；
- 错误跨函数、跨闭包或跨包解析为 0；
- `Ambiguous` 不因全局候选唯一而被错误升级；
- 默认模式可完成基础调用、类型和成员解析；
- full value flow 不改变默认模式已有确定目标，只增加新证据；
- ScanEngine 现有调用流和数据流搜索行为无回退；
- 概览统计与 SQLite 最终 endpoint 状态一致；
- 相关包测试、Workspace 编译和完整 go-sec-code 重建通过。

## 12. 预期效果

Resolver 的调用点分析、导入解析和有界类型传播预计可覆盖当前大部分“节点已存在但未关联”的 UNRS。Parser 的最小必要修复负责补齐包级变量、闭包绑定和 callsite identity。两者结合后，当前 72 条应主要转化为正确的 `Resolved/External`、被证明重复后删除，或在真实证据不足时保留为 `Ambiguous/Missing/Unresolved`。

最终衡量标准不是 UNRS 数量最低，而是在不增加错误解析的前提下，使常规场景获得稳定、可解释、可跨语言复用的解析结果。

## 13. 2026-09-15 实施收敛

最终流水线调整为：

```text
Parser
→ 基础索引
→ 轻量规范化
→ Resolver 第一次运行
→ UNRS 原因分类与 package 级请求收敛
→ 按需 Go Analysis
→ 同一 Resolver 完整重跑
→ 可选 LSP/full value flow 增强
→ 参数与数据流物化
→ 最终规范化
→ 指标统计
```

Go Analysis 的调度单位是 package，不是单条边。当前 Resolver 完整重跑只需秒级，因此暂不建设 edge 级依赖队列；先保证单调性、幂等性和覆盖完整性。LSP 作为可选补充来源，不作为 Go 离线索引基础正确性的必要条件。

第一次实施已完成以下收敛：

- 后语义阶段由类型专用 Pass 改为复用同一完整 Resolver；
- 调用点优先使用文件、行和列精确匹配；Provider 缺少列号时，仅在同行同名目标唯一时回退；
- 同行同名但存在多个不同目标时保持未解析；
- go-sec-code 在相同 Go Analysis 配置下由 126 条精确 UNRS 降至 52 条，其中 `typed_as` 24→0、`instantiates` 11→0、`arg_of` 54→15；
- 剩余 15 条 `arg_of` 全部来自测试文件，并对应仍未解析的测试调用，不属于 callsite 关联残留。

后续阶段应处理剩余生产关系：Go `error.Error()` 内建接口方法、包级分组变量声明、闭包词法声明，以及具有确定 receiver 类型的外部字段。无法由基础事实证明的动态成员必须继续保留现有 `Ambiguous` 或 `Unresolved` 状态。

## 14. 2026-09-15 阶段 1–5 验收结果

1. **Parser 基础事实**：分组包变量生成唯一声明节点；闭包生成参数、局部变量及正确 owner；默认模式不依赖 full value flow。
2. **UNRS 诊断分类**：复用现有 endpoint、ResolutionState、ResolverReason 和动态边标记，输出原因、语义提供器需求及文件集合，不引入第二套评分或状态。
3. **按需语义调度评估**：实测 Go Analysis 约 1.5 秒，完整 Resolver 重判约 54 毫秒；继续采用一次 package 批量加载，不引入逐边队列。
4. **Go Analysis 权威收敛**：支持闭包最内层 callable 归属、内部/外部对象 stub 唯一认领、外部字段、包变量、预声明 `error.Error()`、声明位置类型引用及测试包策略同步。
5. **规范化与指标**：语义确认清理候选集合，`arg_of` 跟随已确认调用，概览仅将实际 `UNRS::` endpoint 计为未解析或候选边。

严格验收显式包含测试文件。go-sec-code 在当前同配置可用基线 97 条精确 UNRS 上重建后为 0；最终 `calls/reads/writes/references/arg_of` 均无 UNRS。索引耗时多次稳定在约 6–10 秒，未引入 edge 级队列或 full value flow 依赖。

已解析 AST 低置信度边仍可保留候选证据，用于动态查询；这类边的 endpoint 已是 `NODE::`，不计入概览的未解析候选指标。LSP/Go Analysis 权威确认边不得保留候选集合和歧义原因。

## 15. 默认关闭 Go Analysis 的阶段 1–3 验收

执行顺序保持为 `Parser → 基础索引 → Fast Resolver → UNRS 分类`，不启用 Go Analysis、LSP、SCIP，也不要求 full value flow。

1. 基线审计：两次完整索引均产生 256 条精确 UNRS，集合差异为 0，证明问题可稳定复现。
2. 确定性目录收敛：补齐 go-sec-code 使用的 Go 标准库函数、factory 和固定签名；Resolver 同时接受精确 factory 与第三方函数目录证据。UNRS 由 256 降至 112。
3. 有界类型收敛：复用已有接收者声明、import path 和 factory 返回类型，只在 `(language, package, receiver, method, arity)` 与目录精确匹配时物化方法；补齐 Gin Context 与常用 Go 类型方法后，UNRS 降至 86。

该阶段共减少 170 条（66.4%）。接口方法、动态分派、缺失类型声明以及无法证明唯一目标的关系继续保留现有状态，不通过全局名称唯一或候选数量强制提升。重复验收使用 `script/analyze-go-sec-fast-unrs.ps1`。

## 16. 默认关闭 Go Analysis 的后续实施进度

1. Parser 门禁已恢复：函数内 `var` 统一为 `local`，闭包边重写迁移到 endpoint resolution 边界；Parser 全量 93 个包、3090 个测试通过。
2. 项目内导入值解析已采用声明优先规则，`conf.DataSourceName` 唯一关联包级 `variable`，不再把 config key 和赋值节点作为读取目标。
3. 现有 catalog schema 已扩展精确类型与字段，Resolver 可在显式 import 证据下物化标准库和第三方类型，不加载依赖函数体；`typed_as` 24 条和 `instantiates` 11 条均已收敛。
4. 默认关闭 Go Analysis 的 UNRS 当前稳定为 25，两次重建集合差异为 0；分类为 `calls=12`、`arg_of=3`、`reads=8`、`references=1`、`writes=1`。
5. 精确目录字段链和工厂链统一写入既有 `receiver_evidence=typed`，未放宽候选节点保护。
6. 基础类型环境支持“精确导入 API 调用返回值 → 左值 → 后续 receiver”的有界传播，默认关闭 full value flow 时同样生效。
7. `arg_of` 仅跟随同调用点已经解析的 `calls`；调用仍未解析时保持 UNRS。
8. 缺少包路径、receiver 类型或成员签名证明的动态 `Error`、`Close`、`String` 等调用继续保持 UNRS/候选状态。

剩余调用中已有多个唯一目录候选被现有 callable-kind 冲突规则拒绝。后续必须统一外部 method 节点和调用目标的 kind 规范化，并让 `arg_of` 跟随已确认调用目标；接口 `Error/Close` 等只有在静态接口类型可证明时才能收敛。

## 17. 默认关闭 Go Analysis 的阶段 1–7 完善验收

本轮继续遵循既定流水线，不新增任务队列、解析状态或评分模型：

1. **统一返回类型契约**：目录支持 `return_types` 位置数组，并保留 `return_type` 作为主返回类型表示；Parser 按现有 `return_position` 将每个结果槽绑定到对应左值，未知槽位不传播。
2. **轻量类型传播**：默认关闭 full value flow 时，传播范围限定为精确调用返回、直接左值、range 容器分量和字段链；数组、切片和 map 按语言槽位规则传播，未知容器保持未解析。
3. **接口与动态边界**：仅在静态类型为 Go 预声明 `error` 或精确目录接口时解析方法；未知 receiver 和动态分派继续使用现有 `Unresolved/Ambiguous` 状态。
4. **Catalog 边界**：标准库和第三方目录均要求精确 package、receiver、member 与 arity；第三方包级全局量必须具有显式 import 证据。目录不参与全局名称唯一升级。
5. **增量证据键**：类型与成员解析继续使用现有 import path、receiver type、symbol、return position 和 callsite identity；完整 Resolver 重跑仍为秒级，因此不引入 edge 级队列。
6. **跨语言边界**：`return_types` 是语言中立的目录事实；Go 的多返回赋值、range 槽位和预声明接口规则只存在于 Go Parser/适配层，公共 Resolver 只消费既有结构化证据。
7. **指标与验收**：最终状态继续以 endpoint 为准；精确解析清理候选元数据，并验证候选是 unresolved 的正交子集、重复索引结果一致。

go-sec-code 默认模式从稳定的 14 条 UNRS（`calls=8`、`reads=4`、`references=1`、`arg_of=1`）收敛为 0。逐条核查后的目标包括 `error.Error`、`net.IP.String`、`io.ReadCloser.Close`、`html/template.Template.Execute`、`archive/tar.Header.Name`、`net/http.Response.Body`、`gin.DebugMode` 和限定闭包参数 `net/http.Request`。两次完整重建的 UNRS 集合差异为 0；该结果不依赖 Go Analysis、LSP 或 full value flow。

## 18. 解析真值与模式一致性门禁

阶段 1–7 的最终验收不再以 UNRS 数量单独判定成功：

1. 对阶段 17 中原有 14 条 UNRS 建立完整目标契约，验证来源文件、行号、关系类型以及目标 kind、package、receiver type 和 symbol；`Request` 类型引用规范化后按 `typed_as(net/http.Request)` 验收。
2. 已确认目标必须清理候选证据；真实动态分派仍沿用现有 `Unresolved/Ambiguous` 状态，不因候选唯一而升级。
3. 默认模式产生的确定目标必须是 Go Analysis 和 full value flow 模式结果的子集；可选增强只能补充事实或数据流，不能改写 Fast Resolver 已确认目标。
4. Go Parser 的短变量类型事实按词法块选择，并在调用采集时固化可见 receiver 类型，避免跨函数同名变量和已退出内层块污染调用目标。
5. 多语言继续使用已有全语言索引回归；Go 的词法遮蔽、多返回槽位和 range 规则不进入公共 Resolver。

对应自动化门禁为 `TestIndexer_GoSecResolutionTruth`、`TestIndexer_GoResolutionModeMonotonicity`、`TestGoReceiverTypesDoNotLeakAcrossFunctions` 和 `TestGoReceiverTypesRespectBlockShadowing`。

## 19. 最终目标与调用接收者契约

1. 静态 `calls` 指向实际声明节点；目标节点 `TypeName` 表示声明接收者，边上的 `receiver_type` 表示调用现场静态接收者。
2. 接口、继承、嵌入或 trait 带来的运行时实现继续使用现有动态分派关系，不写入普通候选集合，也不复制静态 `calls`。
3. Go Analysis/LSP 只允许以更强证据进行兼容细化。节点种类、符号名和包身份必须保持一致；无法证明兼容时保留 Fast 结果。
4. 可信度继续由现有 `OriginScore`、`ResolutionState`、`ResolutionEvidence` 和候选证据表达，不新增持久化等级或数值评分。
5. Full Value Flow 只增加传播证据，不得改变已有精确目标。

## 20. 完善验收门禁

`script/verify-go-resolution-quality.ps1` 对 Fast 与 Go Analysis 数据库执行统一验收：

- UNRS endpoint 为零；
- 已解析目标不存在的悬空边为零；
- 权威解析边不残留目标选择候选；低置信度已解析边仍可保留审计候选证据；
- 同一调用点、同一符号的重复静态目标为零；
- Fast 目标被语义增强替换时，新目标必须是 LSP/编译器确认且保持 kind、name、package 身份。

go-sec-code 当前 Fast 与 Go Analysis 均满足上述门禁。唯一目标变化为 `io.ReadCloser.Close → io.Closer.Close`，属于编译器确认的方法实际声明归属细化。

语义 Provider 认领 Parser 边时按调用点列号、行号逐级匹配，每一级都必须唯一。缺失包元数据通过现有 Diagnostics 暴露。Base 与 Full Value Flow 的目标单调性已覆盖 Go、C#、Java、Python 和 TypeScript；语言适配器仍负责各自类型事实，公共 Resolver 不增加语言特判。

## 21. 剩余风险收敛实施

1. 解析统计以持久化 `ResolutionState` 为权威；仅当状态为 `unspecified` 时根据 canonical endpoint 推导。
2. `OriginScore` 只表达证据可信度，不用于判定 resolved、unresolved 或候选是否应清除。
3. 已解析边的普通候选属于目标选择残留；仅由现有 `dynamic_dispatch` 匹配证据构成的候选属于合法审计分支。
4. Go Analysis 以结构化计数暴露缺列、调用点歧义、receiver/owner/module/符号冲突和 package metadata 缺失。
5. C#、Java、Python、TypeScript 除模式单调性外，均验证具体调用点及目标 kind/name；后续语言继续由各提取器提供适合其语义的真值。
6. 性能继续使用 Resolver pass、semantic provider 和 Phase 3 现有 wall-clock 指标，不增加逐边计时或持久化队列。

实施中发现旧统计按 endpoint 得到 UNRS=0，但 Fast/Go Analysis 数据库分别存在 241/154 条 `ResolutionUnresolved + NODE` 矛盾记录。根因是部分 Resolver 重定向只替换 `Edge.To`，没有同步结构化状态。统一重定向和 Resolver 最终规范化现已修复该问题；重建后两种模式均为 unresolved=0，且不存在该矛盾组合。
