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
- `[待验证]` 当前基准覆盖受控 Go、TypeScript、Python fixture，但尚未覆盖 11 种语言、多个项目规模、内存峰值和重复运行稳定性。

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

- `[待实施]` Java 函数体索引。
  - 在一次 AST 遍历中建立函数声明起始行、owner ID、函数体节点的映射。
  - 保持当前嵌套函数和重复起始行的选择语义。
  - `emitJavaDataflow` 直接从索引取得候选函数体，不再对每个 `funcRange` 调用完整 AST 遍历。
  - 增加 Java 数据流完整字符串回归测试，并记录单文件前后耗时。

- `[待实施]` C 参数节点索引。
  - 在进入 BaseValueFlow 前按 `ownerID + parameter name` 建立参数节点映射。
  - 同时建立 `param_of` 的 owner 索引，移除 `seedCParams` 中的节点乘边双重扫描。
  - 保留缺失节点时的兜底创建逻辑，并测试重复参数名、匿名参数和 `void` 参数。

### P1：建立公共文件级索引

- `[待实施]` 在 `languages/langutils` 增加文件生命周期内的 `FuncRangeIndex`。
  - 支持按行查找最内层函数。
  - 支持按函数 ID 查询范围。
  - 构建一次，供 Calls、StructuralFacts、BaseValueFlow、FullValueFlow 和框架阶段复用。
  - 不改变嵌套函数的“最小范围优先”语义。

- `[待实施]` 增加文件级结果索引，至少包含：
  - `nodeByID`；
  - `functionByID`；
  - `receiverByFunction`；
  - `paramByOwnerAndName`；
  - `fieldByReceiverAndName`；
  - `edgesByKindAndOwner`。

- `[待实施]` 将 C++、C#、Go、JavaScript、TypeScript、Kotlin、PHP、Python 和 Rust 的 owner/receiver/parameter 查询逐步迁移到公共索引。
  - 每次只迁移一个语言包。
  - 必须保持 node ID、edge kind、metadata 和重复边去重结果不变。
  - 对每个迁移语言增加硬编码 fixture 的完整节点/边比对测试。

### P2：降低表达式和 FullValueFlow 的额外开销

- `[待实施]` 评估表达式来源缓存。
  - 缓存键至少需要包含 AST node identity、scope version 和 flow mode。
  - 仅缓存无副作用、可证明依赖稳定 scope 的表达式。
  - 不使用跨文件、跨函数或无 scope 版本的全局缓存。

- `[待验证]` 校准 FullValueFlow 深度和复杂度预算。
  - 使用小、中、大三种项目规模测量预算命中率、耗时、内存和查询召回率。
  - 分别记录候选函数数、实际执行函数数、遍历节点数、生成边数和预算截断数。
  - 预算调整必须配套正确性对比，避免单纯降低耗时而丢失关键路径。

### P3：优化端到端持久化

- `[待验证]` 对 `drain_shadow` 分别测量节点写入、边写入、事务提交和 import bindings 的耗时，保留当前分项日志。
- `[待实施]` 基于 prepared statement 对批量大小做基准，例如 10,000、50,000、100,000 条，观察内存、写入耗时和提交耗时。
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
3. 公共 `FuncRangeIndex`，先迁移调用量最大的查询路径。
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

- `[待实施][P0]` `languages/c_lang/type_env.go` 中 `cBuildTypeEnv` 对每个函数调用 `cCollectLocalVars`，每次都从 AST 根开始扫描。应改为一次 AST 遍历，按函数 owner 直接聚合局部变量类型。
- `[待实施][P0]` `languages/c_lang/writes.go` 中 `cResolveFieldID` 对每个读写表达式扫描全部字段节点。应建立 `fieldByReceiverAndName`，并让 reads/writes 共用。
- `[待验证]` `walkCFunctions`、结构事实和 BaseValueFlow 的函数定位应统一使用文件级函数索引，确认删除重复范围扫描后节点和边结果不变。

### 8.2 C++

