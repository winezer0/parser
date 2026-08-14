# Parser Performance Optimization Backlog

本文档整理 parser 全量索引中的性能问题、已完成的优化、后续实施顺序和验收标准。当前范围是全量索引；暂不考虑增量索引。

## 1. 状态说明

- `[已完成]`：代码已实现，并有定向测试或实测依据。
- `[部分实施]`：局部语言或局部路径已优化，但公共方案尚未完成。
- `[待实施]`：已定位问题，尚未修改代码。
- `[待验证]`：代码已有实现，但缺少足够的跨语言、大项目或重复基准数据。

## 2. 已确认的性能事实

### 2.1 Parser 侧

- `[已完成]` Go `BaseValueFlow` 已建立函数起始行到函数体的索引，避免每个函数从 AST 根重复查找函数体。
- `[已完成]` `FlowFactCache.Rebuild` 延迟到确实执行 `FullValueFlow` 且没有已收集事实时，避免无用的全量边扫描。
- `[已完成]` 调用事实已按 caller、callee 和 source line 建立索引，减少调用合并和 FullValueFlow 抑制查询的线性扫描。
- `[已完成]` FullValueFlow 已支持候选函数、边数、遍历、扇出、圈复杂度和循环深度等预算控制；预算参数仍需要基于大项目重新校准。
- `[部分实施]` 已增加 11 种语言的小 fixture 重复 benchmark，并报告 `ns/op` 与 allocations；仍未覆盖多个项目规模、P50/P95 墙钟时间和峰值内存。

### 2.2 Codeindex 持久化侧

已有一次全量索引实测显示，`drain_shadow` 是明显的端到端瓶颈：

| 项目 | prepared statement 基线 | 动态多值 INSERT 实验 |
| --- | ---: | ---: |
| `drain_shadow` | 约 23.3 s | 约 75.7 s |
| 节点写入 | 约 6.9 s | 约 26.8 s |
| 边写入 | 约 11.0 s | 约 44.1 s |
| 事务提交 | 约 5.0 s | 约 4.2 s |
| 生成规模 | 43,462 nodes / 149,235 edges | 结果数量一致 |

结论：动态拼接大 SQL 在当前 SQLite provider 上明显增加解析、编译和参数绑定开销，不能作为优化方向。后续应围绕 prepared statement、事务边界、索引维护和批量大小做可控实验。

## 3. 各语言 BaseValueFlow 热点

| 语言 | 主要问题 | 当前判断 | 优先级 |
| --- | --- | --- | --- |
| Java | `emitJavaDataflow` 对每个函数范围重新遍历完整 AST；函数 owner receiver 也线性扫描结果节点 | 最明确的跨语言 AST 重复扫描 | P0 |
| Go | BaseValueFlow 的函数体查找已索引；闭包阶段和部分 owner/receiver 查询仍有重复扫描 | 局部完成 | P1 |
| C | `seedCParams` 对每个参数扫描全部节点，并在候选参数中继续扫描全部边确认 `param_of` | 可能达到参数数乘以节点/边数 | P0 |
| C++ | owner receiver、参数节点和字段/方法绑定存在结果节点线性查找；类型解析会重复读取局部环境 | 需要按 owner 建索引 | P1 |
| C# | 参数节点、receiver 和字段查询仍有多处结果节点扫描 | 与 C++ 同类 | P1 |
| JavaScript | owner receiver、参数节点和部分字段/receiver 解析重复访问结果节点 | 字段索引已有，owner/参数索引不足 | P1 |
| TypeScript | owner receiver、参数节点和字段解析存在重复结果扫描 | 字段索引已有，owner/参数索引不足 | P1 |
| Kotlin | owner receiver、参数节点、字段和调用 receiver 查询可能重复扫描 | 需要复用文件级索引 | P1 |
| PHP | owner/receiver 查找和调用位置到函数的范围查找为线性扫描 | 文件较大时累计明显 | P1 |
| Python | owner/receiver 查找和调用位置到函数的范围查找为线性扫描 | 文件较大时累计明显 | P1 |
| Rust | BaseValueFlow 结构相对清晰，主要问题是函数范围和 receiver 查询没有统一索引 | 优先级低于 Java/C | P2 |

### 3.1 通用复杂度问题

