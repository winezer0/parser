# Parser 问题台账与必要修复方案

> 更新日期：2026-07-18  
> 范围：`issues-and-optimizations.md`、`testdata-parser-analysis-report.md`、`testdata-forest-analysis-report.md`、测试 JSON 结果及当前源码只读核验。  
> 状态：本文仅整理问题与修复方案，未修改解析实现。

## 1. 核验基线与结论口径

- 已执行 `go test ./testdata-parser ./testdata-forest`，两套测试通过；但通过不代表语义正确，尤其 forest 的基础检查仅要求结果非空、节点数量大于零。
- “成立”表示测试产物或源码已经可直接证明问题现象存在。
- “部分成立”表示现象成立，但原问题对根因、影响范围或严重程度描述过强，需按本文说明收敛。
- “架构增强”表示当前能力不足，但不应与明确的错误解析混同为同等优先级缺陷。
- 当前工作区不是干净基线；报告与 JSON 的统计若有冲突，以当前 JSON 原始内容和源码行为为准。

## 2. ID 格式强制约束

### 2.1 必须遵守的规则

1. 所有 Node ID 及边的 `To` 字符串必须通过 `basetypes.ToNode.ToNodeID()` 生成。
2. 禁止任何手工拼接 `NODE::[...]` 或 `UNRS::[...]` 字符串。
3. file 节点的纯路径 ID 属于旧格式，迁移后不保留兼容分支；必须全量重建索引、JSON fixture 和测试预期。
4. 当前修复不需要新增 `NodeID`、`ToNodeID`、`node_id`、`to_node_id` 等公共键，也不能将 `Edge.To` 改为对象。
5. 若未来确实必须增加 `ToNode ID` 或 `NodeID` 键，必须先获得用户对公共协议变更的明确确认。

### 2.2 ID 迁移验收

- file、普通节点、resolved/unresolved target 都可经 `ParseUnifiedNodeID(ToNode.ToNodeID())` 往返解析。
- JSON 中 `id`、`from`、`to` 仍为字符串。
- 旧纯路径 file ID、旧短格式和旧 closure 格式应被明确拒绝，而非双格式兼容。
- 新增 file 节点、边与 JSON 契约测试；全量 fixture 采用完整字符串比对。

## 3. 本轮必要修复（R1-R9）

| 编号 | 必要修复 | 覆盖问题 | 验收重点 |
|---|---|---|---|
| R1 | 收紧 parser/forest 测试断言 | P0-2、P2-8、P3-4 及全部修复回归 | 完整节点、边、ID 与负向断言 |
| R2 | 统一 file Node ID | P0-3 | file ID 通过 `ToNode.ToNodeID()` 生成 |
| R3 | forest 同文件 calls 解析 | P0-1 | 唯一命中调用转 resolved，歧义保留 UNRS |
| R4 | Haskell forest 误提取修复 | P1-3、P1-5、P2-5、P3-3 | 无 `Int` function、无 module calls、import 精确 |
| R5 | Solidity constructor/event 分类 | P1-4、P3-2 | constructor=method，event=event |
| R6 | Go 泛型 receiver 归属 | P2-1 | `GetValue -> Container` member_of |
| R7 | TypeScript arrow field owner | P1-1 | class/property owner 可准确恢复 |
| R8 | 内置类型 UNRS 分类统一 | P2-2 | Go/TS `string` 均为 type |
| R9 | 仓库级跨文件调用解析 | P1-6 | 唯一可信跨文件调用转 resolved |

## 4. P0 问题

### P0-1：forest 的 calls 全部为 unresolved

- **结论**：成立。
- **证据摘要**：forest walker 直接输出 unresolved calls，当前 extractor 没有文件级声明索引；Haskell、Solidity 等结果中的 calls 均为 `UNRS::...`。
- **根因**：提取流程只识别调用名，没有收集同文件 function/method/type 定义并执行解析。
- **修复**：实施 R3。采用两阶段处理：先收集声明，再解析 calls。索引键至少包含 name、owner/type、kind、参数数量或候选集合；仅唯一可信匹配转 resolved。
- **ID 规则**：resolved 与 unresolved 的目标均使用 `ToNode` 构建并调用 `ToNodeID()`；不得直接赋值拼接 `To`。
- **验收**：至少一个 forest 语言样例存在真实同文件 resolved call；多候选、跨文件调用仍为 UNRS；不得错误解析。
- **优先级**：P0。