- `[待实施][P1]` `languages/cpp/framework.go` 的 Qt 类标记对每个匹配类扫描全部结果节点。应按类型名建立 `typeByName`，将匹配改为 O(1) 查询。
- `[待实施][P0]` Qt `emit` 处理对每个正则匹配从源码起点重新计算行号。应在文件生命周期中建立换行位置索引，使用二分查找得到行号。
- `[待实施][P1]` C++ 局部类型环境已经是一次 AST 遍历，但每个声明仍调用线性 `FindEnclosingFunc`。迁移到 `FuncRangeIndex` 后可以减少类型环境构建成本。

### 8.3 C#

- `[待实施][P0]` `languages/csharp/handler.go` 中同一 `qAll` query 被完整执行两次。第一次应保存局部变量 capture，第二次只处理已保存的节点，避免重复 query 和 AST 遍历。
- `[待实施][P1]` `resolveCSharpReceiverTypeFromText` 可能在局部类型推断期间重复调用 `buildCSharpMethodInfoIndex`。方法信息索引应在 P0 构建一次并传入。
- `[待实施][P1]` ASP.NET 和 EFCore 阶段分别执行 using 检测、类检测和属性检测。应先做一次文件语义索引，再由两个框架处理器消费。
- `[待实施][P1]` `findCSharpFuncBody` 和 `csharpFuncBody` 按函数从 AST 根查找 body，应迁移到函数声明/body 索引。

### 8.4 Go

- `[待实施][P0]` Go 的 `BuildFuncRanges` 在 calls、structural facts、routes、config、pubsub、flags、observability 和 websocket 等阶段重复执行。应将 `FuncRangeIndex` 放入 `HandlerCtx`，所有阶段复用。
- `[待实施][P1]` BaseValueFlow 已使用函数 body 索引，但 `ProcessClosures` 仍对每个函数调用 `goFuncBodyForNode` 从 AST 根查找。闭包阶段应使用同一 body 索引。
- `[待实施][P1]` value identifier 处理会按名称扫描 `ExtractionResult.Nodes` 查找函数节点。应建立 `functionByName` 或按文件和名称分组的索引，同时处理同名函数歧义。
- `[待验证]` Go 阶段数量较多，应增加单文件阶段耗时明细，确认范围索引对总耗时的实际收益。

### 8.5 Java

- `[待实施][P0]` `languages/java/reads.go` 的 reads 和 writes 分别完整遍历 `field_access`，并分别构建函数范围和字段索引。应合并为一次遍历，按可写性分流。
- `[待实施][P0]` Java 函数 body 索引仍是最高优先级 AST 优化：`emitJavaDataflow` 当前对每个 `funcRange` 调用一次函数扫描。
- `[待实施][P1]` Spring route 检测先扫描 class prefix，再扫描 annotation。应在一次 AST 遍历中同时收集 class prefix 和 route annotation。
- `[待验证][P2]` `inferJavaLocalTypes` 对每个待推断局部变量单独遍历定义子树。应比较单次收集 object creation 与当前方案的耗时和内存后再决定是否改动。

### 8.6 JavaScript

- `[待实施][P1]` Express、Hono、Next.js 路由检测分别完整遍历 AST。应建立一次 call-expression 索引，再按框架规则筛选。
- `[待实施][P1]` Framework 和 Closures 阶段都按函数调用 `findJSFuncBody`，应复用函数 body 索引。
- `[待实施][P1]` calls、reads、structural facts 和 BaseValueFlow 分别构建函数范围，迁移到公共索引。
- `[待验证][P2]` `Content(src)` 和表达式 receiver 文本被多次读取。只有在 profile 证明字符串分配显著时，才增加节点文本缓存。

### 8.7 Kotlin

- `[待实施][P1]` Spring 和 Ktor framework 阶段分别遍历 AST。应建立 annotation/call 分类索引，两个阶段共享一次遍历结果。
- `[待实施][P1]` Kotlin owner receiver 仍扫描全部结果节点，应使用 `receiverByFunction`。
- `[待实施][P1]` calls、reads、writes、routes 和 websocket 等阶段的函数范围应共用 `FuncRangeIndex`。
- `[待验证][P2]` Kotlin Ktor 使用包含 unnamed child 的完整遍历，不能直接替换为 named child 遍历；应先统计实际命中类型，再评估可裁剪节点范围。

