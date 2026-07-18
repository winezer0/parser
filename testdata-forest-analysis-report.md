# testdata-forest 解析结果分析报告

> 基于 `testdata-forest/` 目录下 7 个 forest 通用解析器测试用例的执行结果生成的端到端分析报告。

---

## 一、报告概述

- **测试文件**: `testdata-forest/forest_test.go`（`foresttest` 包）。
- **测试用例**: `TestForestAllLanguages`，子用例 `elm` / `gotmpl` / `vue` / `haskell` / `crystal` / `solidity` / `dotenv`，共 7 个。
- **测试时间**: 本报告基于已落盘的 JSON 结果文件（位于 `testdata-forest-results/`，执行日期与原始测试运行同步）。
- **测试结果**: **全部通过**（`pass: true` × 7），原始测试用例通过率 100%。`checkResult` 仅检查 `result != nil` 与 `len(nodes) > 0` 两项基本约束，未对解析内容的语义完整性做断言。
- **耗时**: 未在 JSON 中暴露 per-test 时延；测试采用顺序遍历 `testLanguages` 的方式，单文件开销取决于 forest 走的是 `extractByTags` 还是 `extractByWalker` 路径以及 tags.scm 的复杂度。
- **目标源文件**: 位于 `testdata/forest/<lang>/demo.<ext>`，每语言一个最小可解析示例文件（3 ~ 26 行）。
- **JSON 报告文件**: `testdata-forest-results/<lang>.json` 共 7 份，单文件 0.4 KB ~ 5.7 KB。
- **被测组件**: `forest` 包（`forest.Extractor`），与 11 个手写语言提取器（位于 `languages/*`）不同，forest 直接实现 `basetypes.Extractor`，**不走 `ExtractPipeline`**，**不挂任何 P2 后处理接口**（无 DataflowProcessor、CallProcessor、ClosureProcessor 等）。

---

## 二、解析目标源文件概览

所有 7 个 demo 文件位于 `testdata/forest/<lang>/` 目录下，forest 测试通过 `filepath.Walk` 递归读取。每个 demo 都是该语言最典型的语法片段，覆盖：模块声明、类型/类/合约、函数/方法、导入语句、模板指令、环境变量等场景。

| 文件路径 | 语言 | 行数 | 说明 |
| :--- | :--- | :--- | :--- |
| `testdata/forest/crystal/demo.cr` | Crystal | 17 | 模块 `Demo` 内嵌 `Greeter` 类与模块级方法 `run`，含属性、构造器、实例方法 |
| `testdata/forest/dotenv/demo.env` | dotenv | 8 | 5 个 `KEY=VALUE` 环境变量，按 `Database` / `App` 分组并带注释 |
| `testdata/forest/elm/demo.elm` | Elm | 12 | 模块 `Demo`、自定义联合类型 `Color`、3 个函数 `add`/`greet`/`apply` |
| `testdata/forest/gotmpl/demo.gotmpl` | Go template | 3 | 两个 `define` 块 + 一次 `template` 引用，含 `{{.Title}}` / `{{.Year}}` 字段访问 |
| `testdata/forest/haskell/demo.hs` | Haskell | 17 | 两条 import（`Data.List`、`Data.Map`）、模块声明、自定义类型、类型别名、3 个函数 |
| `testdata/forest/solidity/demo.sol` | Solidity | 22 | SPDX 头、`pragma`、import、合约 `Counter`、状态变量、事件、构造器、2 个方法 |
| `testdata/forest/vue/demo.vue` | Vue SFC | 25 | 单文件组件，含 `<template>` / `<script>` / `<style scoped>` 三段，组件对象含 `data` 和 `methods` |

合计 **7 个源文件**，共 **104 行源代码**。

---

## 三、解析结果分类与数量统计

### 3.1 每个文件的解析统计

下表汇总 7 个 demo 文件的节点 / 边数量、覆盖的节点 / 边类型。vue 仅有 file 节点且 `edges: null`，是结果集里的显著反例。

| 文件 | Nodes | Edges | Node Kinds | Edge Kinds |
| :--- | :---: | :---: | :--- | :--- |
| `crystal/demo.cr` | 6 | 8 | file, type, method | defines, member_of |
| `dotenv/demo.env` | 6 | 5 | file, variable | defines |
| `elm/demo.elm` | 9 | 10 | file, package, type, function | defines, calls |
| `gotmpl/demo.gotmpl` | 3 | 4 | file, function | defines, references |
| `haskell/demo.hs` | 11 | 14 | file, type, function, import | defines, calls, imports, contains |
| `solidity/demo.sol` | 6 | 8 | file, type, method, import | defines, member_of, imports, contains |
| `vue/demo.vue` | 1 | 0 | file | (none) |
| **合计** | **42** | **49** | **7 种** | **6 种** |

> 备注：vue 的 `edges` 字段在 JSON 中为 `null`，而非空数组；其它文件都是正常数组。该差异在测试断言中不被检查，因为 `checkResult` 只看节点非空。

### 3.2 节点类型分布（总计）

下表覆盖全部 42 个节点，按 `kind` 汇总。占比基于 42 个总节点。

| 节点类型 | 数量 | 占比 |
| :--- | :---: | :---: |
| `file` | 7 | 16.67% |
| `type` | 13 | 30.95% |
| `function` | 9 | 21.43% |
| `variable` | 5 | 11.90% |
| `method` | 5 | 11.90% |
| `import` | 2 | 4.76% |
| `package` | 1 | 2.38% |
| **合计** | **42** | **100.00%** |

观察：

