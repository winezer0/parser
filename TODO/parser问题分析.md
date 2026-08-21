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
| API flow | 当前文件内可直接证明的值流和调用事实 | 跨文件、跨过程、跨语言传播 |
| Contracts | 识别并输出本地契约观察值 | 契约匹配、冲突分析和全局关联 |
| Routes | 识别当前文件的路由注册、handler 名称和 `RouterFact` | 路由组合、跨文件 handler 解析和跨语言关联 |
| ParserContext | 使用模块、包名、路径别名等只读提示 | 构建全局上下文和最终符号解析 |

因此，“跨语言处理”“全局 API flow”“contracts 匹配”和“跨文件路由组合”不计入 Parser 的功能缺口，应在 `codeindex`、`graphrelations` 或 `semantic` 中单独跟踪。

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

- `go test ./...`：通过，2323 个测试、60 个包。
- `go test -tags full ./...`：通过，2323 个测试、60 个包。
- `go test -race ./...`：通过，2323 个测试、60 个包。
- `go vet ./...`：通过。
- `git diff --check`：通过。

Tree-sitter Swift 生成代码仍会产生第三方 C 编译警告，但未导致测试失败。测试通过不等于能力覆盖和生命周期契约已经完整。

## 四、仍存在的问题

### P1：Parser 本地能力矩阵仍需补齐

原有矩阵混合了 Parser 本地事实和下游全局能力，不能直接把“API flow 仅 Go”或“Contracts 0/12”判定为 Parser 缺陷。应先按责任层拆分：

| 能力 | Parser 当前责任 | 仍需补齐的 Parser 内容 | 下游责任 |
| --- | --- | --- | --- |
| 闭包 | 提取当前文件闭包节点和捕获边 | C 语言缺少完整闭包能力 | 跨文件闭包关系解析 |
| API flow | 输出当前文件内可证明的值流/调用事实 | 各语言局部事实覆盖仍不一致 | 跨过程、跨文件、跨语言传播 |
| Contracts | 输出本地 route、SQL、config 等契约观察值 | 部分语言的局部契约识别仍不完整 | 契约匹配、冲突分析和全局关联 |
| Routes | 输出当前文件路由注册和 `RouterFact` | 各语言框架的本地识别覆盖仍不一致 | 路由组合、handler 解析和跨语言关联 |
| Framework、SQL、Pub/Sub、WebSocket、Config、Observability、Flags | 识别当前文件中的框架事实 | 仅部分语言具备完整局部提取 | 全局语义确认和跨文件关系 |

需要从 Parser 缺口中移除或单独标记的事项：

- 跨文件、跨语言路由处理；
- 全局 API flow 和跨过程数据流；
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

## 六、推荐后续顺序

1. 固化 CGO/native、ParseTree 和 PreparedQuery 的所有权及错误契约。
2. 补齐语言能力矩阵中的真实功能缺口，优先处理 API flow、contracts 和跨语言路由能力。
3. 完善 Registry 冲突、替换和并发关闭行为。
4. 重新生成覆盖率基线，补充各语言本地黄金样本、负向样本和生命周期异常测试；跨语言样本放在下游集成测试中。
5. 最后拆分超大文件、抽取稳定公共流程并优化节点查找性能。