1. `langutils.FindEnclosingFunc` 当前遍历全部函数范围，并选择最内层函数。每个调用、读写、路由或数据流事件都可能触发一次，累计复杂度接近 `事件数 × 函数数`。
2. 多个 handler 通过遍历 `ExtractionResult.Nodes` 查找 owner、receiver、param 或 field。不同阶段重复构建相同关系，累计复杂度接近 `阶段数 × 节点数`。
3. `exprSources` 会递归解析表达式并重新访问子树。不能直接使用无条件全局缓存，因为结果依赖当前 scope、绑定版本和 flow mode。
4. FullValueFlow 仅对候选函数执行仍是必要约束。不能因为建立索引而默认对所有函数启用完整传播。
5. parser 内部不建议再增加文件内并发。codeindex 已按文件并发，parser 内部并发会增加 Tree-sitter 生命周期、结果写入同步和内存峰值风险。

## 4. 后续实施 TODO

### P0：消除高确定性的重复 AST/结果扫描

- `[已实施]` Java 函数体索引。
  - 在一次 AST 遍历中建立函数声明起始行、owner ID、函数体节点的映射。
  - 保持当前嵌套函数和重复起始行的选择语义。
  - `emitJavaDataflow` 直接从索引取得候选函数体，不再对每个 `funcRange` 调用完整 AST 遍历。
  - 增加 Java 数据流完整字符串回归测试，并记录单文件前后耗时。

- `[已实施]` C 参数节点索引。
  - 在进入 BaseValueFlow 前按 `ownerID + parameter name` 建立参数节点映射。
  - 同时建立 `param_of` 的 owner 索引，移除 `seedCParams` 中的节点乘边双重扫描。
  - 保留缺失节点时的兜底创建逻辑，并测试重复参数名、匿名参数和 `void` 参数。

### P1：建立公共文件级索引

- `[已实施]` 已增加文件生命周期内的只读 `FuncRangeIndex`，由 `ExtractionResult` 惰性缓存，并在 Pipeline 中注入 `HandlerCtx` 供所有语言阶段读取；按 ID、函数名、owner、receiver、parameter、field 和 type 的结果索引也已建立。
  - 支持按行查找最内层函数。
  - 支持按函数 ID 查询范围。
- `[已实施]` 构建一次，供 Calls、StructuralFacts、BaseValueFlow、FullValueFlow 和框架阶段复用；body 索引仍由需要语言专用 AST 节点类型的语言阶段维护。
  - 不改变嵌套函数的“最小范围优先”语义。

- `[已实施]` 增加文件级结果索引，包含：
  - `nodeByID`；
  - `functionByID`；
  - `receiverByFunction`；
  - `paramByOwnerAndName`；
  - `fieldByReceiverAndName`；
  - `edgesByKindAndOwner`；
  - `CallsAtLine` 和 `NewlineOffsets` 查询。

- `[部分实施]` C++、C#、Go、JavaScript、TypeScript、Kotlin、PHP、Python、Rust、Java 和 C 已迁移主要 owner/receiver/parameter/field 查询；少数语言专用推断仍保留线性兜底路径。
  - 每次只迁移一个语言包。
  - 必须保持 node ID、edge kind、metadata 和重复边去重结果不变。
  - 对每个迁移语言增加硬编码 fixture 的完整节点/边比对测试。

### P2：降低表达式和 FullValueFlow 的额外开销

- `[待验证]` 评估表达式来源缓存。
  - 缓存键至少需要包含 AST node identity、scope version 和 flow mode。
  - 仅缓存无副作用、可证明依赖稳定 scope 的表达式。
  - 不使用跨文件、跨函数或无 scope 版本的全局缓存。

- `[部分实施]` FullValueFlow 已执行深度、节点、边、扇出、圈复杂度和循环深度限制；仍需用小、中、大项目校准命中率与召回率。
  - 使用小、中、大三种项目规模测量预算命中率、耗时、内存和查询召回率。
  - 分别记录候选函数数、实际执行函数数、遍历节点数、生成边数和预算截断数。
  - 预算调整必须配套正确性对比，避免单纯降低耗时而丢失关键路径。

### P3：优化端到端持久化

