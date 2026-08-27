# Parser 问题分析 TODO

> 分析日期：2026-08-21  
> 范围：`parser` 子项目  
> 目的：区分已完成整改、仍存在的工程风险和语言能力缺口，避免历史问题与当前 TODO 混淆。

## 一、当前结论

核心稳定性、边基础契约和高风险路由来源约束已经完成，并通过普通、full、race 和 vet 检查。

仍不能视为全部完成，剩余问题主要集中在：

1. Tree-sitter/CGO 对象的所有权、错误传播和并发关闭契约仍不够明确。
2. 各语言在 Parser 本地事实提取能力上仍有差异；部分原先列出的跨文件、跨语言能力属于下游职责。
3. Registry 冲突处理、资源生命周期和部分公共 API 的行为契约仍需收紧。
4. 核心包和语言包测试覆盖率、各语言本地黄金样本及负向样本不足；跨语言集成样本属于下游验收。
5. 部分生产文件过大，存在重复流程和线性查找热点。

### Parser 职责边界

`parser` 的定位是“单文件解析 + 基于 `ParserContext` 的只读补充”。它只输出当前文件能够证明的节点、边和局部事实，不负责构建跨文件或跨语言的最终关系。

| 能力 | Parser 负责 | 下游负责 |
| --- | --- | --- |
| Contracts | 识别并输出本地契约观察值 | 契约匹配、冲突分析和全局关联 |
| Routes | 识别当前文件的路由注册、handler 名称和 `RouterFact` | 路由组合、跨文件 handler 解析和跨语言关联 |
| ParserContext | 使用模块、包名、路径别名等只读提示 | 构建全局上下文和最终符号解析 |

因此，“跨语言处理”“全局值流”“contracts 匹配”和“跨文件路由组合”不计入 Parser 的功能缺口，应在 `codeindex`、`graphrelations` 或 `semantic` 中单独跟踪。

## 二、已完成事项

- 修复 crashpool 失败计数、重启熔断、失效 worker 回收和并发关闭。
- 在 `ExtractPipeline` 最终阶段执行通用边契约校验。
- 对目标为 `route`/`router_fact` 的 `EdgeEmits` 增加来源专项校验，仅允许 File、Function、Method；不要求来源节点必须存在。
- 保留合法未解析函数/方法 ID 的精度；C# 无所属方法时跳过，Go/PHP 按既定语义回退到文件节点。
- 统一 C++ import 的本地声明目标与外部导入目标语义。
- 明确当前 slim/full 的实际注册范围为 12 个内置语义提取器，并同步注册常量、文档和回归测试。
- 增加 tsitter、prequery、ParseTree、PreparedQuery 的基础生命周期和 CGO 回归测试。
- 建立 12 种内置语言的 Parser 本地节点、边和阶段能力检查；下游跨文件能力不再计入 Parser 缺口。
- 确认 `Edge{...}`、`ToNode{...}`、`Node{...}` 字面量属于预期风格，不作为迁移问题；边目标仍必须遵循 `ToNode` 语义。

## 三、验证结果

- `go test ./...`：通过，2316 个测试、60 个包。
- `go test -tags full ./...`：通过，2316 个测试、60 个包。
- `go test -race ./...`：通过，2316 个测试、60 个包。
- `go vet ./...`：通过。
- `git diff --check`：通过。

Tree-sitter Swift 生成代码仍会产生第三方 C 编译警告，但未导致测试失败。测试通过不等于能力覆盖和生命周期契约已经完整。

## 四、问题分析明细

本章保留问题的证据、位置和详细验收背景；最终的剩余问题清单与执行顺序统一以第六章为准。

### P1：Parser 本地能力矩阵仍需补齐

原有矩阵混合了 Parser 本地事实和下游全局能力，不能直接把“局部值流覆盖差异”或“Contracts 0/12”判定为 Parser 缺陷。应先按责任层拆分：

| 能力 | Parser 当前责任 | 仍需补齐的 Parser 内容 | 下游责任 |
| --- | --- | --- | --- |
| 闭包 | 提取当前文件闭包节点和捕获边 | C 语言缺少完整闭包能力 | 跨文件闭包关系解析 |
| Contracts | 输出本地 route、SQL、config 等契约观察值 | 部分语言的局部契约识别仍不完整 | 契约匹配、冲突分析和全局关联 |
| Routes | 输出当前文件路由注册和 `RouterFact` | 各语言框架的本地识别覆盖仍不一致 | 路由组合、handler 解析和跨语言关联 |
| Framework、SQL、Pub/Sub、WebSocket、Config、Observability、Flags | 识别当前文件中的框架事实 | 仅部分语言具备完整局部提取 | 全局语义确认和跨文件关系 |

