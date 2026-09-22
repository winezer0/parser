# 行列号与参数索引统一为 1-based 设计与实施方案

## 1. 文档状态

- 状态：已实施
- 范围：`parser`、`semantic`、`codeindex`、`mgsast`
- 本次变更：已完成 Parser、Semantic、CodeIndex、Mgsast 的 1-based 迁移并更新公共规范
- 后续变更：生成索引必须按新契约完整重建；新增位置或参数索引字段必须遵守本方案

## 2. 背景与当前问题

当前实现存在多套位置和索引基准：

1. 行号大多数已经是 1-based，但 Tree-sitter、LSP、SCIP 原始数据仍然是 0-based。
2. Parser 核心列号仍为 0-based：`parser/basetypes/source_position.go` 中 `SourceColumnBase = 0`，`Edge.SourceCol` 也明确记录为 zero-based。
3. CodeIndex、Semantic、Mgsast 的部分输出直接透传 Parser 列号，另一部分输出已经按 1-based 处理。
4. `MetaArgIndex`、`MetaPosition`、`ToNode.PosIndex` 当前按 0-based 保存；第一个参数位置为 0。
5. `ToNode` 编码器仅在 `PosIndex > 0` 时写入位置，因此首参数的 0 位置会被当作“未设置”。
6. `semantic/lspprovider/utils.go` 已按 Parser 列号 1-based 编写，但 Parser 当前仍提供 0-based，存在列号偏移风险。

## 3. 统一目标

### 3.1 项目公共数据

下列字段统一采用 1-based：

| 字段类型 | 约定 |
| --- | --- |
| `StartLine`、`EndLine`、`Line` | 有效值从 1 开始；未知为 0 |
| `StartCol`、`EndCol`、`SourceCol` | 有效值从 1 开始；未知为 0 |
| `MetaArgIndex` | 第一个调用参数为 1；未知为 0 |
| `MetaPosition`（参数节点位置） | 第一个参数为 1；未知为 0 |
| `ToNode.PosIndex` | 第一个参数为 1；未设置为 0 |

本方案只统一数值基准，不改变现有 `EndLine`、`EndCol` 的区间语义，也不在本次方案内改变列号的字节/rune/UTF-16 单位。列单位必须在后续规范中单独明确。

### 3.2 协议边界例外

以下字段必须保留协议规定的 0-based，不得直接改成项目 1-based：

- Tree-sitter `Point.Row`、`Point.Column`；
- LSP `Position.Line`、`Position.Character` 和 `Range`；
- SCIP `Range`；
- AST 子节点、切片和循环下标。

所有协议数据进入项目公共模型前必须完成显式转换，项目数据发送给协议服务前必须反向转换。

## 4. 设计原则

1. 以 `parser/basetypes` 作为项目坐标和参数索引的唯一契约归属。
2. 集中提供转换函数，禁止在业务代码中散落无说明的 `+1`、`-1`。
3. `0` 只表示未知或未设置，不表示有效的第一行、第一列或第一个参数。
4. 协议适配层使用明确命名的转换函数，例如 `SourceColumnToLSPCharacter`，避免把协议坐标误当作项目坐标。
5. 持久化结构不新增兼容分支；项目处于开发阶段，统一改造后必须重建旧索引数据。

## 5. 预计修改范围

### 5.1 Parser

必须修改：

- `parser/basetypes/source_position.go`
  - 将 `SourceColumnBase` 改为 1；
  - 增加 Tree-sitter 行列与项目行列的双向转换函数；
  - 明确未知值为 0。
- `parser/basetypes/node.go`、`edge.go`、`tonode.go`
  - 更新列号和参数位置注释及不变量。
- `parser/tsemitter/node_emitter.go`
  - `SourceNode.StartPoint().Column` 进入 Edge 前转换为 1-based；
  - Node、Edge、ToNode 的输入输出必须遵守统一契约。
- `parser/languages/**`
  - 所有 `StartPoint().Column`、`EndPoint().Column`、`StartCol:`、`EndCol:`、`SourceCol:` 的生产路径；
  - 所有 `MetaArgIndex`、`MetaPosition`、`PosIndex` 的生产路径；
  - 覆盖 `c_lang`、`cpp`、`csharp`、`golang`、`java`、`javascript`、`kotlin`、`php`、`python`、`rust`、`typescript`。