- `[待验证]` 对 `drain_shadow` 分别测量节点写入、边写入、事务提交和 import bindings 的耗时，保留当前分项日志。
- `[已验证]` codeindex 已增加 prepared statement 批量大小基准入口，并已在 codeindex 工作区重复执行 10,000、50,000、100,000 条各 3 次；该入口包含数据库准备和关闭开销，结果已记录在 `测试记录.md`。
- `[待实施]` 单独评估事务分段、SQLite WAL/同步策略和索引维护时机；每项实验必须验证崩溃恢复语义和最终节点/边数量。
- `[不采用]` 动态多值 INSERT。当前实测明显慢于 prepared statement，除非更换 provider 或 SQL 编译策略，否则不再投入实现成本。

## 5. 性能基准方案

### 5.1 基准矩阵

- 语言：C、C++、C#、Go、Java、JavaScript、Kotlin、PHP、Python、Rust、TypeScript。
- 规模：小型硬编码 fixture、中型真实项目、大型真实项目。
- 模式：BaseValueFlow 默认模式、FullValueFlow 全文件模式、FullValueFlow 候选函数模式。
- 并发：固定 workers 配置与机器逻辑线程默认配置分别测量；parser 内部不增加额外并发。
- 重复次数：预热 1 次，正式至少 5 次，报告中位数、P95 和离散度。

### 5.2 必须记录的指标

- 总墙钟时间和各 parser stage 墙钟时间；
- Phase 1 walk、parse、BaseValueFlow、FullValueFlow 和持久化耗时；
- CPU time、峰值内存和生成/存储的 nodes、edges、files 数量；
- FullValueFlow 候选数、执行数、预算命中数；
- `drain_shadow` 的节点写入、边写入、提交和 bindings 分项耗时；
- 失败、超时、取消和残留临时数据库数量。

### 5.3 正确性对比

性能优化前后必须对规范化结果做比较：

1. nodes 按 ID 排序后比较完整字段和 metadata。
2. edges 按 from、to、kind、file、line 和 metadata 排序后比较完整字段。
3. 对重复边、嵌套函数、同名参数、匿名参数、receiver 和跨函数返回关系增加定向断言。
4. 真实 SQLite provider 路径需要验证搜索结果、升级前后结果和最终数据库数量一致。

## 6. 推荐实施顺序

1. Java 函数体索引，并完成单语言基准和正确性对比。
2. C 参数节点/`param_of` 索引，完成边结果回归。
3. `[部分实施]` 公共 `FuncRangeIndex` 已完成范围列表缓存，继续迁移按 ID、函数体和 owner/receiver 的查询路径。
4. 公共结果索引，按语言逐包迁移并逐包验证。
5. FullValueFlow 预算校准和表达式缓存评估。
6. codeindex `drain_shadow` 批量写入基准与 SQLite 参数实验。
7. 执行跨语言、大项目、内存、重复升级和 `go test -race` 验证。

## 7. 完成标准

- 所有 P0 项完成并有语言级正确性测试。
- P1 公共索引迁移后，所有内置语言的节点/边结果与基线一致。
- BaseValueFlow 和 FullValueFlow 的耗时、内存、预算命中率可分阶段报告。
- 至少完成跨语言和大项目基准，而不是单 fixture 单次运行。
- codeindex 的持久化优化不能以增加结果差异、丢边或破坏取消/错误传播为代价。
- 受影响包的定向测试、`go test -race` 和必要的完整串行测试均有明确结果；超时只能记录为未完成验证，不能视为通过。

## 8. 逐语言补充审查

本节记录对各语言 parser 核心入口、数据流、结构关系和框架阶段的补充审查结果。这些问题与前文的公共 `FuncRangeIndex`、结果索引和 FullValueFlow 优化相互关联，但需要单独安排实施和基准。

### 8.1 C

- `[已实施][P0]` `cBuildTypeEnv` 已改为一次 AST 遍历，按函数 owner 聚合局部变量类型。
- `[已实施][P0]` `cResolveFieldID` 已使用 `FileAnalysisIndex.FieldsByReceiverAndName`，reads/writes 共用字段索引。
- `[已验证]` C 的结构事实和 BaseValueFlow 已使用统一函数体索引；C 定向测试、全量测试和全量 race 均通过。

### 8.2 C++

