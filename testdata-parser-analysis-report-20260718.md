# testdata-parser 语法解析器测试用例分析报告

> 本报告基于 2026-07-18 18:45 本地重新运行 `parser/testdata-parser` 后生成的
> `parser/testdata-parser-results/*.json` 解析产物编写，并按
> `parser/语法解析器测试用例分析报告要求.md` 的章节要求整理。

## 一、报告概况

| 项目 | 内容 |
| :--- | :--- |
| 测试模块 | `github.com/winezer0/parser/testdata-parser` |
| 测试命令 | `go test ./testdata-parser -v -count=1 -timeout 15m` |
| 测试时间 | 2026-07-18 |
| 测试结果 | PASS |
| Go 汇总耗时 | `ok github.com/winezer0/parser/testdata-parser 19.607s` |
| JSON 结果目录 | `parser/testdata-parser-results/` |
| JSON 文件数 | 16 |
| 解析源文件数 | 80 |
| 总节点数 | 972 |
| 总边数 | 2272 |

补充说明：

- 首次执行完整包测试时触发了较重的 Go/cgo 编译链路，前两次命令在 120 秒内未返回；清理残留 `go.exe` 后，先单跑 `TestGoVulnScenarios` 通过，再完整运行全部用例通过。本轮修复后再次运行 `go test ./testdata-parser -v -count=1 -timeout 15m` 与 `go test ./...`，均已通过。
- 解析 JSON 时必须使用 UTF-8 读取；PowerShell 默认编码会破坏包含中文 `doc` 元数据的 `gofulldemo.json`，导致误报 JSON 非法。
- `TestGoFullDemo` 中 `go.mod` 被测试 harness 记录为 `unknown language` 并跳过，未进入 JSON 解析结果。

## 二、解析目标源文件概览

本次测试覆盖 basedemo 与 fulldemo 两类数据：

- basedemo：C、C++、C#、Go、Java、JavaScript、Kotlin、PHP、Python、Rust、TypeScript。
- fulldemo：Go、Java、Kotlin、Python、TypeScript。

逐个测试用例概览：

| JSON 文件 | 用例 | 源文件数 | Nodes | Edges | UNRS To | UNRS From | 结果 |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | :--- |
| `c_lang.json` | C basedemo | 7 | 34 | 78 | 41 | 12 | PASS |
| `cpp.json` | C++ basedemo | 7 | 46 | 90 | 21 | 4 | PASS |
| `csharp.json` | C# basedemo | 6 | 55 | 119 | 37 | 13 | PASS |
| `go.json` | Go basedemo | 7 | 42 | 121 | 59 | 12 | PASS |
| `gofulldemo.json` | Go fulldemo | 5 | 221 | 606 | 245 | 45 | PASS |
| `java.json` | Java basedemo | 8 | 59 | 149 | 43 | 7 | PASS |
| `javafulldemo.json` | Java fulldemo | 1 | 40 | 92 | 25 | 6 | PASS |
| `javascript.json` | JavaScript basedemo | 6 | 40 | 79 | 39 | 2 | PASS |
| `kotlin.json` | Kotlin basedemo | 6 | 46 | 112 | 45 | 11 | PASS |
| `kotlinfulldemo.json` | Kotlin fulldemo | 1 | 41 | 90 | 33 | 7 | PASS |
| `php.json` | PHP basedemo | 6 | 34 | 75 | 28 | 7 | PASS |
| `pyfulldemo.json` | Python fulldemo | 1 | 45 | 118 | 51 | 13 | PASS |
| `python.json` | Python basedemo | 6 | 42 | 98 | 40 | 8 | PASS |
| `rust.json` | Rust basedemo | 6 | 57 | 108 | 43 | 9 | PASS |
| `tsfulldemo.json` | TypeScript fulldemo | 1 | 139 | 274 | 104 | 7 | PASS |
| `typescript.json` | TypeScript basedemo | 6 | 31 | 63 | 34 | 0 | PASS |