需要从 Parser 缺口中移除或单独标记的事项：

- 跨文件、跨语言路由处理；
- 全局值流和跨过程数据流；
- contracts 的 Provider/Consumer 匹配；
- 全局依赖、符号和跨仓库解析。

验收标准：

- 能力矩阵增加“责任层”列，区分 Parser、codeindex、graphrelations 和 semantic。
- 每种语言明确支持、部分支持和不支持的 Parser 本地阶段、节点、边及降级语义。
- 对“未支持”与“解析失败”使用不同结果状态，不能静默产生空结果。
- 每个 Parser 本地缺口都有对应的可执行测试；下游能力使用独立集成测试验收。
- 文档、注册表、能力探测和测试使用同一份 Parser 本地预期集合。

### P1：CGO/native 生命周期和错误契约仍不完整

重点位置：`tsitter/allocator_reset.go`、`tsitter/tsitter_parser.go`、`tsitter/tsitter_node.go`、`pipeline/parsetree.go`、`prequery/prequery.go`。

仍需解决：

- 全局 `ts_set_allocator` 重置依赖 Tree-sitter 版本和 CGO ABI 假设，尚未证明多次初始化、混用 grammar 和并发解析始终安全。
- `SetLanguage` 的底层错误传播需要明确，不能让 ABI 不匹配只在后续解析阶段表现为错误结果或崩溃。
- 无效、空值、已关闭的 Tree-sitter 节点句柄，各公开方法的行为尚未统一为明确的错误、零值或安全跳过。
- ParseTree 的 `Acquire`、`Release`、`Tree`、`Close` 并发顺序仍依赖调用方遵守约定，所有权和关闭责任需要写入 API 契约并由测试固定。
- PreparedQuery 已有基础 Close 测试，但 handler、Registry、Extractor 之间的拥有者和释放责任仍未统一。

验收标准：

- 明确 Parser、Tree、Node、Query、PreparedQuery 的拥有者、借用关系和关闭顺序。
- 增加 ABI 错误、无效句柄、重复关闭、并发关闭和关闭后访问测试。
- 在 `-race` 下覆盖 ParseTree、PreparedQuery、Registry 的完整生命周期。
- 对 native 错误返回统一 Go error，禁止静默吞错。

### P2：Registry 冲突和公共 API 行为仍需收紧

位置：`tsmgr/registry.go`。

- `Register` 遇到重复语言、扩展名或名称映射时仍采用静默覆盖，调用方无法知道发生冲突。
- 替换 extractor 时虽然会尝试关闭旧对象，但扩展名和名称映射的清理、覆盖优先级和失败处理没有形成完整契约。
- Registry 的注册、查找、关闭并发边界需要进一步明确；当前 Close 约定要求调用方先停止所有提取任务。

验收标准：

- 冲突策略明确为拒绝、显式替换或优先级覆盖，并提供可观察的错误结果。
- 替换 extractor 时同步清理旧映射，Close 失败不能被静默吞掉。
- 补充重复注册、映射冲突、替换释放和并发 Close/Lookup 测试。

### P2：测试覆盖率和语言内样本仍不足

当前规范目标是核心包和语言包覆盖率至少 90%，但已有基线仍低于该目标：

| 包 | 上次记录基线 |
| --- | ---: |
| `pipeline` | 74.4% |
| `prequery` | 44.7% |
| `memstore` | 64.8% |
| `tsemitter` | 67.2% |
| `basetypes` | 76.6% |
| `crashpool` | 79.4% |
| 各语言包 | 约 63.1%～75.8% |

这些数字需要在代码稳定后重新生成，当前仅作为整改基线。

缺口包括：

- 每种语言统一的节点、边、阶段黄金样本和负向样本不完整。
- CGO allocator、ABI 错误、无效节点和释放顺序的异常分支不足。
- Registry、ParseTree、PreparedQuery 的公共接口边界、零值、重复关闭和错误分支覆盖不足。
- 路由专项校验已覆盖通用契约，但仍需持续扩展到各语言的所有框架入口。
- 缺少针对大文件、深层嵌套和高节点数场景的性能基准。

