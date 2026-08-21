# Parser 问题分析与 TODO

> 分析日期：2026-08-21  
> 范围：`parser` 子项目  
> 说明：本文档记录静态代码审查、实施变更和测试结果。

## 实施状态（2026-08-21）

- [x] crashpool 失败计数、重启熔断和并发关闭。
- [x] ExtractPipeline 最终阶段的边契约校验。
- [x] slim/full 实际语义提取器范围、README 和精确回归测试。
- [x] tsitter、prequery、ParseTree、PreparedQuery 生命周期保护与 CGO 回归测试。
- [x] 11 种语言的节点/边/阶段能力矩阵测试。
- [x] 确认直接 `Edge{...}`、`ToNode{...}`、`Node{...}` 结构体字面量属于预期风格，不作为迁移问题。

## 一、验证结果

- `go test ./...`：通过。
- `go test -race ./...`：通过；Tree-sitter Swift 生成代码存在第三方 C 编译警告。
- `go test -tags full ./...`：通过。
- `go vet ./...`：通过。
- 测试通过不代表功能覆盖完整，尤其是语言能力矩阵、CGO 生命周期、崩溃池异常恢复和节点边语义约束仍有缺口。

## 二、优先级问题

### P1：崩溃池熔断计数未递增，熔断逻辑实际不生效

位置：[`parser/crashpool/pool.go`](../crashpool/pool.go:55)

- `consecutiveFailures` 只有 `Load` 和成功后的 `Store(0)`，没有失败路径上的 `Add(1)`。
- 因此 `maxConsecutiveFailures` 判断无法达到，连续拉起失败时不会触发熔断。
- `replace` 在检查阈值前已经调用 `spawn`，即使补上计数，也可能多拉起一个 worker。
- 拉起失败时，已失效的 worker 会再次放回 `free` channel，后续任务可能反复命中同一个失效 worker。

建议：

- 统一在 `spawn` 失败路径递增计数，并在成功拉起后清零。
- 在尝试拉起前检查熔断阈值。
- 拉起失败时不要把已失效 worker 放回空闲队列。
- 增加“连续拉起失败、达到阈值、恢复成功”的表驱动测试。

### P1：边契约校验未接入生产流程（已修复）

项目允许直接使用 `Edge{...}`、`ToNode{...}` 和 `Node{...}` 构造图对象；这不是需要迁移的代码问题。

原问题是生产流水线只执行边去重，没有统一执行已有的
`ValidateEdgeSemanticContract`。当前已在 `ExtractPipeline` 最终阶段接入校验，并补充非法边回归测试。

后续只需继续补充每种边类型的端点 kind、方向、scope 和重复边测试，不要求改写结构体字面量。

### P1：语言注册表的声明与实际能力不一致

位置：[`parser/tsmgr/registry.go`](../tsmgr/registry.go:131)

- `register_languages_slim.go` 和 `register_languages_full.go` 实际注册内容相同，均为 11 个主要语言加 MyBatis。
- `tsitter` 下存在更多 grammar 目录，但没有对应的 extractor 注册。
- 注册表注释和 README 宣称支持约 44、264+ 或 100+ 语言，与实际注册数量不一致。
- `totals_test.go` 只断言语言数不少于 11，无法发现某个既有语言被意外移除。

建议：

- 明确“grammar 支持”和“语义 extractor 支持”的边界，统一 README、注释和实际注册表。
- full build tag 要么注册额外语言，要么删除误导性描述。
- 测试应断言完整的预期语言集合，而不是只检查下限。

### P2：阶段接口分发存在重复实现，容易产生接口漂移

位置：[`parser/pipeline/stage_runner.go`](../pipeline/stage_runner.go:10)、[`parser/pipeline/handler.go`](../pipeline/handler.go:169)

- 阶段执行和 `supportsStage` 分别维护大量类型断言。
- 新增一个可选阶段时，需要修改多个位置，存在“声明支持但未执行”或“可执行但未被识别”的风险。

建议：使用集中式 stage descriptor/dispatch 表，统一维护阶段名称、接口、执行函数和能力检测。

### P2：可选分析能力跨语言不一致，部分接口没有实现

当前扫描结果：

| 能力 | 实现情况 |
| --- | ---: |
| 结构事实、基础值流、完整值流、调用 | 11/11 |
| 闭包 | 10/11，C 缺失 |
| framework | 10/11 |
| API flow | 1/11，仅 Go |
| contracts | 0/11 |
| SQL、Pub/Sub、Routes、WebSocket、Config、Observability、Flags | 仅部分语言 |

已有能力矩阵还记录了 TypeScript 的 `returns_to`/`value_flow`、Rust 闭包、泛型约束、读写集合及部分参数边 ID 等跨语言差异。

建议：

- 为每个可选接口定义能力契约、缺省行为和“不支持”语义。
- 增加跨语言同构 fixture，至少覆盖节点、调用、参数、返回值、读写和边方向。
- 将能力矩阵纳入测试或生成，避免文档与代码长期漂移。

## 三、CGO、内存与生命周期风险

### P2：全局替换 Tree-sitter allocator，集成风险较高

位置：[`parser/tsitter/allocator_reset.go`](../tsitter/allocator_reset.go:31)

包初始化阶段调用全局 `ts_set_allocator(0, 0, 0, 0)`。该操作依赖 Tree-sitter 版本和 CGO ABI 的假设，当前缺少直接回归测试。应确认：