### P0-2：forest 测试断言过宽

- **结论**：成立。
- **证据摘要**：`checkResult` 仅检查结果非空和 `len(nodes) > 0`；Vue 结果只包含一个 file 节点、无边仍显示通过。
- **根因**：测试只做存活性检查，没有语义契约。
- **修复**：实施 R1。按语言建立表驱动 `langExpectations`，精确断言节点 kind、关键节点、边和负向条件。
- **验收**：Vue 必须存在非 file 节点；Haskell、Solidity、Elm 的关键语义断言失败时 CI 必须失败。
- **优先级**：P0，必须最先落地。

### P0-3：file 节点 ID 与普通节点 ID 格式不一致

- **结论**：成立。
- **证据摘要**：16 个 parser JSON 中 file 节点使用纯路径，普通节点使用 `NODE::[...]`；forest extractor 也存在直接使用 `filePath` 的路径。
- **根因**：file 节点绕过统一 ID 生成路径。
- **修复**：实施 R2。新增内部 file ID helper，内部使用 `ToNode{IsResolved: true, NodeKind: KindFile, FilePath: filePath, Language: language}.ToNodeID()`。
- **兼容策略**：旧纯路径格式直接废弃，不增加读取兼容或双格式分支。
- **验收**：所有 file 节点均为 canonical ID；全量重建 fixture；下游只按统一格式处理。
- **优先级**：P0。

## 5. P1 问题

### P1-1：TypeScript arrow_field 的 receiver 为空

- **结论**：部分成立。
- **证据摘要**：`getName`、`getValue`、`process` 等 `arrow_field` 节点的 `meta.receiver` 为空。
- **范围校正**：现有样例位于对象字面量 `handler` 中，并非 class field；不能据此直接认定“类成员归属丢失”。
- **根因**：箭头字段没有从 AST owner 结构恢复所属 class/property/object。
- **修复**：实施 R7。从 property declaration 向上查找 class declaration 或对象字面量 owner；仅有明确 owner 时赋值，不能猜测。
- **验收**：class 内 arrow field 能关联 owner；文件级箭头函数不误标；对象字面量是否写 receiver 需以明确规范决定。
- **优先级**：P1。

### P1-2：TypeScript extends/implements 只存在于边

- **结论**：现象成立，但默认不视为解析缺陷。
- **证据摘要**：`VulnChild` 的 type 节点 Meta 没有 extends/implements，继承关系通过 `extends` 边表达。
- **根因**：图模型采用关系边表达继承，未做 node Meta 冗余投影。
- **处理**：边应作为规范事实来源。仅当下游 API 明确要求单节点 Meta 提供继承列表时，增加由边投影 Meta 的后处理；不要在 AST 提取时重复保存两套事实。
- **验收**：extends/implements 边准确；如启用投影，Meta 与边完全一致。
- **优先级**：需求确认后再排期，不纳入 R1-R9。

### P1-3：Haskell `Int` 被误识别为 function

- **结论**：成立。
- **证据摘要**：`add :: Int -> Int -> Int` 的类型构造器 `Int` 在结果中被生成 function 节点。
- **根因**：walker 对类型签名上下文的父节点过滤范围过窄。
- **修复**：实施 R4。根据真实 AST 结构判断是否处于 signature/type context，不能只靠少量节点类型字符串。
- **验收**：`Int` 不产生 function；真实函数 `add`、`greet`、`apply` 仍保留。
- **优先级**：P1。

### P1-4：Solidity constructor 未识别为 method

- **结论**：成立。
- **证据摘要**：源码存在 `constructor()`，结果无 constructor 节点；分类映射未覆盖 `constructor_definition`。
- **根因**：Solidity AST 分类表缺少 constructor 映射。
- **修复**：实施 R5，映射 `constructor_definition -> KindMethod`，并建立到 contract 的 `member_of`。
- **验收**：存在 constructor method；存在 constructor 到 `Counter` 的 member_of，目标 ID 通过 `ToNode` 生成。
- **优先级**：P1。

### P1-5：Haskell module 声明产生错误 calls