- `parser/basetypes/flow_facts.go`
  - 更新参数位置契约和缺省值处理。
- `parser/basetypes/tonode_encoder.go`
  - 保持 `PosIndex > 0` 的编码条件，但改造所有调用方，使有效首参数为 1。

保留内部 0-based：

- `parser/tsitter` 的 Tree-sitter 适配结构；
- `parser/prequery` 的捕获节点坐标；
- AST 子节点下标和其他纯内部切片下标。

### 5.2 Semantic

必须修改：

- `semantic/goanalysis/import_bindings.go`
  - Go `token.Position.Column` 进入项目模型时不再减 1。
- `semantic/goanalysis/provider_enrich_helpers.go`
  - `sourceColumn` 输出项目列号 1-based；
  - 声明节点匹配使用项目列号比较。
- `semantic/scipclient/types.go`、`semantic/scip/provider_enrich.go`
  - SCIP 原始 `Range` 保持 0-based；
  - 进入 Graph Edge 前将列号转换为 1-based。
- `semantic/lspprovider/enrich_edges.go`
  - LSP `Character` 进入 Graph Edge、调用位置和诊断前加 1。
- `semantic/lspprovider/utils.go`、`provider_request.go`
  - 明确项目 1-based 坐标与 LSP 0-based 坐标的边界；
  - 若保留导出的列号辅助函数，返回值必须遵守项目 1-based 契约，发送 LSP 请求时再转换。

保持不变：

- `semantic/lspclient` 中直接对应 LSP 协议的 `Position`、`Range` 字段。

### 5.3 CodeIndex

必须修改：

- `codeindex/cmd/codeindex/output.go`
  - Node、Edge JSON 输出统一 1-based。
- `codeindex/others/astquery/query/engine.go`
  - 当前已转换行号，但列号直接使用捕获节点列号，必须补充转换。
- `codeindex/graph/graphquery/chain/chain_hydrator.go`
  - 对外 `NodeSnapshot`、`SourceSpan` 使用 1-based 列号。
- `codeindex/graph/graphquery/importbinding/projection.go`
  - ImportBinding 的 `StartCol` 输出统一 1-based。
- `codeindex/graph/graphquery/chain_types.go` 及其他带位置字段的 DTO
  - 补充统一契约注释并检查所有投影入口。
- `codeindex/resolver/dataflow/dataflow.go`
  - `paramNameAtPosition` 按 `pos-1` 访问参数列表；
  - 参数位置合法范围改为 `pos >= 1`；
  - `MetaPosition` 与 `MetaArgIndex` 比较使用 1-based。
- SQLite 和内存图读写路径
  - 不改变表结构；确认写入、读取和投影均不重新减 1；
  - 旧索引必须重建。

通常无需修改：

- `codeindex/textsearch`，其公开匹配结果当前已经生成 1-based 行列；
- 分页 `offset`、数组下标等非源码位置字段。

### 5.4 Mgsast

必须修改：

- `mgsast/graphprov/sqlite/reader_helpers.go`
  - GraphNode、GraphEdge、ImportBinding 投影统一为 1-based。
- `mgsast/graphprov/models.go`、`provider.go`
  - 补充字段契约注释，禁止直接透传协议坐标。
- `mgsast/scanengine/codeindexquery/pair_path.go`
  - CodeIndex 节点进入 Mgsast 模型时保持 1-based。
- `mgsast/auditflow/scan/mapper.go`
  - Graph、TextSearch、规则扫描结果汇入 Finding 时统一基准。
- `mgsast/auditflow/finding/location.go`
  - 明确 `LineStart`、`LineEnd`、`StartColumn`、`EndColumn` 约定。
- WebUI 中所有 GraphNode、GraphEdge、Finding 的 JSON 输出路径。

保持不变：

- `mgsast/scanengine/regexscan` 当前已经生成 1-based 列号；
- SARIF 的 `Region.StartLine`、`StartColumn` 等字段遵守 SARIF 标准的 1-based 约定；
- SARIF/LSP/SCIP 原始协议字段的内部解析值。

