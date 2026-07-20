# testdata-parser / testdata-forest 解析结果分析报告

## 一、报告概览

- 测试时间：2026-07-20
- 测试范围：parser/testdata-parser、parser/testdata-forest
- 结果文件：testdata-parser-results/*.json、testdata-forest-results/*.json
- 执行命令：
  - go test ./testdata-parser -v -count=1 -timeout 15m：通过，ok github.com/winezer0/parser/testdata-parser 2.178s
- go test ./testdata-forest -v -count=1 -timeout 15m：通过，ok github.com/winezer0/parser/testdata-forest 0.067s
- go test ./... -count=1：通过
- git diff --check：通过
- 结构扫描：parser/languages raw ToNodeID 调用 0；ToNodeIDWithContext nil 调用 0；production language meta magic key 0；raw NODE/UNRS 仅剩注释说明。

## 二、解析目标概览

### 2.1 testdata-parser

覆盖 16 个结果集、80 个源码文件，语言包括 C、C++、C#、Go、Java、JavaScript、Kotlin、PHP、Python、Rust、TypeScript 及 full demo 场景。

| 结果文件 | 文件数 | Nodes | Edges | UNRS To | Top Node Kinds | Top Edge Kinds |
| :--- | ---: | ---: | ---: | ---: | :--- | :--- |
| c_lang.json | 7 | 48 | 78 | 19 | function:8, file:7, import:7, param:7 | arg_of:12, defines:11, calls:9, contains:7 |
| cpp.json | 7 | 51 | 90 | 17 | import:11, type:10, param:10, file:7 | defines:13, contains:11, imports:11, member_of:11 |
| csharp.json | 6 | 70 | 116 | 15 | type:15, method:10, import:8, param:8 | defines:17, member_of:16, returns:10, returns_to:9 |
| go.json | 7 | 51 | 119 | 28 | type:10, file:7, param:7, import:6 | calls:17, defines:16, references:11, member_of:10 |
| gofulldemo.json | 5 | 259 | 604 | 49 | function:51, type:43, local:31, param:29 | defines:110, member_of:67, references:62, calls:56 |
| java.json | 8 | 69 | 143 | 20 | type:15, method:13, param:13, import:11 | defines:25, member_of:17, param_of:13, contains:11 |
| javafulldemo.json | 1 | 48 | 90 | 0 | method:10, param:9, type:6, variable:4 | defines:22, member_of:18, typed_as:12, param_of:9 |
| javascript.json | 6 | 48 | 80 | 19 | type:9, param:7, file:6, import:6 | defines:11, returns:10, member_of:10, typed_as:8 |
| kotlin.json | 6 | 53 | 109 | 35 | param:13, type:9, file:6, method:6 | member_of:19, defines:16, calls:13, reads:10 |
| kotlinfulldemo.json | 1 | 52 | 105 | 7 | param:20, method:8, function:7, type:6 | member_of:22, defines:21, param_of:11, typed_as:11 |
| php.json | 6 | 40 | 75 | 16 | param:10, type:8, import:7, file:6 | member_of:11, defines:10, calls:10, contains:7 |
| pyfulldemo.json | 1 | 62 | 118 | 14 | param:13, function:12, type:8, variable:7 | defines:21, returns_to:16, param_of:13, typed_as:13 |
| python.json | 6 | 57 | 98 | 20 | type:16, import:8, method:7, param:7 | defines:18, imports:12, member_of:9, contains:8 |
| rust.json | 6 | 80 | 107 | 10 | param:19, type:15, function:11, method:7 | member_of:24, calls:16, param_of:13, arg_of:10 |
| tsfulldemo.json | 1 | 152 | 276 | 51 | param:41, function:33, local:20, type:17 | member_of:51, defines:48, typed_as:35, param_of:32 |
| typescript.json | 6 | 35 | 63 | 28 | import:7, type:7, file:6, param:5 | imports:15, defines:8, contains:7, calls:6 |

### 2.2 testdata-forest

覆盖 7 个弱语义/补充语言结果集、7 个源码文件。

| 结果文件 | 文件数 | Nodes | Edges | UNRS To | Top Node Kinds | Top Edge Kinds |
| :--- | ---: | ---: | ---: | ---: | :--- | :--- |
| crystal.json | 1 | 6 | 8 | 0 | method:3, type:2, file:1 | defines:5, member_of:3 |
| dotenv.json | 1 | 6 | 5 | 0 | variable:5, file:1 | defines:5 |
| elm.json | 1 | 9 | 10 | 2 | type:4, function:3, file:1, package:1 | defines:8, calls:2 |
| gotmpl.json | 1 | 3 | 4 | 2 | function:2, file:1 | defines:2, references:2 |
| haskell.json | 1 | 11 | 14 | 3 | type:5, function:4, file:1, import:1 | defines:9, calls:3, imports:1, contains:1 |
| solidity.json | 1 | 6 | 8 | 0 | type:2, method:2, file:1, import:1 | defines:4, member_of:2, imports:1, contains:1 |
| vue.json | 1 | 1 | 0 | 0 | file:1 | 无 |

## 三、总量统计

### 3.1 testdata-parser 总量

| 指标 | 值 |
| :--- | ---: |
| 源文件数 | 80 |
| 节点数 | 1175 |
| 边数 | 2271 |
| UNRS To | 348 |
| 节点类型数 | 21 |
| 边类型数 | 31 |

节点类型分布：param 218、type 200、function 149、import 117、method 104、local 95、file 80、field 55、variable 43、constant 32，其余为 interface/closure/generic_param/event/table 等。

边类型分布：defines 375、member_of 301、calls 206、typed_as 185、param_of 180、returns 160、imports 136、arg_of 125、contains 117、returns_to 99，其余为 value_flow/reads/references/extends/implements/framework edges 等。

Edge Source 分布：空值 1679、unknown 386、local 87、import 67、std 40、dep 12。空值主要来自结构边、数据流边、成员边等非 import/source 分类边。

### 3.2 testdata-forest 总量

| 指标 | 值 |
| :--- | ---: |
| 源文件数 | 7 |
| 节点数 | 42 |
| 边数 | 49 |
| UNRS To | 7 |
| 节点类型数 | 7 |
| 边类型数 | 6 |

节点类型分布：type 13、function 9、file 7、method 5、variable 5、import 2、package 1。

边类型分布：defines 33、member_of 5、calls 5、references 2、imports 2、contains 2。

## 四、正确性分析

### 4.1 完全正确或已验证项

- 所有 testdata-parser / testdata-forest 子测试通过，生成 JSON 无运行时失败。
- P0 结构边稳定：defines、contains、member_of、imports 在主语言中均有输出。
- 函数/方法/类型/参数/导入节点覆盖稳定，full demo 场景已覆盖字段、局部变量、常量、闭包、泛型参数、配置键、事件、表/列等扩展节点。
- TypeScript interface heritage、PHP use/import type、Java React Native module/Fabric props、Kotlin object/companion、C signature、Rust impl/trait 已有语义断言覆盖。
- ParserContext 深入接入后的节点/边上下文字段未触发 AddBatch 前置检查；本轮 go test ./... 通过。
- parser-owned materializer 边界已审计：只实体化 parser 可证明的 constant/builtin/std endpoint；跨文件函数、first-party 未解析类型、动态 receiver 方法保持 UNRS，留给 resolver。
- raw ID / meta magic string 治理保持收敛：本轮顺手把 langutils local binding rewrite 改为 ParserContext-aware ID 生成。

### 4.2 部分正确项

- UNRS To=348 仍存在，但当前分类大多属于跨文件、动态派发、import 包绑定或 framework runtime 绑定，不能由 parser 单文件阶段强行解析。
- Edge.Source 在 import/source 相关边上已统一，但大量结构边为空是预期行为；如果后续查询层需要统一过滤，需要定义 结构边 source 是否应为空的独立规范。
- testdata-forest 是弱语义解析覆盖，当前更偏基础结构提取；Vue 当前只输出 file node，说明 forest 层对嵌入 JS/TS/template 语义还未展开。

## 五、缺陷与优化方案

| ID | 缺陷/限制 | 严重程度 | 影响范围 | 优化方案 | 优先级 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| D1 | UNRS To 仍有 348 个 | 中 | 跨文件调用、动态方法、import、继承/组合 | 只处理同文件唯一可证明目标；其余保持 resolver-owned | P1 |
| D2 | UNRS From 仍有 53 个，集中在 returns_to/value_flow/arg_of | 中 | 数据流、调用返回值、参数流 | 按语言补同文件 AST 证据，不做名称猜测 | P1 |
| D3 | testdata-forest 的 Vue 仅 file node | 中 | Vue 单文件组件语义 | 后续单独设计 Vue script/template 分层提取，不在 forest 通用层猜测 | P2 |
| D4 | forest 结果 Edge.Source 全为空 | 低 | forest 弱语言 source 分类 | 仅在新增 import/source 语义时补充，不要求结构边统一设置 | P2 |
| D5 | testdata-parser source 仍有 unknown=386 | 中 | 动态/无法确定来源边 | 对 import/call/type 场景继续细化 Source；结构边不强制填充 | P1 |

## 六、parser-owned materializer 边界审计

当前允许 materialize 的范围：

1. 字面量常量：KindConstant。
2. 语言 builtin 类型/函数：如基础类型、语言内建函数。
3. 标准库符号：来自 stdlib catalog 或明确标准库包的符号。

当前明确禁止 materialize 的范围：

1. 跨文件函数/方法调用目标。
2. first-party 未解析类型、继承、组合、接口实现目标。
3. 动态 receiver 方法、动态属性、框架运行时绑定。
4. import 包路径到 workspace 文件/包的绑定。

本轮新增负向断言覆盖：

- cross-file function：保持 unresolved，不新增 node。
- first-party inherited type：保持 unresolved，不新增 node。
- dynamic receiver method：保持 unresolved，不新增 node。

结论：materializer 边界清晰，当前不应继续扩大规则；后续每新增一条 materialization 规则，必须同时添加正向和负向语义断言。

## 七、测试覆盖质量评估

| 断言类型 | 当前状态 | 说明 |
| :--- | :--- | :--- |
| E2E JSON 生成 | 已覆盖 | testdata-parser / testdata-forest 均生成结果并通过 |
| 语言语义断言 | 已覆盖主路径 | Go/TS/PHP/Java/Kotlin/C/Rust/Python 等已有重点断言 |
| ParserContext scoped 输出 | 已覆盖 | parser/direct/forest/indexer 相关路径已有回归 |
| Materializer 边界 | 已增强 | 新增三类 resolver-owned 负向边界 |
| 结构治理 | 已覆盖 | 当前生产文件/函数长度、raw ID、raw meta key 均已收敛 |

不足：跨文件 resolver 端到端不属于 parser 测试职责；Vue/forest 弱语言的深语义覆盖仍薄。

## 八、后续优先级

| 优先级 | 任务 | 预期收益 |
| :--- | :--- | :--- |
| P1 | 收敛同文件可证明 UNRS From | 降低数据流边 unresolved，提升调用返回/参数链质量 |
| P1 | 收敛同文件唯一 UNRS To | 提升同文件调用、类型、常量引用准确率 |
| P1 | 继续补 Python/C#/JS/TS 输出质量断言 | 防止后续语义回退 |
| P2 | Vue forest 深语义拆层 | 改善 SFC script/template 识别 |
| P2 | Source unknown 分类治理 | 提升查询侧 source 过滤质量 |

## 九、总结

当前 parser 主线测试和 forest 测试全部通过，结构治理和上下文接入保持稳定。主要剩余问题不是运行失败，而是 parser/resolver 边界内的语义精度：parser 只能继续收敛同文件、AST 可证明的 UNRS；跨文件、动态派发和框架运行时绑定应继续保持 resolver/codeindex 责任。