- **结论**：成立。
- **证据摘要**：`module Demo where` 产生 `module Demo`、`module` 两条 UNRS calls。
- **根因**：call-like 启发式在声明分类前执行，规则过宽。
- **修复**：实施 R4。在 call 提取前排除 module/import/type/class 等声明节点；缩窄 `isCallLikeNode`。
- **验收**：module 声明零 calls；真实 application 保留真实调用候选。
- **优先级**：P1。

### P1-6：Go 跨文件调用仍为 UNRS

- **结论**：成立，但属于阶段边界问题。
- **证据摘要**：`RunByChild`、`RunByInterface` 的 `calls.to` 都是 UNRS，真实 `VulnChild.Run`、`InterfaceImpl.Run` 节点存在于其他文件。
- **根因**：单文件提取器没有全仓 package、type 与 interface implementation 索引。
- **修复**：实施 R9。所有文件提取完后运行仓库级 resolver，按 package、type、method、接口实现、参数数量做唯一性筛选。
- **验收**：确定性样例转 resolved；同名或多实现歧义不误连；目标 `To` 统一走 `ToNode.ToNodeID()`。
- **优先级**：P1。

## 6. P2 问题

### P2-1：Go 泛型方法未正确 member_of 到 Container

- **结论**：成立。
- **证据摘要**：`GetValue` 的 receiver 为 `Container[T]`，存在 `Container` type 节点但没有 `GetValue -> Container` member_of。
- **根因**：receiver 的泛型实参未归一化，`Container[T]` 被作为类型查找名。
- **修复**：实施 R6。归一化 `Container[T]`、`*Container[T]`、括号形式为 `Container` 后定位真实 type。
- **验收**：`GetValue` 正确 member_of `Container`；不产生 `Container[T]` 虚假 type 目标。
- **优先级**：P2。

### P2-2：跨语言内置类型 UNRS kind 不一致

- **结论**：成立。
- **证据摘要**：Go `string` 是 `UNRS::[type]`，TypeScript `string` 是 `UNRS::[function]`。
- **根因**：各语言适配器未使用统一的类型引用分类。
- **修复**：实施 R8。约定所有内置类型引用为 `KindType`，并在类型引用边生成入口集中处理。
- **验收**：Go/TS 及后续语言的 string、number 等同类内置类型均输出 type；ID 均由 `ToNode` 构建。
- **优先级**：P2。

### P2-3：Go main 的 visibility 为 private

- **结论**：部分成立，非代码缺陷。
- **证据摘要**：`main` 节点 visibility 为 private；按 Go 的导出规则该判断合理。
- **处理**：保持 private。若下游需要入口语义，增加明确的 `entry_point=true` Meta，不要将 main 伪装为 public。
- **验收**：入口查询使用 entry point 语义，不依赖 visibility 误判。
- **优先级**：后续需求项。

### P2-4：JSON 报告缺少耗时和逐断言详情

- **结论**：成立，属于测试报告增强。
- **证据摘要**：16 个 JSON 顶层只有 `language`、`files`、`pass`，不含 duration、assertions、失败详情。
- **修复**：在测试报告模型增加 `duration_ms`、`assertions_checked`、`assertions_failed`、逐条断言名称/期望/实际/错误信息。
- **验收**：单个测试失败能定位到具体断言；报告可比较执行耗时。
- **优先级**：P2，晚于解析正确性修复。

### P2-5：Haskell qualified import 未单独产出 import 节点

- **结论**：成立。
- **证据摘要**：`import qualified Data.Map as Map` 存在，但结果只覆盖 `Data.List`；通用提取器每条 import 语句仅返回一个路径。
- **根因**：通用 import 提取不理解 Haskell qualified import AST。
- **修复**：实施 R4，为 Haskell 增加专用 import 分支；模块路径、qualified、alias 应基于 AST 提取，alias 可存 Meta。
- **验收**：同时存在 `Data.List` 与 `Data.Map` import，相关 imports/contains 边覆盖 Data.Map。
- **优先级**：P2。

### P2-6：forest 未接入 P2 Processor

- **结论**：部分成立。
- **证据摘要**：forest 未接入标准 pipeline processor 生命周期，但已能产出部分 calls/imports/references。
- **表述修正**：应描述为“forest 未接入标准 P2 处理器体系，仅提供少量启发式二级关系”，而非“全部 P2 关系缺席”。
- **处理策略**：不要一次接入全部 13 类接口。正确顺序为：R1 -> R3 -> 独立 ForestPipeline adapter -> R9 -> 再评估 param/returns/dataflow/route/SQL。
- **验收**：按 capability 做测试，而不是只检测节点数量；每个声明支持的关系都有独立断言。
- **优先级**：P3 架构增强，暂不纳入本轮必要修复。