### P2：代码规模、重复流程和性能热点

已知超出 400 行约束的生产文件包括：

- `languages/gosqlutils/sql_utils.go`
- `pipeline/handler.go`
- `languages/rust/dataflow_expr.go`
- `direct/mybatis/extractor.go`

多个包的手写生产文件数量也超过 15 个，应按业务能力拆分，而不是继续增加 `helper`/`util` 文件。

仍需关注：

- 各语言 handler 重复初始化 facts、value-flow 候选集、函数体索引和 materialize 流程。
- 各语言 extractor 重复提供默认构造和带 options 构造函数。
- `NodeEmitter.FindNodeID`、`HasNode` 对节点集合线性扫描，可能成为大文件解析热点。
- 公共流程抽取需要以行为契约和基准测试为前提，避免为消除表面重复而引入复杂抽象。

验收标准：

- 超大文件按职责拆分，文件和包规模回到规范范围。
- 重复流程抽取后，所有语言回归测试和能力矩阵测试保持通过。
- 为节点查找建立索引或证明线性扫描可接受，并提供基准数据。

## 五、暂不作为问题的约束

- 不要求所有边来源都存在于当前文件节点集合；跨文件或未解析目标可以保留为合法事实。
- 不将所有 `EdgeEmits` 收紧为 File/Function/Method；该限制只适用于 route/router_fact 目标。
- `funcRangeIndex.FindEnclosingFunc` 仍是作用域定位 API，不因新增来源规范化函数而弃用。
- 直接使用 `Edge{...}`、`ToNode{...}`、`Node{...}` 不需要迁移；仅检查边目标是否通过 `ToNode` 语义生成。

## 六、剩余问题与后续执行顺序

以下清单是当前 Parser 范围内仍未闭环的问题；跨文件、跨语言组合以及全局 Provider/Consumer 匹配不纳入本清单。

### P1：CGO/native 生命周期与错误契约

- 明确 Parser、Tree、Node、Query、PreparedQuery 的所有权、借用关系和关闭顺序。
- 统一无效句柄、重复关闭、关闭后访问、ABI 不匹配和 native 错误的 Go 层行为。
- 在并发解析和 `-race` 场景下验证 ParseTree、PreparedQuery、Registry 的完整生命周期。

验收：补齐生命周期/异常分支测试，所有 native 错误都转为可检查的 Go error，不静默吞错。

### P1：Parser 本地语言能力缺口

- 以责任层矩阵为准，补齐各语言当前文件内的 Contracts、Routes、Framework、SQL、Pub/Sub、WebSocket、Config、Observability、Flags 等事实提取。
- 明确每种语言的支持、部分支持、不支持和降级状态；区分“未支持”和“解析失败”。
- 为每个本地缺口增加正向、负向和边界回归测试。

验收：能力矩阵、注册表、能力探测和测试使用同一份 Parser 本地预期集合；跨文件、跨语言能力放在下游集成测试中。

### P2：Registry 与公共 API 契约

- 明确重复语言、扩展名和名称映射的冲突策略，并返回可观察错误。
- 完善 extractor 替换时的映射清理、释放失败处理和覆盖优先级。
- 补充注册、查找、替换、关闭并发边界测试。

### P2：测试基线与性能

- 重新生成核心包和语言包覆盖率基线，持续补齐语言黄金样本、负向样本和 CGO 异常分支。
- 增加大文件、深层嵌套和高节点数场景的性能基准。
- 评估 `NodeEmitter.FindNodeID`、`HasNode` 的线性查找是否需要索引，并以基准数据决定。

### P2：代码规模、重复流程与接口统一性

- 拆分超出 400 行约束的生产文件，保持按职责组织，而不是继续堆叠通用 helper。
- 抽取各语言重复的初始化、facts、value-flow 和构造流程，但必须保持现有行为契约。
- 统一 extractor 构造函数、阶段能力声明和错误处理风格。

### 执行顺序

1. 先固化 CGO/native、ParseTree、PreparedQuery 和 Registry 的生命周期契约。
2. 再补齐 Parser 本地能力矩阵中的 Contracts、Routes 和专项语义缺口。
3. 同步补充回归测试、覆盖率基线和性能基准。
4. 最后处理文件拆分、重复流程和公共接口统一。