- `[已实施][P1]` C++ Qt 类标记已使用 `TypesNamed` 查询。
- `[已实施][P0]` Qt `emit` 已使用文件级换行位置索引和二分查找计算行号。
- `[部分实施][P1]` C++ 各阶段已复用公共函数范围列表和类型索引；局部类型环境仍保留专用推断和线性兜底。

### 8.3 C#

- `[已实施][P0]` C# `qAll` 在 P0 一次执行并保存局部变量 capture。
- `[已实施][P1]` C# 方法信息索引在 P0 构建并传入局部类型推断与 dataflow。
- `[已实施][P1]` ASP.NET 和 EFCore 已共享惰性 syntax-node index 的 using/class/attribute 分类。
- `[已实施][P1]` C# 函数声明/body 已建立一次索引并供 dataflow、closures 复用。

### 8.4 Go

- `[已实施][P0]` Go 及其他手写语言的 `BuildFuncRanges` 已通过 `ExtractionResult.FuncRangeIndex` 和 `HandlerCtx` 复用。
- `[已实施][P1]` Go BaseValueFlow 和 closures 已使用同一函数 body 索引。
- `[已实施][P1]` Go value identifier 已优先使用 `FunctionsNamed`，同名候选仍保留多值语义。
- `[待验证]` Go 阶段数量较多，应增加单文件阶段耗时明细，确认范围索引对总耗时的实际收益。

### 8.5 Java

- `[已实施][P0]` Java reads/writes 已由 P0 收集的 field-access stream 一次分流，字段索引共享。
- `[已实施][P0]` Java 函数 body 已建立一次索引，`emitJavaDataflow` 按 owner 直接取得 body。
- `[已实施][P1]` Spring route 已使用带 class prefix 的单次递归 AST 遍历。
- `[已实施][P2]` Java 局部类型推断已按声明分组，避免同一声明重复扫描；仍需大项目基准校准。

### 8.6 JavaScript

- `[已实施][P1]` Express、Hono、Next.js 路由检测已消费惰性 `SyntaxNodeIndex`。
- `[已实施][P1]` Framework 和 Closures 阶段已复用函数 body 索引。
- `[部分实施][P1]` calls、reads、structural facts 和 BaseValueFlow 已共享函数范围/body 索引；少数 receiver 文本推断仍保留专用路径。
- `[待验证][P2]` `Content(src)` 和表达式 receiver 文本被多次读取。只有在 profile 证明字符串分配显著时，才增加节点文本缓存。

### 8.7 Kotlin

- `[已实施][P1]` Spring 和 Ktor framework 阶段已共享惰性 annotation/call 分类索引。
- `[部分实施][P1]` Kotlin owner receiver 的主要路径已使用文件级 receiver 索引，专用推断仍保留兜底。
- `[部分实施][P1]` calls、reads、writes、routes 和 websocket 等阶段已共用缓存的函数范围列表；按行、owner/receiver 的公共查询已具备，但少数 Kotlin 专用路径仍保留线性兜底。
- `[待验证][P2]` Kotlin Ktor 使用包含 unnamed child 的完整遍历，不能直接替换为 named child 遍历；应先统计实际命中类型，再评估可裁剪节点范围。

### 8.8 PHP

- `[已实施][P1]` Laravel、Symfony、Doctrine 和 route 处理器已消费惰性 syntax-node index。
- `[已实施][P1]` PHP closures 已复用函数 body 索引。
- `[部分实施][P1]` reads、writes、calls、routes 和 BaseValueFlow 已共享函数范围/body 索引；receiver 专用推断仍保留兜底。
- `[已实施][P1]` `phpCallerReceiverLookup` 已优先使用 `FileAnalysisIndex.Receiver`，无索引时保留兼容兜底。

### 8.9 Python

- `[已实施][P1]` Flask、FastAPI、Django 和 Celery 已共享惰性 decorator/call syntax-node index。
- `[已实施][P1]` Python closures 已复用函数 body 索引。
- `[已实施][P1]` `isPythonBuiltin` 已使用包级只读集合；跨项目收益仍需基准确认。
- `[部分实施][P1]` reads、writes、calls、SQL、websocket、config 和 pubsub 已统一复用缓存的函数范围列表；按 ID、body 和 owner 的主要查询已迁移，语言专用兜底仍保留。

### 8.10 Rust