## 6. 实施顺序

### 阶段一：建立契约和辅助函数

1. 在 `parser/basetypes` 定义行列、参数位置的基准常量和转换函数。
2. 明确未知值为 0，并增加边界值测试：第一行、第一列、第一个参数、未知值。
3. 更新公共类型注释和 `implementation-notes.md`。

### 阶段二：改造 Parser 生产端

1. 统一 Node、Edge、ToNode 的列号生产。
2. 统一参数节点 `MetaPosition`、`PosIndex`。
3. 统一调用边 `MetaArgIndex` 和 `CallArgumentFact.Position`。
4. 修正 `codeindex/resolver/dataflow` 对参数位置的查找。

### 阶段三：改造 Semantic 边界

1. 保持 LSP/SCIP 原始坐标不变。
2. 在进入 Graph、Semantic Edge、ImportBinding 前转换为 1-based。
3. 在发出 LSP 请求前转换回 0-based。
4. 删除或修正所有含义不明确的列号辅助函数注释。

### 阶段四：改造 CodeIndex 和 Mgsast 投影

1. 检查所有 JSON DTO 和 MCP/WebUI 输出。
2. 修正 AST Query、GraphQuery、GraphProvider、Finding 的列号投影。
3. 确保同一数据在 CLI、MCP、WebUI、SARIF 中一致。

### 阶段五：测试和数据重建

1. 更新四个模块现有测试中的 0-based 断言。
2. 增加跨模块契约测试，覆盖 Parser → Semantic → CodeIndex → Mgsast。
3. 对旧 SQLite/索引执行完整重建，不做旧坐标兼容读取。
4. 执行完整 workspace 测试和编译回归。

## 7. 验收标准

### 位置

- 源码第一行输出为 1。
- 源码第一列输出为 1。
- 未知行列保持为 0。
- Parser、Semantic、CodeIndex、Mgsast 的同一位置数值一致。
- LSP/SCIP 请求和响应仍符合协议的 0-based 定义。
- SARIF 输出符合 SARIF 的 1-based 定义。

### 参数

- 第一个参数的 `MetaArgIndex`、`MetaPosition`、`PosIndex` 均为 1。
- 参数数据流能正确把第一个实参连接到第一个形参。
- 首参数位置会进入 `ToNode` ID，不再因 0 被省略。
- 多语言参数索引行为一致。
- 未知参数位置为 0，不与有效参数混淆。

### 工程质量

- 禁止新增未说明的裸 `+1`、`-1` 坐标转换。
- 所有公共位置字段有英文注释说明基准。
- 规范更新后，代码搜索不再发现项目公共字段声明为 zero-based 的矛盾注释。

## 8. 后续项目规范更新

实施完成并通过验收后，另行提交规范更新，至少包括：

1. `AGENTS.common.md`：增加公共行列号、参数索引和未知值约定。
2. `代码解析图谱开发规范.md`：增加 Parser、Semantic、CodeIndex、Mgsast 的坐标边界规则。
3. 各模块 `implementation-notes.md`：记录协议 0-based 与项目 1-based 的转换边界。
4. 测试规范：增加首行、首列、首参数和未知值的契约测试要求。

## 9. 实施结果

1. `parser/basetypes` 已提供源码列、Tree-sitter 列和参数索引的集中转换函数；公共源码位置字段及参数索引已统一为 1-based，未知值为 `0`。
2. Parser 各语言生产路径、调用事实、参数节点身份、Semantic 的 LSP/SCIP/Go 边界、CodeIndex 参数解析和 Mgsast 投影已完成迁移。
3. LSP、SCIP、Tree-sitter 原始协议字段保持 0-based，仅在适配边界转换；`MetaReturnPosition` 保持既有返回槽位语义。
4. 已更新抽取快照、跨模块参数槽位测试、模块实施记录和公共规范；旧生成 SQLite 索引已按新契约重建。
5. 语言级回归、Parser/Semantic/CodeIndex/Mgsast 全量测试和 workspace 编译回归均通过；旧生成索引、旧槽位断言和 Windows 临时锁问题已修正。