- `type` 节点最多，与本次 demo 多以"类型定义"为核心（Crystal 类、Elm/Haskell ADT、Solidity 合约）一致。
- `function` 与 `method` 共 14 个（9 + 5），forest 用 `method` 标记带接收者的函数（Crystal 实例方法、Solidity 合约方法），用 `function` 标记顶级或无接收者函数。
- `import` 仅 2 个（Haskell `Data.List`、Solidity `"./other.sol"`），由 `extractImports` 独立扫描生成，与 walker/tags 路径无关。
- 缺失节点类型：`class` / `interface` / `struct` / `enum` / `trait` / `field` / `constant` / `parameter` / `local` 等在 11 个手写提取器中常见的细粒度类型在 forest 输出里全部缺席。

### 3.3 边类型分布（总计）

下表覆盖全部 49 条边，按 `kind` 汇总。

| 边类型 | 数量 | 占比 | 说明 |
| :--- | :---: | :---: | :--- |
| `defines` | 33 | 67.35% | 文件节点 → 它内部定义的 type/function/method/variable/package |
| `member_of` | 5 | 10.20% | 方法 → 所属 type（Crystal / Solidity） |
| `calls` | 5 | 10.20% | 全部为 unresolved（目标 `UNRS::[function]::[<name>]::[]::[-1]::[-1]`） |
| `references` | 2 | 4.08% | gotmpl 文件 → `{{.Field}}` 字段引用 |
| `imports` | 2 | 4.08% | 文件 → import 节点 |
| `contains` | 2 | 4.08% | 文件 → import 节点（与 `imports` 同源、由 `extractImports` 一起发射） |
| **合计** | **49** | **100.00%** | |

观察：

- `defines` 占近三分之二，符合 forest "基础签名提取" 的定位。
- `calls` 全部为 unresolved，意味着 forest 没有跨文件符号解析能力，也无法在同文件内把 Elm/Haskell 函数调用关联到本文件已定义的函数节点（详见第四节缺陷分析）。
- 缺失边类型：`extends` / `implements` / `uses` / `param_of` / `returns` / `throws` / `reads` / `writes` / `dataflow` 等深度关系边在本次结果里全部缺席。

---

## 四、准确性分析

### 4.1 完全正确的解析

下列场景的解析结果与源代码语义完全一致，且 forest 没有越权产出多余节点。

- **dotenv 变量提取**：5 个 `KEY=VALUE`（`DB_HOST`、`DB_PORT`、`DB_NAME`、`APP_ENV`、`APP_DEBUG`）全部产出 `variable` 节点，每个节点 `Meta.value` 携带等号右侧文本，与源文件逐字匹配。第 1、6 行的注释 `# Database` / `# App` 未被错误识别为变量。
- **Crystal 类成员归属**：`Greeter` 类下两个实例方法 `initialize` / `greet` 通过 `member_of` 正确归属到 `Greeter`，模块级方法 `run` 通过 `member_of` 归属到外层 `Demo` 模块。
- **Solidity 合约方法归属**：`increment` / `getCount` 通过 `member_of` 归属到 `Counter` 合约。
- **Solidity import**：`.sol` 文件路径 `./other.sol` 被识别为 import 节点，同时产生 `imports` + `contains` 两条边，与 `extractImports` 设计预期一致。
- **Elm 模块声明**：`module Demo exposing (..)` 被识别为 `package` 节点，`Demo` 作为 QualName。
- **gotmpl 模板定义 + 字段引用**：两个 `define` 块生成 `function` 节点，`{{.Title}}` / `{{.Year}}` 通过 walker 的 gotmpl 特殊分支转成 `references` 边，**没有**误生成字段定义节点，符合 walker 中 `if e.language == "gotmpl" && kind == basetypes.KindField` 的设计意图。
- **Haskell import**：`Data.List` 被识别为 import 节点，产生 `imports` + `contains` 边；`Data.Map`（qualified import）未单独产出节点（详见缺陷 D5）。

### 4.2 部分正确的解析

下列场景的解析结果"接近正确"但存在偏差。

- **Elm 函数调用未连接**：源码中 `add x y = x + y` 没有显式调用，所以 walker 不会产生 `calls` 边。但 `apply f x = f x` 中的 `f x` 被识别为 `apply_expression` 并产生 2 条 `calls` 边，全部为 unresolved。这是因为 forest 没有跨节点解析器，无法识别同文件中的形参 `f` 也不与 `add` 对应。
- **Haskell 类型联合体**：源码 `data Color = Red | Green | Blue deriving (Show)` 被正确识别为 `type` 节点（`Color`），但**构造器 `Red` / `Green` / `Blue` 也被识别为 3 个独立的 `type` 节点**。这从命名空间视角看是合理的（Crystal / Elm walker 也是同样行为），但与 Haskell 语义"构造器是值、不是类型"存在轻微出入。
- **Haskell 类型别名**：`type Name = String` 被识别为 `type` 节点 `Name`，但 `String` 自身没有节点。这是一个可接受的设计选择（不展开 RHS 类型）。
- **Crystal 模块级方法归属**：模块级方法 `self.run` 通过 `member_of` 归属于模块节点 `Demo`，而非作为 standalone function。设计上与 Crystal "在 module 内定义 def self.xxx" 的语义一致，可接受。

### 4.3 精度统计