### 详细实施方案：CGO/native、ParseTree、PreparedQuery 与 Registry

本方案用于执行第六章第一个 P1 项，目标是先固定所有权和关闭行为，再处理性能与 API 简化。除非验收发现现有签名无法表达错误状态，否则优先保持现有公开 API 兼容。

#### 1. 统一资源状态和所有权

所有 native 资源统一采用以下状态模型：

```text
Open -> Closing -> Closed
```

| 对象 | 创建者/所有者 | 释放责任 | 关闭后行为 |
| --- | --- | --- | --- |
| `tsitter.Parser` | `prequery` 或直接调用方 | 创建者调用 `Close` | `SetLanguage`/解析返回可检查错误 |
| `tsitter.Tree` | 解析调用方 | 解析调用方调用 `Close` | 访问返回 nil 或安全零值 |
| `ParseTree` | `ExtractionResult` 持有 | indexer 或结果消费者调用 `Release`/`Close` | 查询方法返回零值，不访问 native 指针 |
| `PreparedQuery` | 各语言 Extractor | Extractor/Registry 关闭时调用 `Close` | 查询返回空结果，不 panic |
| `Registry` | Registry 本身 | 调用方停止任务后调用 `Close` | 查找失败；注册返回关闭错误 |

统一规则：

- `Close`、`Release` 必须幂等，重复调用不得 double free。
- 关闭后不能重新打开，也不能把已关闭的 native 指针重新放回对象。
- native 错误必须转换为 Go `error`；不能用空结果掩盖 ABI 或生命周期错误。
- 借用关系必须短于所有者生命周期；借用者不能在 owner 关闭后继续使用对象。
- 暂不允许 Registry 在活跃 `Extract` 期间关闭 extractor；若未来需要支持该场景，再增加 lease/ref-count API。

#### 2. 阶段一：固定 `tsitter` 的 native 契约

重点文件：`tsitter/tsitter_parser.go`、`tsitter/tsitter_tree.go`、`tsitter/tsitter_query.go`、`tsitter/allocator_reset.go`。

实施内容：

1. 为 `Parser` 明确 `NewParser -> SetLanguage -> Parse/ParseCtx -> Reset -> Close` 的合法状态转换。
2. `SetLanguage`、解析和查询在 parser/tree 已关闭时返回明确错误或安全零值。
3. 检查 `Tree.Inner()`、`Node.Inner()` 返回裸 native 指针的使用范围，禁止跨越 `Close`；必要时增加包内受控访问函数。
4. 检查全局 `ts_set_allocator` 初始化和重置逻辑，确保多次初始化、混用 grammar、并发创建 parser 不产生数据竞争或 ABI 错误。
5. 对重复关闭、关闭后访问、空 language、空 tree、解析取消和 ABI 错误补充测试。

#### 3. 阶段二：固定 `ParseTree` 的引用和借用关系

重点文件：`pipeline/parsetree.go`、`basetypes/parse_tree_iface.go`、`pipeline/handler.go`。

实施内容：

1. 保持初始引用计数为 1，并明确 `ExtractionResult.Tree` 是唯一初始 owner。
2. 明确 `Acquire` 失败时的行为；若现有无返回值接口不足以表达失败，先增加内部安全访问函数，再评估公开接口变更。
3. 评估 `Tree()` 返回裸 `*tsitter.Tree` 的竞态风险，优先增加 `WithTree(func(*tsitter.Tree) error)` 或等价的受控访问方式。
4. 明确 `Source()` 是借用调用方切片还是拥有副本；若调用方可能复用输入缓冲区，则在构造时复制或在文档中禁止修改。
5. 固定 `HasParseErrors`、`CountParseErrors` 在 nil、关闭和空 tree 状态下返回零值的行为。
6. 保证 Pipeline 完成后只由结果消费者释放 ParseTree，语言 handler 不得提前关闭它。

#### 4. 阶段三：固定 `PreparedQuery` 的并发关闭

重点文件：`prequery/prequery.go`、`prequery/pool.go`、`prequery/lifecycle_test.go`。

实施内容：