### P2-7：forest 缺少稳定的细粒度节点类型

- **结论**：部分成立。
- **证据摘要**：class/struct/enum/param/local 未得到系统性建模，部分语义被折叠为 type；但代码并非完全不存在 interface/field/local 等 kind。
- **处理策略**：按语言逐步显式分类，不使用模糊字符串启发式；先解决明确误分类，再扩展 param/local。
- **ID 注意**：仅新增 kind 不需要新增 NodeID/ToNode ID 键；如未来要求跨文件稳定寻址新实体，必须先确认公共字段方案。
- **验收**：每新增 kind 均有分类表驱动测试、完整 ID 测试和相关边测试。
- **优先级**：P2 规划项，暂不纳入 R1-R9。

### P2-8：断言注册覆盖与结果证据不足

- **结论**：部分成立。
- **证据摘要**：非 Go/TS 结果 JSON 没有逐断言详情，无法从产物证明精确断言已执行；但仅凭 JSON 不能证明 `assertionRegistry` 内部只注册 Go/TS。
- **口径修正**：若把 fulldemo 归入对应语言，非 Go/TS 为 12 组；若只按顶层 language 字符串排除 go/typescript，结果为 14 个文件。原问题应明确统计口径。
- **修复**：实施 R1，并在报告中导出语言到断言清单、断言数量、逐断言结果。
- **验收**：每个语言组至少有一个完整节点/边语义断言和一个负向断言。
- **优先级**：P2。

## 7. P3 问题

### P3-1：Elm/Haskell 联合体构造器被归为 type

- **结论**：成立。
- **证据摘要**：`Red`、`Green`、`Blue` 均作为 type 产出，实际属于联合体 constructor。
- **根因**：分类器将相关语法统一映射为 `KindType`，缺少 constructor 专项分类。
- **修复**：新增标准 `KindConstructor`（若现有常量不存在）并按 Elm/Haskell AST 显式映射。
- **ID 注意**：新增 kind 不意味着新增 ID 字段；节点与边目标仍经 `ToNode.ToNodeID()` 生成。
- **验收**：构造器为 constructor，类型本体仍为 type；补 walker 与 fixture 精确测试。
- **优先级**：P3；如安全规则依赖构造器语义可升 P2。

### P3-2：Solidity event 被归为 type

- **结论**：成立。
- **证据摘要**：`event CountChanged` 的结果 kind 为 type。
- **根因**：event definition 未被稳定映射为 event。
- **修复**：纳入 R5，映射为已有 `KindEvent`。
- **验收**：`CountChanged` 为 event，ID 可 round-trip 解析。
- **优先级**：P3；与 constructor 一并实施。

### P3-3：Haskell import 行号范围过大

- **结论**：成立。
- **证据摘要**：第 1 行 import 节点 endLine 延伸到第 4 行。
- **根因**：walker 使用了过大的 AST 节点范围。
- **修复**：纳入 R4，使用 import statement 或 import path 子节点的精确位置。
- **验收**：import `startLine/endLine` 与源码语句精确一致。
- **优先级**：P3。

### P3-4：7 种 VulnScenarios 语言缺少可复核精确断言

- **结论**：部分成立。
- **证据摘要**：C/C++/C#/JavaScript/Kotlin/PHP/Rust 的 JSON 没有逐断言结果；但 JSON 中确实包含语义节点和边，不能仅据此断定测试实现只做了数量统计。
- **根因**：测试断言清单与执行结果未导出，报告与当前 JSON 的聚合统计还存在差异。
- **修复**：纳入 R1。为这 7 门语言逐步增加关键 calls/extends/implements/member_of/value_flow 精确断言和负向断言，并导出断言详情。
- **验收**：报告可展示每条断言；JSON 与报告的节点/边统计一致。
- **优先级**：P3，测试质量修复可随 R1 分阶段推进。

## 8. 实施顺序