| 指标 | 值 | 说明 |
| :--- | :--- | :--- |
| 总文件数 | 7 | 全部成功提取 |
| 总节点数 | 42 | 含 7 个 `file` 根节点 |
| 总边数 | 49 | 含 `defines`/`member_of`/`calls`/`references`/`imports`/`contains` |
| 节点类型数 | 7 | file / type / function / method / variable / import / package |
| 边类型数 | 6 | defines / member_of / calls / references / imports / contains |
| `pass` 用例数 | 7 / 7 | 100% |
| `checkResult` 断言 | 仅 `Nodes 非空` | 无 kind / edge / unresolved 比例校验 |
| 解析策略命中 | 全部为 `extractByWalker` | 7 个语言均未触发 tags 分支或 tags 编译失败 |

---

## 五、缺陷与不足

### 5.1 缺陷列表

| ID | 缺陷描述 | 严重程度 | 影响范围 |
| :--- | :--- | :--- | :--- |
| D1 | **Vue 仅产出 file 节点**，未提取 `<template>` / `<script>` / `<style>` 任一段中的内容，无任何 symbol | 高 | `testdata/forest/vue/demo.vue`，整文件级失败 |
| D2 | **Haskell `Int` 被误识别为 function 节点**，源自行 `add :: Int -> Int -> Int` 的类型签名段。walker 中 `if e.language == "haskell" && kind == basetypes.KindFunction { if parentType == "signature" || strings.HasPrefix(parentType, "type_") { goto walkChildren } }` 的过滤只对 walker 的 `signature` / `type_` 父节点生效，对部分语法形态不覆盖 | 中 | `testdata/forest/haskell/demo.hs` 第 10 行 |
| D3 | **Solidity `constructor()` 未被识别为 method 节点**，第 10-12 行结构体构造器在源码中是合法的 contract 方法定义，但结果中只有 2 个 method（`increment`、`getCount`） | 中 | `testdata/forest/solidity/demo.sol` 第 10 行 |
| D4 | **所有 `calls` 边全部为 unresolved**（5/5），目标形如 `UNRS::[function]::[<name>]::[]::[-1]::[-1]`，forest 没有跨节点或跨文件解析能力，无法把 `apply f x = f x` 中的 `f` 与同文件 `add` 关联 | 中 | elm `apply`、haskell `apply` + `module Demo` 行 |
| D5 | **Haskell qualified import `Data.Map as Map` 未单独产出 import 节点**，只产出 `Data.List` 一个 import | 低 | `testdata/forest/haskell/demo.hs` 第 2 行 |
| D6 | **Haskell `module Demo where` 触发 2 条错误 `calls` 边**（`module Demo` 与 `module`），walker 把 module 关键字当作调用表达式 | 中 | `testdata/forest/haskell/demo.hs` 第 4 行 |
| D7 | **Elm `Color` 联合体构造器** `Red` / `Green` / `Blue` 被识别为 `type`，与 Haskell 语义"构造器是值"不一致（虽可接受） | 低 | `testdata/forest/elm/demo.elm` 第 3 行 |
| D8 | **缺失 P2 处理器**：forest 整体未实现 DataflowProcessor、CallProcessor、ClosureProcessor、RouteProcessor、ConfigProcessor、SQLProcessor、PubSubProcessor、ObservabilityProcessor、WebSocketProcessor、FlagProcessor、FrameworkProcessor 中的任意一项，无法产出数据流边、闭包捕获、ORM 关系、HTTP 路由、WebSocket 升级、配置键引用、SQL 语句检测等深度语义 | 高 | 全部 7 个语言 |
| D9 | **缺失精细节点类型**：forest 不产出 `class` / `interface` / `struct` / `enum` / `trait` / `field` / `constant` / `parameter` / `local` / `package`（部分支持）等细粒度符号 | 中 | 全部 7 个语言 |
| D10 | **测试断言过于宽松**：`checkResult` 只检查 `result != nil` 与 `len(nodes) > 0`，对 vue 这种"仅 1 个 file 节点"也判 pass，无法在 CI 阶段暴露 walker 退化或语法升级带来的回归 | 中 | 测试基础设施层 |
| D11 | **`Solidity event` 被归类为 `type`**：`event CountChanged(uint256 newCount)` 在源码中是事件声明，理应独立类型，但 walker 将其与合约、类合并到 `type`，无法在图查询中区分 | 低 | `testdata/forest/solidity/demo.sol` 第 8 行 |
| D12 | **`Haskell import` 节点范围错误**：`Data.List` 节点 `startLine=1, endLine=4`，实际只声明在第 1 行（`endLine=4` 是因为 walker 把 import 子句后的整个 `module ... where` 段都吞进了同一节点），与实际语义不一致 | 低 | `testdata/forest/haskell/demo.hs` |

### 5.2 缺陷原因分析