- `[部分实施][P0]` Rust materializer 已复用函数范围/body 索引，字段/receiver 专用推断仍保留线性兜底。
- `[部分实施][P0]` Rust 字段查询已具备 `FieldsByReceiverAndName` 公共索引，但所有字段解析路径尚未完全切换。
- `[已实施][P1]` Axum 和 Actix 已共享惰性 Rust AST 分类索引。
- `[已实施][P1]` Rust closures 已复用函数 body 索引。
- `[待验证][P2]` 未解析调用的参数数量查询也应评估是否需要 `functionByName`，但必须保留同名函数的歧义语义。

### 8.11 TypeScript

- `[已实施][P1]` NestJS controller prefix 和 route decorator 已共享 decorator 分类索引。
- `[部分实施][P1]` NestJS 已共享 decorator 索引；Express、Fastify、Hapi、tRPC 的源码/调用规则仍保留独立扫描。
- `[已实施][P1]` TypeScript closures 已复用函数 body 索引。
- `[部分实施][P1]` calls、SQL、websocket、config 和 pubsub 已使用公共缓存的函数范围列表；函数 body 和部分框架专用分类仍由语言包维护。
- `[待验证][P2]` `string(src)` 传给正则路由检测会产生完整源码字符串副本。只有在大文件基准中确认其成本显著时，才改为基于字节范围的扫描。

## 9. 公共优化实现方案

### 9.1 文件级 AST 索引

建议在 parser 文件级生命周期中建立一个只读索引对象，由 `HandlerCtx` 持有：

```text
FileAnalysisIndex
├── FuncRangeIndex
├── FunctionBodyByID
├── NodeByID
├── FunctionByName
├── ReceiverByFunction
├── ParamByOwnerAndName
├── FieldByReceiverAndName
├── TypeByName
├── CallsByLine
└── NewlineOffsets
```

约束：

- `[已实施]` 索引只属于当前文件和当前 AST，不跨文件复用。
- `[已实施]` 查询接口只读，阶段之间共享，阶段不修改索引内容。
- `[已实施]` 嵌套函数继续使用最小范围优先规则。
- `[已实施]` 同名函数、同名字段和多 receiver 场景保留多值或歧义标记。
- `[已实施]` body 索引使用 AST node identity 或稳定声明位置关联 owner，不通过字符串拼接生成节点 ID。

### 9.2 框架阶段合并

框架优化分两步实施：

1. 先增加统一 AST 分类结果，例如 decorator、call、annotation、class、attribute、import。
2. 再让各 framework processor 只消费分类结果，不再独立遍历 AST。

不要直接把不同框架规则揉成一个复杂 visitor；保留各框架独立的识别函数，公共层只负责收集节点和避免重复遍历。

### 9.3 阶段上下文复用

- `[已实施]` P0 在 `HandlerCtx` 中建立并缓存文件级结果索引。
- `[部分实施]` P1 已迁移 `BuildFuncRanges`、owner/receiver、field 和 parameter 的主要查询路径。
- `[已实施]` P2 framework AST 分类已使用惰性 `SyntaxNodeIndex`；源码换行索引已在 C++ Qt 路径实现。
- `[待验证]` 每个阶段记录“使用缓存/自行扫描”的计数，确保优化后没有隐式重复构建索引。

## 10. 补充实施顺序

1. C 的局部类型环境和字段索引、C# 的重复 query、Java 的 reads/writes 合并、Rust 的结构索引。
2. Java 函数 body 索引和 C++ Qt 行号索引。
3. 公共 `FuncRangeIndex`、`FunctionBodyByID` 和结果节点索引。
4. Go、JavaScript、Kotlin、PHP、Python、TypeScript 迁移 owner/body/range 查询。
5. Python、JavaScript、TypeScript、Rust、Kotlin、PHP 的框架分类遍历合并。
6. 字符串分配、源码行号和表达式缓存等低优先级微优化。
7. 按语言和项目规模执行基准，只有实测收益达到预设阈值才保留微优化。

## 11. 补充验收标准