1. **R1：测试基线**。先将现有错误转为可稳定失败的精确测试。
2. **R2：file ID 迁移**。统一节点与边 ID 格式，拒绝旧格式并全量重建 fixture。
3. **R4 + R5：forest 明确错误修复**。处理 Haskell 与 Solidity 的误分类、误边、漏 import 和位置错误。
4. **R3：forest 同文件 calls 解析**。只做局部、唯一可信解析。
5. **R6 + R7 + R8：主语言语义一致性**。修复 Go 泛型 receiver、TS owner、内置类型分类。
6. **R9：跨文件 resolver**。在仓库级别处理可信跨文件调用。
7. **后续架构项**。再评估 ForestPipeline adapter、完整 P2、细粒度节点模型与报告增强。

## 9. 实施记录要求

开始任何代码修改后，必须恢复并持续维护 `implementation-notes.md`，至少记录：

- file ID 迁移的 canonical 格式、拒绝旧格式策略和下游影响；
- `ToNode` 使用边界，确保不存在手工 ID 拼接；
- forest 局部符号表的作用域、候选歧义和并发隔离策略；
- 跨文件 resolver 的唯一性条件和保守回退 UNRS 策略；
- 每个新 kind 是否参与 JSON、索引、查询和迁移；
- 测试 fixture 更新范围与覆盖率结果。

## 10. 最终验收门槛

```text
go test ./...
go test -cover ./...
```

- 所有新增或修改的提取器模块具备表驱动单元测试。
- 提取器测试覆盖率满足项目要求的 90% 及以上。
- fixture 采用完整字符串断言，不只检查数量。
- 不新增未经确认的 NodeID/ToNode ID 公共键。
- 所有 Node ID、Edge.From 和 Edge.To 均符合统一 canonical 格式。

## 11. 文档与报告版本同步问题

- **结论**：成立。
- **证据摘要**：`issues-and-optimizations.md` 中部分问题引用的报告 D 编号与当前分析报告内容错位：例如 P2-1 标注 D4，但当前报告 D4 对应 file ID 格式；P2-3 标注 D6，但当前报告 D6 对应 Go `implements` 边；P2-2、P2-4 的内容则更接近报告 D8、D9。
- **根因**：问题汇总文档和来源分析报告在多轮更新后未同步编号，属于旧版本文档格式残留。
- **修复**：以当前 JSON、实现和测试代码作为事实来源，重新生成或人工校准 `issues-and-optimizations.md` 的“来源/D 编号”列；不要保留旧编号兼容或双编号映射。
- **验收**：问题台账中的每一个来源 D 编号均能跳转到报告中语义一致的小节；报告更新时同步更新汇总文档。
- **优先级**：P2（文档正确性与问题可追溯性）。

## 12. 源码级复核修订（本节覆盖前文冲突结论）

本节基于对实现、单元测试和测试产物的源码级只读审计形成。若与前文同一问题的结论冲突，以本节为准。

### 12.1 补充阻塞问题：forest Vue 解析退化

- **状态**：成立，作为补充阻塞问题处理；不擅自新增 `P0-4` 编号。
- **现象**：Vue 测试结果仅有 file 节点，未提取 template、script、style 结构。
- **影响**：这不是普通精度偏差，而是该语言样例的整文件级解析退化。
- **修复归属**：将其并入 R4 的 forest 语言修复范围。应显式处理 `template_element`、`script_element`、`style_element`，并由 R1 的严格测试阻止回归。
- **验收**：Vue 结果必须包含非 file 节点，并至少覆盖 template/script/style 的最小结构语义。

### 12.2 P1-1 修订：对象字面量 arrow_field 不是类字段缺陷

- **最终结论**：原条目按“TypeScript 类箭头属性方法 receiver 缺失”的表述不成立。
- **事实**：当前样例为模块级对象字面量 `const handler = { ... }`；查询也专门匹配 object literal pair。现有 `findEnclosingTSContainer` 仅返回 class/interface owner，因此 receiver 为空符合当前模型。
- **处理**：R7 不再作为本轮必要代码修复。后续需先确认 receiver 的产品语义：
  - receiver 仅表示 class/interface type 时，关闭本问题；
  - receiver 需要表达对象变量 owner 时，单独实现 `handler` 等对象 owner；
  - 要支持真正的 `class C { run = () => {} }`，应新增独立测试和需求。
- **测试**：对象字面量与 class arrow property 必须采用两组对照测试，不能混用。