| 缺陷 | 根本原因 |
| :--- | :--- |
| D1 | Vue 是嵌入 HTML + JavaScript + CSS 的多段语法。`tree-sitter-vue` 把 `<template>` 内的内容解析为 `template_element`（HTML 节点），把 `<script>` 内容解析为普通 ECMAScript 节点，但 `forest.classify.go` 中 Vue 未配置专属语言映射，且 walker 的"节点名以后缀 `_definition` / `_declaration` / `_specifier` 匹配"启发式对 Vue 的顶层结构（`template` / `style` / `script_element`）一个都不命中。结果：除 file 节点外零节点。 |
| D2 | tree-sitter-haskell 中类型签名的 AST 结构是 `(signature (type) (type) ...)`，类型构造器（如 `Int`）与真正的 `function` 共享 `function` 节点类型名。walker 的过滤条件 `parentType == "signature"` 仅匹配直接的 signature 父节点；当签名里嵌套 `type` 表达式并包含 `function` 形节点（更深的中间节点），过滤失效，类型名被错误发射为 function 节点。 |
| D3 | Solidity 的 `constructor` 在 tree-sitter-solidity 中节点类型是 `constructor_definition`，不含 `_definition` 后缀但在通用规则下也应被命中。然而 `forest.classify.go` 的 Solidity 专属映射表未包含 `constructor_definition` 到 `method` 的映射，导致 walker 跳过。 |
| D4 | forest 的 `extractCallName` 仅取被调用节点的字面文本，未做符号表查询；emitter 的 `AddCallUnresolved` 接口只生成 `UNRS::` 前缀的边。forest 整体没有跨文件 / 同文件已定义符号的查表机制（pipeline 体系下由 CallProcessor 在 P2 阶段接管，forest 没接入）。 |
| D5 | walker 的 `extractImports` 仅依赖 `extractImportPathWalker` 在 `import` 节点的所有 named child 中找第一个看起来像路径的子节点。Haskell `import qualified Data.Map as Map` 中第一个 named child 是关键字 `qualified` 而不是路径，导致函数提前返回或继续子节点但匹配到了不正确的部分，最终 `Data.Map as Map` 整段被截断或被跳过。 |
| D6 | Haskell `module Demo where` 的 AST 形态是 `(module (module_id) (where))`，但 tree-sitter-haskell 在某些上下文里也会把 `module` 标识符暴露为 `apply` / `function` 之类的子树。walker 的 `isCallLikeNode` 匹配 `apply` 与 `application`，把模块声明里某些内部节点误归类为调用，产生 `module` 与 `module Demo` 两条指向 unresolved 的 calls 边。 |
| D7 | forest.classify.go 中 Elm 把 `union_variant` / `data_constructor` 一律映射为 `type`。这是分类粒度取舍，不是 bug，但确实丢失 Haskell / Elm 区分类型与构造器的语义。 |
| D8 | forest.Extractor 直接实现 `basetypes.Extractor`，调用路径不经过 `pipeline.ExtractPipeline`，因此 pipeline 提供的 13 个 P2 接口（DataflowProcessor、CallProcessor 等）全部绕过。这是 forest 架构设计的取舍，不是实现 bug。 |
| D9 | forest 仅靠 walker 的"具名节点 + 后缀启发式"产出符号，与 11 个手写提取器相比天然丢失：参数节点（forest 不递归进函数体）、局部变量节点（walker 不进函数体）、类字段节点（walker 把字段识别为 `field` 但被 gotmpl 特殊分支抑制，其他语言也被通用分类合并或丢弃）。 |
| D10 | `checkResult` 只验证节点非空。vue 测试就是被这个宽松断言放过去的典型案例。 |
| D11 | 同 D7。`event_definition` 在 forest.classify.go 的 Solidity 映射表里没有专门条目，被通用 `_definition` 后缀规则匹配并归为 `type`。 |
| D12 | `extractImports` 在 `emitImportEdgeWalker` 中使用 `n.EndPoint().Row + 1` 取整段子树的结束行，导致一个 import 子句的范围被放大到模块声明结束，污染了 import 节点的精确性。 |

### 5.3 优化方案

| 缺陷 | 优化建议 | 优先级 |
| :--- | :--- | :--- |
| D1 | 在 `forest.classify.go` 的 languageKindMap 中为 Vue 显式映射 `template_element` → `template`、`script_element` → `script_block`、`style_element` → `style_block` 三种结构节点；并在 walker 中识别 `export_default` 内的 `name: (string)` 字段作为组件名（产出 `package` 节点）。 | 高 |
| D2 | 把 walker 中 Haskell 的过滤条件从 `parentType == "signature" || strings.HasPrefix(parentType, "type_")` 改为"任意祖先节点类型为 signature / type / type_variable / type_signature 才跳过"，避免深嵌套时漏过滤。 | 中 |
| D3 | 在 forest.classify.go 的 Solidity 映射表里加 `constructor_definition → KindMethod`，name 字段从节点文本提取 `constructor`；同时为 `event_definition` 单独映射到 `KindEvent`（与 `KindType` 区分）。 | 中 |
| D4 | 在 forest.Extractor 增加轻量符号表：解析过程中把每个 `KindFunction` / `KindMethod` 节点 ID 缓存到 `nameToID` map；`extractCallName` 后用 map 反查，命中就生成 resolved `calls` 边，未命中才走 unresolved 路径。该机制仅作用于当前文件，已足够提升精度。 | 高 |
| D5 | 改进 `extractImportPathWalker` 的 Haskell 分支：扫描 named children 时跳过 `qualified` / `hiding` 等关键字，遇到 `module` / `name` 节点时取其内部 identifier 而不是关键字本身。 | 低 |
| D6 | 在 `isCallLikeNode` 黑名单中加入 Haskell 的 `module` 关键字节点类型，或者在 walker 顶部加 `if n.Parent() != nil && n.Parent().Type() == "module" { return }` 早退。 | 中 |
| D7 | 在 forest.classify.go 中区分 Elm / Haskell 的 `union_variant` / `data_constructor` → `KindConstructor`（新增节点类型，需要 basetypes 支持）。 | 低 |
| D8 | 提供 `ForestPipeline` 适配器：把 `forest.Extractor` 包装成 `pipeline.ExtractPipeline` 的轻量子集，可选挂载少量 P2（先支持 CallProcessor 与 RouteProcessor）。属于架构扩展，优先级低于单点修复。 | 中 |
| D9 | walker 增加可选"递归进函数体"开关（按语言配置），用于提取 `local` / `parameter` 节点；新增 `KindParameter` / `KindLocal` 需要 basetypes 先支持。 | 中 |
| D10 | `checkResult` 增加每语言的最小节点 / 边数阈值（例如 vue 必须 ≥ 2），并对每个 kind 设置至少 1 个必含项（例如 crystal 必须含 `type` 或 `method`）。在 JSON 输出 `error` 字段中显式记录 assertion 名与实际值。 | 中 |
| D11 | 同 D3。`event_definition → KindEvent`（新增节点类型）。 | 低 |
| D12 | `emitImportEdgeWalker` 在 import 节点中使用 `n.StartPoint().Row + 1` 作为 `endLine`（单行结束），或在多行 import 场景下仅取 `n.ChildByFieldName("path")` 子节点的行号作为范围。 | 低 |