### 8.8 PHP

- `[待实施][P1]` Laravel、Symfony、Doctrine 和 route 处理器分别遍历 AST。应建立 PHP attribute/call/class 索引后分阶段消费。
- `[待实施][P1]` Closures 阶段的 `phpFuncBody` 按函数从 AST 根查找 body，应迁移到函数 body 索引。
- `[待实施][P1]` reads、writes、calls、routes 和 BaseValueFlow 重复构建函数范围，应共用文件级索引。
- `[待实施][P1]` `phpCallerReceiverLookup` 应使用 `receiverByFunction`，避免每个函数再次扫描结果节点。

### 8.9 Python

- `[待实施][P1]` Flask、FastAPI、Django 和 Celery 各自完整遍历 AST。应建立一次 decorator/call/class 分类索引，路由和框架阶段共享。
- `[待实施][P1]` Closures 阶段的 `pyFuncBody` 按函数从 AST 根查找 body，应复用函数 body 索引。
- `[待实施][P1]` `isPythonBuiltin` 每次调用都会创建大型 map。应改为包级只读集合或 `switch`，并增加基准确认收益。
- `[待实施][P1]` reads、writes、calls、SQL、websocket、config 和 pubsub 多处重复构建函数范围，应统一缓存。

### 8.10 Rust

- `[待实施][P0]` `languages/rust/edges.go` 中 calls、reads、writes、index reads 和 index writes 分别构建函数范围。应由结构阶段创建一次并传入所有 materializer。
- `[待实施][P0]` Rust 字段解析会逐字段扫描结果节点。应建立 `fieldByReceiverAndName`，并缓存 `receiverByFunction`。
- `[待实施][P1]` Axum 和 Actix 各自执行 import 检测和语义节点遍历。应共享一次 Rust AST 分类遍历。
- `[待实施][P1]` Closures 阶段的 `findRustFuncBody` 按函数扫描 AST 根，应迁移到函数 body 索引。
- `[待验证][P2]` 未解析调用的参数数量查询也应评估是否需要 `functionByName`，但必须保留同名函数的歧义语义。

### 8.11 TypeScript

- `[待实施][P1]` NestJS controller prefix 和 route decorator 当前分别完整遍历 AST，应合并 decorator 分类遍历。
- `[待实施][P1]` Express、NestJS、Fastify、Hapi 和 tRPC 路由处理应共享 call/decorator 索引。
- `[待实施][P1]` Closures 阶段的 `tsFuncBody` 按函数从 AST 根查找 body，应使用函数 body 索引。
- `[待实施][P1]` calls、SQL、websocket、config 和 pubsub 多处重复构建函数范围，应使用公共 `FuncRangeIndex`。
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

- `[待实施]` 索引只属于当前文件和当前 AST，不跨文件复用。
- `[待实施]` 所有查询接口只读，阶段之间共享，不允许阶段修改索引内容。
- `[待实施]` 嵌套函数继续使用最小范围优先规则。
- `[待实施]` 同名函数、同名字段和多 receiver 场景保留多值或歧义标记，不能简单覆盖。
- `[待实施]` body 索引使用 AST node identity 或稳定的声明位置作为键，不通过字符串拼接生成节点 ID。

### 9.2 框架阶段合并

框架优化分两步实施：

1. 先增加统一 AST 分类结果，例如 decorator、call、annotation、class、attribute、import。
2. 再让各 framework processor 只消费分类结果，不再独立遍历 AST。

不要直接把不同框架规则揉成一个复杂 visitor；保留各框架独立的识别函数，公共层只负责收集节点和避免重复遍历。

### 9.3 阶段上下文复用

- `[待实施]` P0 在 `HandlerCtx` 中建立并缓存文件级索引。
- `[待实施]` P1 迁移 `BuildFuncRanges`、owner/receiver、field 和 parameter 查询。
- `[待实施]` P2 迁移 framework AST 分类和源码换行索引。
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