## 三、解析结果分类与数量统计

### 3.1 总体统计

| 指标 | 值 |
| :--- | ---: |
| JSON 用例数 | 16 |
| 源文件数 | 80 |
| 总节点数 | 972 |
| 总边数 | 2272 |
| `to` 为 `UNRS::` 的边 | 888 |
| `from` 为 `UNRS::` 的边 | 163 |
| 完全重复边组 | 20 |
| 孤立节点 | 0 |
| 非 `NODE::`/`UNRS::` 前缀 ID 记录 | 0 |
| 嵌套 `UNRS` 记录 | 11 |

### 3.2 节点类型分布

| 节点类型 | 数量 |
| :--- | ---: |
| `param` | 214 |
| `import` | 117 |
| `function` | 111 |
| `method` | 101 |
| `local` | 95 |
| `type` | 84 |
| `file` | 80 |
| `variable` | 43 |
| `field` | 42 |
| `closure` | 18 |
| `interface` | 18 |
| `generic_param` | 13 |
| `string` | 7 |
| `package` | 6 |
| `macro` | 5 |
| `enum_member` | 4 |
| `config_key` | 4 |
| `event` | 3 |
| `column` | 2 |
| `table` | 2 |
| `constant` | 3 |

### 3.3 边类型分布

| 边类型 | 数量 | 说明 |
| :--- | ---: | :--- |
| `defines` | 373 | 文件定义符号 |
| `member_of` | 297 | 成员归属 |
| `calls` | 206 | 调用关系 |
| `typed_as` | 179 | 类型标注 |
| `param_of` | 178 | 参数归属 |
| `returns` | 158 | 返回类型或返回关系 |
| `imports` | 136 | 导入关系 |
| `arg_of` | 129 | 实参到被调函数 |
| `contains` | 117 | 文件包含节点 |
| `returns_to` | 98 | 调用返回值流向 |
| `value_flow` | 97 | 值流关系 |
| `reads` | 79 | 字段/变量读取 |
| `references` | 76 | 引用关系 |
| `extends` | 29 | 继承关系 |
| `writes` | 29 | 写入关系 |
| `composes` | 19 | 组合类型关系 |
| `emits` | 11 | 事件/日志/错误信息发射 |
| `implements` | 11 | 接口实现 |
| `captures` | 10 | 闭包捕获 |
| `instantiates` | 9 | 实例化 |
| 其他低频边 | 31 | `throws`、`annotated`、`reads_config`、`handles_route`、`listens_on` 等 |

## 四、准确性分析

### 4.1 完全正确的解析

- 所有 16 个测试用例均 PASS，未出现 `nil result`、无节点、仅文件节点等基础解析失败。
- Go basedemo 的跨文件断言通过，`VulnChild`、`InterfaceImpl`、`RunByChild`、`RunByInterface` 等关键符号可在组内匹配。
- Go fulldemo 对基础类型、函数、方法、调用/数据流、框架语义均有专项断言覆盖，当前全部通过。
- TypeScript basedemo 与 fulldemo 的核心断言通过，能够提取接口、类、方法、函数、导入、继承/实现和调用边。
- Java Spring、Go framework、Python fulldemo 等用例已能输出 `event`、`config_key`、`table`、`column`、`reads_config`、`models_table`、`queries` 等框架/数据访问类节点和边。

### 4.2 部分正确或存在局限的解析