---

## 六、语义图分析（可选）

forest 的产出粒度决定了语义图相对扁平，难以展现复杂的链式调用或接口实现关系。下面挑选 3 个最有代表性的图片段。

### 6.1 调用链

forest 能识别调用表达式，但所有调用边都是 unresolved（目标为 `UNRS::[function]::[f]::[]::[-1]::[-1]`），无法构建同文件或跨文件的可达链。以 Haskell `apply` 为例：

```
file[hs]
  ├─ defines → function[apply]        (line 17)
  │              └─ calls → UNRS[function::f]   (line 17, unresolved)
  └─ calls   → UNRS[function::module Demo]    (line 4, 误识别)
              UNRS[function::module]           (line 4, 误识别)
```

Elm 的 `apply` 同理产出 `apply → f` 和 `apply → x` 两条 unresolved 边，其中 `x` 是参数不是函数。

### 6.2 组合关系图

仅 Crystal 与 Solidity 通过 walker 的 container / member 栈产生了 `member_of` 边：

```
type[Demo]                       (crystal, line 1)
  └─ member_of ← method[run]    (line 13)

type[Greeter]                    (crystal, line 2)
  ├─ member_of ← method[initialize]   (line 5)
  └─ member_of ← method[greet]        (line 8)

type[Counter]                    (solidity, line 5)
  ├─ member_of ← method[increment]    (line 14)
  └─ member_of ← method[getCount]     (line 19)
```

注意：Solidity 的 `constructor()`（line 10）缺席该图，对应缺陷 D3。

### 6.3 接口实现关系

本次 7 个 demo 文件均无 `interface` / `implements` / `extends` 节点，forest 也没有专门的 implements 检测逻辑，因此该章节无可绘制的图。建议参考缺陷 D9 在后续迭代中引入。

---

## 七、测试覆盖质量评估

### 7.1 测试断言覆盖

| 断言类型 | 数量 | 说明 |
| :--- | :---: | :--- |
| `result != nil` | 7 | 每个文件检查 `Extract` 不返回 nil |
| `len(nodes) > 0` | 7 | 每个文件至少有一个节点（file 节点必中） |
| 文件存在性 (`Stat` + `IsDir`) | 7 | `testdata/forest/<lang>/` 必须是目录 |
| `pass` 汇总 | 1 | 所有文件的 `Error` 字段都为空才 `pass=true` |
| 无 `kind` / `edge` / `unresolved` 校验 | — | **未覆盖** |

总计 21 项简单断言，全部针对"能否解析出至少 1 个节点"，对解析内容的语义完整性完全没有约束。

### 7.2 覆盖亮点

- 覆盖了 forest 支持的 7 种代表性长尾语言（Crystal / Dotenv / Elm / Go template / Haskell / Solidity / Vue），每语言都跑通了一次完整 `Extract` 流程。
- 通过 `os.MkdirAll(jsonDir, 0755)` 自动创建结果目录并落盘 JSON，方便后续脚本化分析。
- 区分了 `OK` / `FAIL` 两类日志输出，并打印 `nodes=N edges=M [kind:count ...]` 摘要，便于人肉对比。
- 不依赖 `tsmgr.Registry`，直接通过 `forest.New(...)` 构造提取器，避免了 slim / full build tag 切换时的兼容性问题。

### 7.3 覆盖不足

- **断言粒度太粗**：vue 仅产出 1 个 file 节点也能 pass，无法暴露 walker 在 Vue 上的退化（缺陷 D1 / D10）。
- **缺少负向测试**：未提供"语法错误文件应不 panic"、"空文件应返回 file 节点"、"超长文件应不超时"等负向用例。
- **缺少并发 / 大文件场景**：7 个 demo 都在 30 行以下，没有覆盖真实工程级别（数千行 Haskell 模块、超大 Vue 组件）的性能与稳定性。
- **缺少对 P2 缺失的回归保护**：因为 forest 根本不接入 P2，测试也无从验证 P2 接口契约，但至少应该在 `checkResult` 中显式断言 `len(result.Nodes) > 1` 来避免单节点退化。
- **JSON 结果缺少 schema 校验**：当前没有对输出 JSON 做 round-trip 反序列化校验，例如 vue 的 `edges: null` 与其他文件的 `edges: []` 不一致，可能在下游消费者那里引入 nil pointer。

---

## 八、总结

### 8.1 总体评价

`testdata-forest` 的 7 个测试用例全部通过，但"通过"的含义仅限于"成功调用 Extract 并返回至少 1 个节点"。从语义提取的视角看，forest 暴露出了体系性的能力缺口：

1. **基础签名提取能力完备**：文件、模块/包、类型、函数、方法、变量、import 7 种节点类型都能在合适语言的 demo 上产出。
2. **跨节点 / 跨文件解析能力为零**：所有 `calls` 边都是 unresolved，没有任何形式的数据流、闭包捕获、接口实现、继承、ORM 等高级关系。
3. **语言覆盖不均**：Elm / Crystal / Solidity 表现稳定，Vue 完全失败，Haskell / Go template 暴露误识别问题。
4. **断言过松**：vue 的"单节点退化"未在 CI 阶段被捕获。

