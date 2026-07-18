# Parser TOFIXLIST

> 更新时间：2026-07-18  
> 基于 `go test ./testdata-parser -v -count=1 -timeout 15m` 后的 `testdata-parser-results/*.json` 统计。

## 当前基线

| 指标 | 当前值 | 说明 |
| :--- | ---: | :--- |
| Nodes | 972 | testdata-parser 当前总节点数 |
| Edges | 2272 | testdata-parser 当前总边数 |
| `UNRS To` | 888 | 多数属于跨文件、外部库、动态调用等 parser 单文件阶段不应强行解析的目标 |
| `UNRS From` | 158 | 已从历史高位下降，当前文件 `param/local` 不应再出现 unresolved 端点 |
| 非统一端点 | 0 | 边端点均已收敛为 `NODE::` 或 `UNRS::` 前缀 |
| 嵌套 `UNRS` | 0 | Go `returns_to` 嵌套 `UNRS` 已修复，并已加入全局测试约束 |
| 完全重复边组 | 20 | 仍需分析是否可在 parser 阶段去重 |

## P0：已修复但必须保留回归

### 1. Go `returns_to` 嵌套 `UNRS`

- 状态：已修复。
- 已做处理：Go call 返回值边直接复用 callee 的 `ToNodeID()`，不再把已经格式化的 `UNRS::...` 字符串塞进新的 `ToNode.Name`。
- 已加约束：`testdata-parser` 全局断言所有 edge endpoint 不允许出现多次 `basetypes.UnresolvedNodePrefix`。
- 后续要求：任何新增语言或 dataflow 返回值逻辑都不能二次包装已格式化 ID。
- 建议验证：
  - `go test ./languages/golang -run "TestGoDataflow_CallReturnsTo|TestGoDataflow_ReturnPosition" -v -count=1`
  - `go test ./testdata-parser -v -count=1 -timeout 15m`

### 2. 边端点统一格式

- 状态：已修复。
- 已做处理：原始文件路径、`db::`、`col::` 等端点已迁移到统一 `ToNode`/file node ID。
- 已加约束：`testdata-parser` 全局断言 edge `from/to` 必须以 `NODE::` 或 `UNRS::` 开头。
- 后续要求：生产代码禁止手写端点字符串，所有目标端点必须通过 `basetypes.ToNode` 或已存在 resolved node ID 生成。

### 3. 当前文件 `param/local` unresolved 端点

- 状态：已修复。
- 已做处理：pipeline P2 后基于当前文件真实 `KindParam`/`KindLocal` 节点收敛边端点。
- 后续要求：parser 单文件阶段应解析当前文件确定可知的变量绑定，但不要扩展到跨文件调用链。

## P1：建议优先修复

### 1. Unify import Source semantics

- Status: implemented by reusing existing `basetypes.Source*` constants; no new `origin_tier` constants are introduced.
- Problem: language extractors used inconsistent `import.meta.is_external` semantics, and some import edges did not set `Edge.Source`.
- Impact: codeindex/resolver could not reliably distinguish local workspace/repo imports, stdlib imports, dependency imports, and imports that still need global resolution.
- Implemented:
  - Every import edge must set `Edge.Source` with a `basetypes.Source*` value.
  - Import nodes that preserve source classification write `Meta[basetypes.MetaSource] = Edge.Source`.
  - `MetaIsExternal` is compatibility metadata only, derived from `basetypes.IsExternalSource(source)`.
  - `Edge.Origin` remains the parse-confidence/provenance field and is not used for stdlib/third_party/workspace classification.
- Follow-up requirements:
  - New import logic must set both import-edge `Edge.Source` and import-node `MetaSource` when an import node is emitted.
  - Parser should emit only single-file/module-context facts; cross-file ownership remains codeindex/resolver responsibility.
- Suggested tests:
  - Cover stdlib, dependency, and relative/local imports per language with hardcoded source.
  - Assert import edge `Source` and import node `Meta`; do not assert only counts.

### 2. 重复边收敛

- 问题：当前仍有 20 组完全重复边，集中在 Java/C# 字段读写、Go/Kotlin 参数流、TypeScript import/call、Go references 等场景。
- 影响：图规模膨胀，后续路径搜索和风险打分容易被重复证据放大。
- 建议方案：
  - 在 `ExtractionResult` 输出前按 `from + to + kind + line + stable(meta)` 做稳定去重。
  - 对多来源但语义不完全重复的边，将来源写入 `meta.via`、`meta.reason` 或类似字段，而不是输出完全重复边。
  - 去重逻辑建议放在 pipeline 公共后处理，不分散到各语言 extractor。
- 建议测试：
  - 构造硬编码源码触发重复读写、重复 import、重复 references。
  - 断言完整边字符串和重复数量。

### 3. 扩大专项语义断言覆盖

- 问题：当前 testdata 专项断言主要覆盖 Go 和 TypeScript；其他语言更多依赖通用非空校验。
- 影响：测试 PASS 不等价于语义正确。
- 建议方案：
  - Java、Python、Kotlin、PHP、C#、C/C++、Rust、JavaScript 分批补专项断言。
  - 每个语言至少覆盖：节点存在、关键边完整字符串、import origin、ID 前缀合法、无嵌套 `UNRS`、无重复边。
  - 测试数据必须硬编码，不读取外部文件。

## P2：需要明确边界后再做

### 1. `UNRS To` 仍偏高

- 当前值：888 条。
- 判断：其中大量属于跨文件函数、方法、类型、外部库、动态分派等目标，按当前边界不应在 parser 阶段强行解析。
- parser 可继续优化的范围：
  - 同文件内已发射节点的确定性引用。
  - 同文件内 route handler、local/param、receiver field 等可由 AST 确定的绑定。
  - 标准库或内置符号的稳定分类标记。
- 应留给 codeindex/resolver 的范围：
  - 跨文件 call、method dispatch、interface implementation、inheritance implementation 关联。
  - import path 到 workspace package/file 的全局解析。
  - 动态语言运行时绑定和框架容器注入。

### 2. 模块文件辅助解析

- 问题：`go.mod` 等模块文件当前在 testdata harness 中被跳过。
- 影响：模块名、依赖版本、workspace import 判定缺少上下文。
- 建议方案：
  - 不把模块文件作为普通源码 AST 解析。
  - 可在 parser 或 codeindex 前置上下文阶段读取 `go.mod`、`package.json`、`tsconfig.json` 等，用于辅助 package/import origin 判定。
  - 需要先明确该能力属于 parser 输入上下文还是 codeindex workspace context。

## 推荐执行顺序

1. 保持 P0 全局 invariant 常开，任何回归立即失败。
2. 先做 import origin 语义统一，因为它会影响 resolver 的输入质量。
3. 再做公共边去重，降低图噪声。
4. 并行补齐多语言专项断言，提升后续重构置信度。
5. 最后评估 `UNRS To` 剩余项，按 parser 单文件边界拆分为“可本地解析”和“必须交给 codeindex”。

## 常用验证命令

```powershell
$env:GOCACHE = Join-Path (Get-Location) ".gocache"
go test ./languages/golang -run "TestGoDataflow_CallReturnsTo|TestGoDataflow_ReturnPosition" -v -count=1
go test ./testdata-parser -v -count=1 -timeout 15m
go test ./...
```