1. `NewPreparedQuery` 成功后由 Extractor 持有，构造失败不得泄漏半初始化 query。
2. `RunPrepared` 在 query 为 nil 或已关闭时返回空结果；不得触碰 `pq.q`。
3. `RunPrepared` 的读锁覆盖整个 native query 执行和 capture 复制过程，`Close` 必须等待活跃查询退出。
4. `captureName` 不得在 query 关闭后回退访问 `pq.q`；capture name 缓存异常时返回安全值或明确错误。
5. 保证 cursor 归还 pool 前所有 capture 内容已经复制，结果不能依赖 cursor 的复用缓冲区。
6. 明确 `RunQuery` 临时 query 的创建、执行和 `defer Close` 责任，禁止把临时 query 暴露给外部。

#### 5. 阶段四：固定 Registry 的并发和拥有关系

重点文件：`tsmgr/registry.go`、`tsmgr/lifecycle_test.go`、`tsmgr/registry_test.go`。

实施内容：

1. 为 `extractors`、`extMap`、`nameMap` 和 Registry 状态增加 `sync.RWMutex` 保护。
2. 明确 `Register` 的冲突策略：重复语言、扩展名或文件名默认返回错误；显式替换必须一次性更新所有映射。
3. 替换 extractor 时，先构造新映射并完成校验，再切换 Registry 状态，最后关闭旧 extractor，避免半更新状态。
4. `Close` 标记 Registry 为 closed，阻止后续注册；关闭 extractor 时收集并返回第一个错误，不静默丢弃。
5. 查找返回的是 borrowed extractor；调用方必须在 Registry 关闭前完成 Extract。需要支持并发关闭时，另行设计 `Acquire/Release` lease，不在本阶段隐式实现。
6. 重复 `Close` 必须幂等，不能重复关闭同一个 extractor。

#### 6. 阶段五：测试和验收顺序

按以下顺序增加测试，避免一次性修改所有生命周期代码：

1. `tsitter`：关闭后 `SetLanguage`/Parse、空 language、重复 Close、取消解析、grammar 混用。
2. `ParseTree`：Acquire/Release 平衡、重复 Release、并发 Release、关闭后访问、结果消费者释放。
3. `PreparedQuery`：重复 Close、关闭后 RunPrepared、并发 RunPrepared/Close、capture 复制和 `-race`。
4. `Registry`：重复注册、扩展名冲突、替换释放、Close 错误传播、并发 Lookup/Register/Close。
5. 运行 `go test ./...`、`go test -tags full ./...`、`go test -race ./...` 和 `go vet ./...`。

完成标准：所有公开资源都有单一 owner、明确借用边界和幂等关闭行为；关闭后不再访问 native 指针；异常路径返回可检查错误；普通、full、race 和 CGO 生命周期测试全部通过。
## 2026-08-28 第一阶段修复状态

- 已在 `fix/parser-compliance` worktree 完成 Registry 并发保护、重复注册/映射冲突校验、显式 `Replace` 和幂等 `Close`。
- 已串行化 Tree-sitter Parser 的 native 操作；ParseTree 改为持有源码副本，并提供 `WithTree` 受控访问。
- 本阶段通过默认构建、`full` 构建、定向 race 测试和 `go vet`；其余文件超限、覆盖率和 parser/codeindex 边界问题继续按后续阶段处理。

## 2026-08-28 第二阶段修复状态

- Query/Tree native 指针已提供受锁保护的回调访问，prequery 查询路径不再直接持有裸 Query 指针。
- MyBatis 已纳入内置能力契约测试；Registry、ParseTree、Tree-sitter wrapper 和 prequery 的边界测试已补齐。
- 非测试 Go 注释已统一为英文；共享 `vulndemo` fixture 改为 worktree 可移植定位，测试 JSON 改写入临时目录并处理全部错误。
- 受影响公共包覆盖率已达到 80% 以上；语言实现和 `basetypes` 的整体覆盖率仍受历史大体量分支影响，后续需按语言逐包补齐。

## 2026-08-28 后续实施状态

- 已增加可重复执行的 `check_spec.ps1`，覆盖类型常量、ToNode 目标、测试路径、边界依赖和规模限制检查。
- 已为全部 Tree-sitter grammar wrapper 增加 `GetLanguage` 契约测试。
- 规模重构前先提交本阶段成果；随后按职责拆分超限生产文件和超限包，并以全量测试作为回退验证点。

- 已完成超限生产文件拆分，文件规模检查已通过；包级文件数量迁移仍需按稳定职责边界逐包执行，当前检查会明确报告剩余超限包。