### 8.2 核心能力

- 自动从 `go-sitter-forest` 生态 510+ 语言中按需绑定，无须为每种语言编写专属 handler。
- 优先尝试 `tags.scm` 路径（语法库提供 tags 规则时使用），失败时无感降级到 `extractByWalker` 启发式遍历。
- 节点 ID 由 `BuildNodeID(filePath, line, col, kind, name)` 统一构造，跨语言命名一致。
- `Meta` 字段支持携带 dotenv 变量值等扩展信息，便于下游使用。
- `extractImports` 作为独立后置步骤，保证 `imports` / `contains` 边在 walker 与 tags 两条路径下行为一致。

### 8.3 主要限制

- **架构层**：forest 不接入 `ExtractPipeline`，无 P2 后处理（Dataflow / Call / Closure / Route / SQL / PubSub / Config / Flag / WebSocket / Observability / Framework 全部缺席）。
- **节点层**：缺失 `class` / `interface` / `struct` / `enum` / `trait` / `field` / `constant` / `parameter` / `local` / `event` 等细粒度类型。
- **边层**：缺失 `extends` / `implements` / `param_of` / `returns` / `throws` / `reads` / `writes` / `dataflow` / `referenced_by` 等。
- **语言层**：Vue 几乎完全失效；Haskell 类型构造器过滤不完善；Solidity constructor 漏识别；Elm 函数调用无法连接同文件已定义函数。
- **测试层**：断言粒度过粗，无法暴露 walker 退化。

### 8.4 建议改进优先级

| 优先级 | 改进项 | 预期收益 |
| :--- | :--- | :--- |
| P0 | **修复 Vue 解析**（缺陷 D1）：在 `forest.classify.go` 中加入 Vue 专属映射，至少产出 template / script / style 三个结构节点 | 解决最显著的"零节点"反例，恢复 Vue 在 forest 中的可用性 |
| P0 | **增加文件级符号表 + resolved calls**（缺陷 D4）：在 forest.Extractor 中维护 `nameToID` map，把 resolved calls 边带回结果 | 让 `calls` 边从 0% resolved 提升到 demo 场景 60%+，立刻可被下游消费 |
| P0 | **增强测试断言**（缺陷 D10）：每语言设置最小节点 / 必含 kind 阈值，并在 JSON `error` 字段中显式记录断言名 | CI 阶段即可拦截 walker 退化 |
| P1 | **修复 Haskell 类型构造器误识别**（D2 / D6）：深化 walker 的 Haskell 父节点过滤逻辑 | 修复 2 条错误边 + 1 条多余节点 |
| P1 | **Solidity constructor + event 识别**（D3 / D11）：classify.go 加 `constructor_definition → method`、`event_definition → event` | Solid demo 的语义图完整度从 60% 提升到 90% |
| P1 | **改进 `extractImports` 行号精度**（D12）：使用 import 子句真实行号而非整子树 endRow | 下游按行号做切片时精度提升 |
| P2 | **引入细粒度节点类型**（D9）：新增 `KindField` / `KindParameter` / `KindLocal` / `KindEvent` / `KindConstructor` | 与手写提取器对齐节点分类，下游可写更精确的查询 |
| P2 | **提供 ForestPipeline 适配器**（D8）：可选挂载少量 P2 接口 | forest 用户可按需启用数据流 / 调用解析，缩小与 11 个手写提取器的差距 |
| P3 | **测试补齐负向用例**（D7 章节）：空文件、语法错误文件、超大文件、并发解析 | 提升 forest 在生产环境中的健壮性 |

---

## 附录 A：节点与边类型实现状态总结

> 状态字段含义：✅ 已实现 / ⚠️ 部分实现 / ❌ 未实现。括号中为已观察到的具体语言。

### 节点类型 (Node Kinds)

| 节点类型 | 实现状态 | 缺陷原因 | 优化方案 |
| :--- | :--- | :--- | :--- |
| `file` | ✅ 已实现（全部 7 个语言） | 无 | 无 |
| `package` | ⚠️ 部分实现（仅 Elm 命中 `module` 关键字） | Haskell `module Demo where` 没触发，Solidity / Crystal / Vue 无对应节点类型映射 | classify.go 中显式加入各语言 `module_declaration` / `source_file` 的 `package` 映射 |
| `type` | ✅ 已实现（Crystal class_def / Elm union / Haskell data / Solidity contract / 部分 event_definition 误归入） | Solidity event 与 contract 同归 `type` 无法区分 | 引入 `KindEvent` 子类型，classify.go 中将 `event_definition → event` |
| `method` | ✅ 已实现（Crystal / Solidity） | Solidity `constructor_definition` 漏识别 | classify.go 加入 `constructor_definition → method` |
| `function` | ✅ 已实现（Elm / Haskell / Go template） | Haskell 类型签名中类型构造器（如 `Int`）被误归类为 function | 加深 Haskell walker 父节点过滤逻辑（任意祖先节点类型） |
| `variable` | ✅ 已实现（Dotenv） | 仅在 dotenv 上验证；其他配置类语言（`.ini` / `.toml`）未覆盖 | classify.go 接入 ini / toml 等扩展 |
| `import` | ✅ 已实现（Haskell / Solidity） | Haskell qualified import 行号范围被放大；qualified `Data.Map as Map` 未单独产出节点 | 改进 `extractImportPathWalker` 跳过 Haskell 关键字 |
| `class` | ❌ 未实现 | forest 没有 class 概念，统统归 `type` | 引入 `KindClass` 子类型，classify.go 中将 Crystal / Java class 单独映射 |
| `interface` | ❌ 未实现 | forest 不识别 interface 节点类型 | 引入 `KindInterface`，按需在 classify.go 中映射 |
| `struct` | ❌ 未实现 | 同上 | 引入 `KindStruct` |
| `enum` | ❌ 未实现 | 同上 | 引入 `KindEnum` |
| `trait` | ❌ 未实现 | 同上 | 引入 `KindTrait` |
| `field` | ❌ 未实现 | gotmpl 特殊分支把字段识别转为 references 边；其他语言未验证 | 重构 walker 字段识别，允许按语言配置 |
| `constant` | ❌ 未实现 | 未在 classify.go 中映射 `const_declaration` 等 | 加入映射规则 |
| `parameter` | ❌ 未实现 | walker 不递归进函数体 | 加入"递归进函数体"开关 |
| `local` | ❌ 未实现 | 同上 | 同上 |
| `event` | ❌ 未实现 | classify.go 没有 Solidity `event_definition` 专属条目 | 加入映射 |