- `UNRS` 使用比例仍偏高但已明显下降：`to` 为 `UNRS::` 的边 888 条，占总边数约 39.1%；`from` 为 `UNRS::` 的边 163 条，占总边数约 7.2%。解析器阶段允许跨文件/外部符号未解析占位，但当前文件内 `param/local` 已不应再输出 unresolved 端点。
- 多语言 `import.meta.is_external` 语义不一致：Go 标准库为 `false`、第三方为 `true`，但 Go basedemo 项目内模块也为 `true`；Java/Kotlin/PHP/C 部分项目内导入也被标为 `true`；Python/JS/TS/Rust 的相对导入多数为 `false`。
- Go `returns_to` 存在嵌套 ID，例如 `UNRS::[function]::[UNRS::[method]::[Get]...]`，这说明某些调用目标已先格式化成字符串后又被包装为新的 ToNode。
- 边端点统一格式问题已修复：当前所有边端点均以 `NODE::` 或 `UNRS::` 开头，未再检出原始文件路径、`db::`、`col::` 等非统一 ID。
- Java `cmd_exec/CmdController.java` 的 Spring route `event:/` 已通过 `handles_route` 连接到同文件 handler 方法，本轮复测孤立节点数为 0。
- 完全重复边有 20 组，集中在 Java/C# 字段读写、Go/Kotlin 参数流、TypeScript import/call、Go references 等场景。
- 语义断言覆盖不均衡：当前 `assertionRegistry` 主要覆盖 Go、TypeScript 和 Go fulldemo；C/C++/C#/Java/JavaScript/Kotlin/PHP/Python/Rust 更多依赖通用非空校验和少量 harness 校验，PASS 不等价于语义完全正确。

### 4.3 精度指标

| 指标 | 值 | 解读 |
| :--- | ---: | :--- |
| 用例通过率 | 100% | 16/16 PASS |
| 文件解析通过率 | 100% | JSON 中 80 个源文件均无 error |
| `UNRS To` 占比 | 39.1% | 未解析目标仍较多，主要应交由 codeindex/resolver 处理 |
| `UNRS From` 占比 | 7.2% | 当前文件 `param/local` 已收敛，剩余主要集中在调用返回值等占位来源 |
| 重复边组 | 20 | 需要去重或解释多语义来源 |
| 孤立节点 | 0 | Java route event 已连接 |
| ID 前缀异常 | 0 | 非统一端点已收敛 |

## 五、已解决问题与剩余缺陷

### 5.1 已解决问题

| 编号 | 原问题 | 修复结果 | 验证结论 |
| :--- | :--- | :--- | :--- |
| R1 | Java Spring route `event:/` 节点孤立 | `CmdController.java` 内 route event 已补同文件 `handles_route`，handler 方法指向 route event；跨文件调用链仍留给 codeindex | 孤立节点从 1 降为 0，`java.json` 边数从 148 增至 149 |
| R2 | 当前文件 `param/local` 端点大量生成 `UNRS::` | pipeline P2 后增加当前文件 `param/local` 绑定收敛，节点和边端点统一改写为真实 `NODE::` | `UNRS From` 从 506 降至 163，`UNRS To` 从 963 降至 888 |
| R3 | Go dataflow 合成 `UNRS::[param]`，真实 param 节点列号退化为 0 或端点列号为 -1 | Go 参数节点改用参数 identifier 的真实 AST 行列；dataflow 通过 `param_of` 反查真实参数节点 ID；`MetaPosition` 按每个 identifier 递增 | `parser/testdata-parser-results` 中未检出 `UNRS::[param]` 或 `UNRS::[local]` |
| R4 | 边端点仍存在原始文件路径、`db::`、`col::` 等非统一 ID，共 34 条 | Go/PHP 顶层 caller fallback 改为 file node；SQL table/column ID 改为 `ToNode` 统一格式 | 非 `NODE::`/`UNRS::` 边端点从 34 降为 0，未检出 `db::`/`col::` |

### 5.2 当前剩余缺陷

| 编号 | 严重程度 | 问题 | 影响范围 |
| :--- | :--- | :--- | :--- |
| D1 | 高 | Go `returns_to` 仍有 11 条嵌套 `UNRS` | ToNode 规范、调用返回值解析、后续 ID 解析 |
| D2 | 中高 | `import.meta.is_external` 跨语言语义不一致 | 工作区内部模块识别、依赖边解析、跨文件 resolver |
| D3 | 中 | 重复边未在 parser 阶段收敛，当前重复边组为 20 | 图膨胀、后续打分/路径搜索噪声 |
| D4 | 中 | 多数语言缺少专项语义断言 | 测试 PASS 的置信度不足 |
| D5 | 低 | `go.mod` 在 fulldemo 测试中被跳过 | 模块名、依赖、import origin 辅助信息缺失 |
| D6 | 低 | Windows PowerShell 默认编码会误读 JSON 中文元数据 | 报告/分析工具稳定性 |