- 多次初始化和不同 grammar 混用时 allocator 是否稳定。
- 解析期间是否可能与其他 native 调用并发冲突。
- 失败或退出路径是否存在 native 资源泄漏。

### P2：`SetLanguage` 忽略底层错误

位置：[`parser/tsitter/tsitter_parser.go`](../tsitter/tsitter_parser.go:30)

底层 `SetLanguage` 的返回错误被丢弃。语言 ABI 不匹配或 native 对象无效时，调用方无法获得明确错误，可能在后续解析阶段才表现为错误结果或崩溃。

### P2：Tree-sitter 节点 API 对无效节点缺少统一保护

位置：[`parser/tsitter/tsitter_node.go`](../tsitter/tsitter_node.go:1)

多个公开方法直接解引用内部节点；零值、关闭后的节点或失效句柄可能触发 panic。需要明确节点句柄的生命周期契约，并决定采用错误返回、零值返回还是显式 panic。

### P2：ParseTree 生命周期并发契约脆弱

位置：[`parser/pipeline/parsetree.go`](../pipeline/parsetree.go:10)

`Acquire`、`Release`、`Tree` 对关闭时序有约束，但没有完整的关闭状态同步；并发调用者若未遵守文档契约，可能出现 use-after-close 或数据竞争风险。建议增加并发生命周期测试，并考虑将所有权和关闭责任改为更明确的 API。

### P3：PreparedQuery 缺少显式生命周期管理

语言 handler 会长期持有 `*prequery.PreparedQuery`，当前没有统一的 handler close 接口。若 Registry/Extractor 被反复创建，native query 资源可能只能等待进程结束回收。需要确认对象是否设计为进程级缓存，并补充明确的 Close/释放策略。

## 四、节点、边和接口一致性

- 生产路径目前执行边去重，但没有统一执行 `ValidateEdgeSemanticContract`。
- `ToNode` 使用不统一，容易造成边端点类型、方向和作用域不一致。
- `SupportedLanguages()` 直接遍历 map，返回顺序不稳定，作为公共 API 时会导致输出和测试不确定。
- `Register()` 对重复语言、扩展名和名称映射静默覆盖，且没有返回冲突错误。
- 扩展名匹配和语言检测缺少统一大小写归一化策略。

## 五、测试覆盖问题

语言解析器包编写规范要求覆盖率达到 90%；当前主要包覆盖率仍明显不足：

- `pipeline` 74.4%
- `prequery` 44.7%
- `memstore` 64.8%
- `tsemitter` 67.2%
- `basetypes` 76.6%
- `crashpool` 79.4%
- 各语言包约 63.1%～75.8%
- `tsitter` 和 grammar 适配包没有测试文件

已有测试覆盖了正常解析、panic 隔离、context、节点边语义 fixture 和部分多语言场景，但仍缺少：

- CGO allocator、语言 ABI 错误、无效节点和释放顺序。
- crashpool 拉起失败、熔断、恢复、Close 期间提交任务。
- 所有公开接口的边界值、零值和错误分支。
- 每种语言统一的节点/边黄金样本和负向样本。
- `-race` 下的 ParseTree、Registry、PreparedQuery 生命周期场景。

## 六、代码优雅、重复代码和规模

### 规模超出项目约束

超过 400 行的生产代码包括：

- `languages/gosqlutils/sql_utils.go`：401 行
- `pipeline/handler.go`：403 行
- `languages/rust/dataflow_expr.go`：411 行
- `direct/mybatis/extractor.go`：581 行

手写生产文件超过 15 个的包包括 `basetypes`、`languages/golang`、`langutils`、`typescript`、`java`、`python` 等。建议按业务能力拆分，而不是继续增加 `helper/util` 文件。

### 重复代码和可维护性问题

- 各语言 handler 重复读取 `ctx.Facts`、初始化 value-flow 候选集、建立函数体索引和 materialize facts。
- 各语言 extractor 重复提供 `NewXExtractor` 与 `NewXExtractorWithOptions` 构造函数。
- `NodeEmitter.TryAddID` 与 `TryAdd` 逻辑高度相似。
- `cpp/imports.go` 已出现关于 `containsEdge` 重复逻辑的 TODO。
- `prequery/prequery.go` 存在重复注释。
- `NodeEmitter.FindNodeID`/`HasNode` 线性扫描节点集合，可能成为大文件解析的性能热点，应通过基准测试确认。

建议优先抽取跨语言真正稳定的公共流程；语言特有规则继续留在语言包内，避免为了消除表面重复而引入复杂抽象。

## 七、推荐整改顺序

1. 修复 crashpool 失败计数、失效 worker 回收和 Close 竞态，并补充故障注入测试。
2. 统一 `ToNode` 和边语义校验，建立生产路径上的节点边不变量。
3. 校准语言注册表、README、build tag 和能力矩阵，补充完整集合测试。
4. 统一 pipeline stage dispatch，消除接口分发重复和能力漂移。
5. 明确 CGO/native 对象、节点、ParseTree、PreparedQuery 的所有权与释放契约。
6. 按核心包和语言包补齐测试，目标覆盖率至少 90%，并增加跨语言黄金样本、负向样本和基准测试。
7. 最后进行公共流程去重和超大文件拆分，避免在行为契约尚未稳定前进行大规模重构。