### 边类型 (Edge Kinds)

| 边类型 | 实现状态 | 缺陷原因 | 优化方案 |
| :--- | :--- | :--- | :--- |
| `defines` | ✅ 已实现（全部 7 个语言） | 无 | 无 |
| `member_of` | ✅ 已实现（Crystal / Solidity） | Solidity `constructor` 漏识别导致归属边缺失 | 修复 D3 后 member_of 自动恢复 |
| `calls` | ⚠️ 部分实现（仅 Elm `apply` / Haskell `apply` + 误识别 module） | 所有 calls 边 unresolved，walker 无符号表 | 增加文件级 `nameToID` map，命中则走 resolved |
| `references` | ⚠️ 部分实现（仅 Go template 字段引用） | 设计上就是 unresolved，下游需要自行解析 | 文档说明这是占位边 |
| `imports` | ✅ 已实现（Haskell / Solidity） | qualified import 漏识别 | 改进 `extractImportPathWalker` |
| `contains` | ✅ 已实现（Haskell / Solidity） | 与 imports 边同源，行为一致 | 无 |
| `extends` | ❌ 未实现 | forest 未识别类继承节点类型 | 引入 `EdgeExtends` + walker 中匹配 `class_heritage` / `inheritance` 等节点 |
| `implements` | ❌ 未实现 | 同上 | 同上 |
| `param_of` | ❌ 未实现 | walker 不递归进函数体 | 加入"递归进函数体"开关后即可支持 |
| `returns` | ❌ 未实现 | 同上 | 同上 |
| `throws` | ❌ 未实现 | 同上 | 同上 |
| `reads` / `writes` | ❌ 未实现 | forest 无 DataflowProcessor | 提供 ForestPipeline 适配器后可挂 DataflowProcessor |
| `dataflow` | ❌ 未实现 | 同上 | 同上 |
| `referenced_by` | ❌ 未实现 | forest 未实现 | 加入反向引用生成 |
| `route` / `http_*` | ❌ 未实现 | forest 无 RouteProcessor | 提供 ForestPipeline 适配器 |
| `sql_*` | ❌ 未实现 | forest 无 SQLProcessor | 提供 ForestPipeline 适配器 |
| `config_*` | ❌ 未实现 | forest 无 ConfigProcessor | 提供 ForestPipeline 适配器 |
| `pubsub_*` | ❌ 未实现 | forest 无 PubSubProcessor | 提供 ForestPipeline 适配器 |
| `ws_*` | ❌ 未实现 | forest 无 WebSocketProcessor | 提供 ForestPipeline 适配器 |

---

## 附录 B：待研究优化方案（可选）

下面针对影响最大的两个缺陷给出可落地的设计草案。

### B.1 forest 引入文件级符号表 + resolved calls（D4 / D8 相关）

#### 问题全景

forest 的 `extractCallName` 仅返回被调用节点的字面文本，`em.AddCallUnresolved` 把所有 `calls` 边都打上 `UNRS::` 前缀。在 demo 测试里 5 条 `calls` 边全部 unresolved，下游消费者无法在图查询中直接关联到本文件已定义的函数。该缺陷无法通过扩展 walker 的局部启发式规则解决，需要引入跨节点的状态。

#### 已有基础设施

- `basetypes.NodeEmitter` 已提供 `AddCallResolved` / `AddCallUnresolved` 两个接口，区别在于是否带 `NodeKind + Name` 还是带 `ID`。当前 forest 全部走 unresolved 分支。
- `extractByWalker` 已经在 `funcStack` 中维护了"当前所在函数"的栈结构，符号表可与该栈共享生命周期。
- `extractByTags` 路径在 `extractByTags` 函数内同样需要符号表，可在两个函数共用的位置定义 `nameResolver` 类型。

#### 设计方案

1. 在 `forest.Extractor` 中新增字段：
   ```go
   type Extractor struct {
       // ... 现有字段
       nameResolver *nameResolver  // 文件级符号表
   }

   type nameResolver struct {
       mu        sync.Mutex  // extractByTags 路径下并行匹配需要保护
       functions map[string]string  // name → NodeID
       types     map[string]string  // name → NodeID
   }
   ```