- 每个语言的优化前后 nodes、edges、metadata、来源位置和重复边结果完全一致。
- 每个 P0 项至少有一个大函数数 fixture，证明复杂度从重复扫描降为单次扫描或索引查询。
- 框架阶段合并后，所有已支持 framework 的 route、event、call 和 metadata 回归测试通过。
- C# 重复 query、Java reads/writes、Rust 多结构阶段和 Go 多阶段范围索引必须有阶段耗时对比。
- Python 内置集合、C++ 行号索引和 TypeScript 源码字符串副本只能在基准确认收益后实施。
- 任何单项优化若增加峰值内存、改变歧义解析或使 FullValueFlow 召回率下降，应回退该单项，不影响其他索引优化。

## 12. 2026-08-14 最新实施状态

本节覆盖并更新前文关于 `FuncRangeIndex` 的状态描述。

- `[已实施]` 公共 `FuncRangeIndex` 已接入 `ExtractionResult` 和 `HandlerCtx`，并使用区间树完成按行查找。
- `[已实施]` C、C++、C#、Go、Java、JavaScript、Kotlin、PHP、Python、Rust、TypeScript 的生产阶段已直接使用统一索引查询；需要遍历范围的阶段使用只读 `Ranges()`。
- `[已实施]` `languages/langutils` 中的值引用和函数值候选提取也已改为直接查询统一索引。
- `[兼容保留]` `BuildFuncRanges`、`FindEnclosingFunc` 仍保留给外部兼容调用和既有测试，但不再是内置语言生产阶段的查询路径。
- `[部分实施]` 各语言专用 `FunctionBodyByID` 已实现并接入主要语言；公共 `FileAnalysisIndex` 已覆盖 node/function/receiver/parameter/field/type/owner-edge、calls-by-line 和 newline offsets 查询，body 仍因 AST 类型差异保留语言专用实现。
- `[已实施]` 各语言主要 framework AST 分类合并、Java 函数体索引、C# 重复 query、C++ Qt 行号索引已完成并通过受影响语言回归。
- `[部分实施]` 已完成 11 语言小 fixture 重复 benchmark、固定 digest 正确性断言、完整 parser race/vet 和 parser 全量测试；大项目、P50/P95、峰值内存、固定仓库优化前后完整 snapshot 对比以及真实 SQLite provider 验证仍需在对应工作区完成。

## 13. 2026-08-14 completion review

Implemented in this pass:

- C dataflow now consumes the shared one-pass function body index.
- Java route prefix propagation and local type inference avoid repeated AST subtree scans.
- Python, JavaScript, TypeScript, Kotlin, PHP, Rust, and C# framework stages consume the lazy read-only `SyntaxNodeIndex` stored in `HandlerCtx`.
- The cross-language benchmark covers C, C++, C#, Go, Java, JavaScript, Kotlin, PHP, Python, Rust, and TypeScript with three repeated benchmark invocations.

Verification completed:

- `go test ./...`
- `go test -race ./...`
- `go vet ./...`
- All affected language package tests and `git diff --check`

Remaining work is calibration and measurement scope, not parser extraction correctness: large real repositories, peak memory/P50/P95 measurements, and exact pre/post node-edge snapshot comparison on a fixed source tree. Targeted codeindex/mgsast end-to-end verification is complete.

## 2026-08-14 Implementation status correction

The parser-side file-index migration is now broader than the earlier partial
status described above. The following paths are implemented and covered by the
existing cross-language snapshot and package tests:

- PHP caller receiver lookup uses `FileAnalysisIndex.Receiver`.
- Rust method/argument lookup, Kotlin argument/type lookup, Python receiver
  lookup, and C++ owner receiver lookup use the shared result index when the
  pipeline has built it.
- JavaScript, TypeScript, PHP, and Kotlin closure/framework enumeration uses
  `FileAnalysisIndex.FunctionNodes` with a direct-call fallback.
- `FunctionsAtStartLine`, `CallsAtLine`, `LineAtOffset`, and `NewlineOffsets`
  are part of `FileAnalysisIndex` and covered by unit tests.

The remaining parser optimization TODOs are intentionally measurement-driven:
expression text caching, Kotlin Ktor traversal reduction, FullValueFlow budget
calibration on small/medium/large projects, and complete pre/post snapshots on
a fixed source tree. Codeindex `drain_shadow` and real SQLite provider
verification have been executed and recorded; full-repository resolver and
performance measurements remain external-workspace tasks. They must not be
marked complete from parser package tests alone.