### 5.3 新发现问题

| 编号 | 严重程度 | 问题 | 当前状态 |
| :--- | :--- | :--- | :--- |
| N1 | 中 | Go grouped params（如 `func Add(a, b int)`）原先按 `parameter_declaration` 递增位置，导致同一声明内多个参数共享 `MetaPosition` | 已随 R3 修复，新增 `TestGoParamNodesUseIdentifierColumns` 覆盖 |
| N2 | 中 | 当前 `UNRS To` 仍有 888 条，主要是跨文件/外部 call、type、method 等符号；parser 单文件边界内不应继续扩展到跨文件解析 | 待 codeindex resolver/semantic 承接 |
| N3 | 中 | 非统一端点分布已收敛为四类：Go `references.from` 原始路径 28 条、PHP `calls.from` 原始路径 3 条、`db::` 1 条、`col::` 2 条 | 已随 R4 修复 |

## 六、优化方案

1. 统一 ID 生成入口。
   所有节点和边端点必须通过 `basetypes.ToNode` 或统一 Node/Edge emitter 生成，禁止直接使用文件路径、`db::`、`col::` 或已经格式化过的 `UNRS` 字符串再次包装。

2. 修复 Go `returns_to` 嵌套 `UNRS`。
   在 Go 调用返回值处理处保留结构化 callee 描述，最后一次性生成 ToNode；增加断言：任意 ID 中不得出现 `UNRS::.*UNRS::`。

3. 规范 import origin。
   建议将 `is_external` 扩展或替换为 `origin_tier`：`workspace`、`stdlib`、`third_party`、`unknown`。如果保留 boolean，应明确其含义并在所有语言中统一：项目内导入为 `false`，标准库和第三方为 `true`，或反向但必须文档化。

4. 增加 parser 阶段去重。
   在 ExtractionResult 输出前按 `from + to + kind + line + stable(meta)` 去重；对确实有多来源的边，在 `meta.via` 或 `meta.reason` 中保留来源，而不是输出重复边。

5. 保持框架事件节点连接断言。
   Java Spring `event` 已与同文件处理方法建立 `handles_route`；后续应把 `event` 节点不得孤立加入全局或 Java 专项 invariant，避免回归。

6. 扩大专项断言覆盖。
   为 Java、Python、Kotlin、PHP、C#、C/C++、Rust、JavaScript 增加基于硬编码源码的表驱动断言，至少覆盖节点存在、关键边完整字符串、import origin、ID 前缀合法、无嵌套 UNRS、无重复边。

7. 把 JSON 合法性和 ID 规范加入测试。
   测试生成 JSON 后立即 UTF-8 读取并 `json.Unmarshal` 校验；增加全局 invariant：所有 edge endpoint 必须是 `NODE::` 或 `UNRS::`，除非在白名单中有明确说明。

8. 纳入模块文件辅助解析。
   对 `go.mod`、`package.json`、`tsconfig.json` 等非源码文件可不进入语法树解析，但应被测试 harness 作为 workspace/module context 读取，用于改进 package/import 判定。

## 七、后续验证建议

- 修复 D1-D3 后优先运行：`go test ./testdata-parser -run "TestGoVulnScenarios|TestGoFullDemo|TestPHPVulnScenarios|TestJavaVulnScenarios" -v -count=1`。
- 补齐全局 invariant 后运行完整套件：`go test ./testdata-parser -v -count=1 -timeout 15m`。
- 对报告生成脚本或手动分析脚本统一使用 UTF-8 输入，避免把中文元数据误读为 JSON 结构错误。