2. 在 `extractByWalker` 与 `extractByTags` 中，每当生成 `KindFunction` / `KindMethod` / `KindType` 节点，就执行 `nameResolver.functions[name] = nodeID`。
3. 修改 `extractCallName` 后处理：在拿到 `callName` 之后，先查 `nameResolver.functions[callName]`，命中就调用 `em.AddCallResolved(...)` 生成 resolved 边；未命中回退到 `AddCallUnresolved`。
4. 在 `Extract` 函数返回前清空 `nameResolver`，避免不同文件间状态泄漏。

#### 不做重写的情况

- 不重写 walker 的节点分类逻辑（D1 / D3 / D7 等继续走单独优化路径）。
- 不引入跨文件符号表：仅作用于当前文件，跨文件依赖下游 resolver 自行处理。

#### 与现有 Resolver 的关系

forest 当前不接入 pipeline，因此不存在冲突。引入符号表后，forest 自身就能产出大量 resolved calls 边，与 pipeline 的 CallProcessor 形成互补（CallProcessor 解决跨文件调用解析，forest 解决同文件调用解析）。

#### 影响范围评估

- 改动集中在 `forest/extractor.go`、`forest/walker.go`、`forest/tags.go`（如使用）三个文件，约 50 行新增。
- 不影响 `basetypes`、`pipeline`、`languages/*` 任何已有代码。
- JSON 报告结构不变，仅 `to` 字段从 `UNRS::` 前缀切换为 `NODE::` 前缀。

#### 不推荐的替代方案

- **方案 X**：让 forest 接入 `pipeline.ExtractPipeline`，复用 `CallProcessor`。代价是 forest 失去"无 P2 后处理"的简洁性，且对所有 forest 语言都启用 CallProcessor 会带来不可控的精度漂移。否决。
- **方案 Y**：在 `extractByWalker` 中维护"已见函数名集合"，遇到同名调用直接拼接 NodeID。代价是命名空间（同名函数在不同模块）容易冲突，且跨文件时无法定位目标 NodeID。否决。

#### 实施路线图

1. 在 `nameResolver` 加单测，验证同文件 / 同名函数的查表行为（`forest/name_resolver_test.go`）。
2. 在 `extractByWalker` 中接入 `nameResolver`，对 demo 中 elm `apply f x` 的 `f` 做 resolved 实验。
3. 同步在 `extractByTags` 中接入，覆盖 tree-sitter-forest 提供 tags.scm 的语言（如果将来加入更多）。
4. 更新 `testdata-forest` 的 `checkResult`，断言每语言至少有 1 条 resolved `calls` 边。
5. 更新 `forest/README.md` 文档，说明 resolved / unresolved 边的语义差异。

### B.2 增强 forest 测试断言体系（D10）

#### 问题全景

当前 `checkResult` 仅判断"节点数 > 0"，导致 vue 这种"仅 file 节点"的退化用例仍然 pass。CI 阶段无法拦截 walker 在某语言上的退化，必须依赖人工 review。

#### 已有基础设施

- `jsonReport` 结构已经支持 `Error` 字段，单文件级别的失败已能透传到最终 `Pass` 标志。
- 每个 demo 文件在 JSON 中都已包含 `kind → count` 摘要（虽然当前未暴露到 `checkResult`）。
- forest 已有 `classify.go` 与 `languageKindMap` 表，可以反向查询"某个语言理论上应支持哪些 kind"。

#### 设计方案

1. 在 `foresttest` 包新增 `langExpectations` 表，每行包含：语言名、必含 kind 列表（如 `vue → [template, script_block]`）、最小节点数、最小边数。
2. 把 `checkResult` 拆成两个层次：
   - `basicCheck`：现有"result != nil && len(nodes) > 0"。
   - `strictCheck`：基于 `langExpectations` 校验必含 kind 至少出现 1 次、最小节点 / 边数达标。
3. 在 `testForestLanguage` 函数中通过环境变量或 build tag 控制是否启用 `strictCheck`，让 CI 默认启用、本地 dev 可关闭。
4. 把每条断言的失败原因写入 `fr.Error`，例如 `missing required kind: template`。

#### 不做重写的情况

- 不重写 forest.Extractor 本身。
- 不引入新的依赖。

#### 与现有 Resolver 的关系

无。`langExpectations` 与 resolver / pipeline / basetypes 完全解耦，仅是测试层增强。

#### 影响范围评估

- 改动集中在 `testdata-forest/forest_test.go` 一个文件，约 50 行新增 + 30 行测试数据。
- CI 启用 strictCheck 后，vue 当前会立刻暴露为失败，迫使开发者同步修复 D1。

#### 不推荐的替代方案

- **方案 X**：把 `langExpectations` 写入 YAML 配置文件。代价是增加文件 I/O 与配置管理负担，且每次新增 forest 语言都要同步更新 YAML。否决。
- **方案 Y**：在 `forest.Extractor` 内部加 self-check，运行后断言自身产物。代价是把测试逻辑混入产品代码，违反关注点分离。否决。

#### 实施路线图

1. 在 `forest_test.go` 中加入 `langExpectations` 硬编码表。
2. 拆分 `checkResult` 为 `basicCheck` + `strictCheck`。
3. 在 demo 测试中验证 strictCheck 能否捕获 vue 退化（预期：捕获）。
4. 修复 D1 后重新运行 strictCheck，确认 vue 通过。
5. 更新 `语法解析器测试用例分析报告要求.md` 中的"测试覆盖质量评估"参考模板。

---

> 报告生成完毕。报告基于 `testdata-forest-results/` 下 7 份 JSON 结果文件 + `forest/extractor.go`、`forest/walker.go` 源码 + 7 个 demo 源文件交叉分析得出，未修改任何源代码或测试文件。