### 12.3 P1-6 修订：跨文件 UNRS 是单文件 Parser 的预期输出

- **最终结论**：现象成立，但 Parser 层不应直接修改为跨文件猜测解析。
- **事实**：`Extractor` 接口明确为单文件提取；Go 调用边先输出 UNRS，仓库级 `resolver3` 在聚合后负责解析并重建边索引。
- **缺口**：当前 `testdata-parser` 的跨文件断言只比较名称，未使用 `toFile`，且反而断言存在 UNRS；未验证 resolver 后 `Edge.To == targetNode.ID`。
- **处理**：R9 调整为“新增 Resolver 集成测试与必要的 resolver 修复”，不是修改单文件 Go Extractor。Resolver 前断言 UNRS，Resolver 后断言真实 canonical Node ID；歧义目标继续保留 UNRS。

### 12.4 P2-4 修订：测试报告还忽略序列化和写文件错误

- **最终结论**：成立。
- **新增根因**：报告模型没有 duration/assertion 明细，且 JSON 序列化、写文件错误被忽略。
- **处理补充**：报告修复除增加 `duration_ms`、断言统计与明细外，必须返回并处理 `json.MarshalIndent`、`os.WriteFile` 的错误；测试写入临时目录或内存 writer，禁止覆盖仓库结果文件。

### 12.5 P2-8 修订：assertionRegistry 仅覆盖 Go/TypeScript 已由源码确认

- **最终结论**：成立。
- **事实**：`assertionRegistry` 只注册 Go FullDemo、TypeScript FullDemo、Go/TypeScript VulnScenarios 及 Go negative test；非 Go/TS 的未注册文件在 `runAssertions` 中直接静默返回。组级断言也只注册 Go。
- **处理补充**：R1/R8 必须新增 `TestAssertionRegistryCoverage`，表驱动枚举每种语言的关键文件；预期文件没有精确断言时应失败或输出明确 warning，不能静默跳过。

### 12.6 P0-3 修订：file ID 迁移的明确入口范围

file 节点绕过 `ToNode.ToNodeID()` 的入口至少包括：

- `pipeline/handler.go`；
- `forest/extractor.go`；
- `direct/mybatis/extractor.go`。

迁移必须让同一个 canonical `fileID` 同时用于 file node 的 `ID`、`NodeEmitter.FileID` 与所有文件相关边的 `From`。建议采用：

```go
fileID := basetypes.ToNode{
    NodeKind:   basetypes.KindFile,
    Name:       filePath,
    FilePath:   filePath,
    StartLine:  1,
    StartCol:   0,
    Language:   language,
    IsResolved: true,
}.ToNodeID()
```

该示例说明调用方式，不允许实现时手工拼接字符串。旧纯路径 ID 不保留兼容。

### 12.7 P2-1、P2-2 的源码级定位补充

- **P2-1**：泛型 receiver `Container[T]` 被用于精确名称匹配，而 AST 声明为 `Container`，导致 `member_of` 未发射。保留原始 receiver Meta，但 owner 查找应使用归一后的基础类型名。
- **P2-2**：TypeScript 参数、返回值和泛型约束的类型引用路径错误使用 `KindFunction`。这些路径必须统一改为 `KindType`；迁移后不保留 `UNRS::[function]::[string]` 旧格式兼容。

### 12.8 修订后的必要修复范围

| 修复项 | 修订后状态 |
|---|---|
| R1 测试护栏与断言注册覆盖 | 保留并提升优先级；包含 forest 严格断言和 `TestAssertionRegistryCoverage` |
| R2 file ID canonical 迁移 | 保留；覆盖 Pipeline、Forest、MyBatis 与文件相关边 |
| R3 forest 同文件 calls | 保留；仅唯一可信解析 |
| R4 forest 语言问题 | 扩展为 Vue 退化、Haskell 误提取/import、Solidity constructor/event |
| R5 Solidity 分类 | 并入 R4，保留其验收内容 |
| R6 Go 泛型 receiver | 保留 |
| R7 TypeScript arrow field | 从必要修复中移除，等待 receiver 产品语义确认 |
| R8 内置类型与报告增强 | 保留；包括 TypeScript `KindType` 修复和报告错误处理 |
| R9 跨文件调用 | 改为 Resolver 集成测试与 resolver 阶段修复，不在单文件 Extractor 猜测跨文件目标 |

