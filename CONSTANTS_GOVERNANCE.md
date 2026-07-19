# 常量治理方案

## 目标

当前常量已经覆盖大部分硬编码字符串，但分类边界不清晰：Meta Key、Meta Value、节点/边枚举、来源语义、解析置信来源、框架标签混在一起。后续治理目标是：

1. 常量按语义域分层，避免同名/同值造成误用。
2. 保留兼容常量，但明确主语义字段。
3. 新代码只引用主常量，不再引入过时格式。
4. 常量文件按职责拆分，单文件保持可维护。

## 当前审计结果

审计范围：`parser / codeindex / semantic / mgsast`。

- `parser/basetypes/const_*.go` 中字符串常量约 475 个。
- 当前直接硬编码 Meta Key 已清零：
  - `.Meta["..."]`: 0
  - `meta["..."]`: 0
  - `Meta: map[string]any{"...": ...}`: 0
- 同值跨域常量约 27 组。多数不是错误，而是不同语义域碰巧使用相同字面量，例如：
  - `KindMethod = "method"` 与 `MetaMethod = "method"`
  - `KindField = "field"`、`MetaField = "field"`、`RefContextField = "field"`
  - `SourceImport = "import"` 与 `KindImport = "import"`
  - `ContractTopic = "topic"`、`MetaTopic = "topic"`、`KindTopic = "topic"`
- 当前未引用常量约 17 个，主要是预留或旧格式兼容项：
  - `ImportTypeFile / ImportTypeFunction / ImportTypeConstant / ImportTypeVariable`
  - 测试类 Meta：`MetaIsTest / MetaTestRole / MetaTestRunner / MetaIsTestFile / MetaSectionText`
  - Shape/contract 预留 Meta：`MetaJSONTag / MetaIsRequired / MetaIsRepeated / MetaFieldComment / MetaBindingVar`
  - 其他预留：`MetaTypeName / MetaTemporalHandlerKind / MetaNativeLang`

## 推荐语义分层

### 1. 主体枚举：节点、边、语言、契约

这些常量描述图模型主结构，优先级最高。

| 类型 | 当前文件 | 说明 |
| --- | --- | --- |
| `NodeKind` | `const_node_kind.go` | 节点类型，只能用于 `Node.Kind` / `ToNode.NodeKind` |
| `EdgeKind` | `const_edge_kind.go` | 边类型，只能用于 `Edge.Kind` |
| `Language*` | `const_lang.go` | 语言标识，只能用于 `Node.Language` / `ToNode.Language` |
| `Contract*` | `const_contract.go` | 契约类型，只能用于 contract 模块 |
| `ImportType*` | `const_import.go` | 导入形式，不等于节点类型；未使用项先保留兼容 |

规则：

- 不允许为了复用字面量把 `KindFunction` 当成 import type 使用。
- 同值不同域必须保留不同常量名。
- 新增主体枚举必须使用强类型别名，例如 `NodeKind` / `EdgeKind`。

### 2. import 来源分类：统一使用 `Source*`

这是当前最需要固定的主语义。

| 字段 | 主语义 | 规则 |
| --- | --- | --- |
| `Edge.Source` | import / 外部目标来源分类 | 主字段 |
| `Meta[MetaSource]` | 节点或 import 边来源镜像 | 与 `Edge.Source` 保持一致 |
| `Meta[MetaIsExternal]` | 兼容布尔字段 | 只保留兼容，不作为主判定 |
| `Edge.Origin` | 解析置信来源 | 不参与 std/third_party/workspace 分类 |

主常量：

- `SourceLocal`
- `SourcePkg`
- `SourceRepo`
- `SourceDep`
- `SourceStd`
- `SourceImport`
- `SourceMiss`
- `SourceRpc`
- `SourceUnknown`
- `SourceInline`

废弃方向：

- 不再新增 `ImportOriginWorkspace / ImportOriginStdlib / ImportOriginThirdParty / ImportOriginUnknown` 这类 origin 常量。
- workspace / stdlib / third_party 分类必须收敛到 `Source*`，其中 third_party 对应 `SourceDep`。
- `MetaIsExternal` 只用于兼容旧查询和索引，不作为新逻辑入口。

### 3. 解析置信来源：`Origin*` 与 `Tier*`

`Origin*` / `Tier*` 只描述“这条边如何被解析出来、可信度如何”，不描述 import 属于标准库还是第三方。

| 常量 | 语义 |
| --- | --- |
| `OriginLSPResolved` | 编译器/LSP 精确解析 |
| `OriginLSPDispatch` | 编译器/LSP 调度解析 |
| `OriginASTResolved` | AST 结构确定解析 |
| `OriginASTInferred` | AST 启发式推断 |
| `OriginTextMatched` | 文本/名称匹配 |
| `OriginSpeculative` | 推测型解析 |
| `TierLSP / TierAST / TierHeuristic` | `Origin` 的展示/过滤层级 |

规则：

- `Edge.Origin` 是主字段。
- `Edge.Tier` 是 `Origin` 的投影，由 `OriginToTier` 推导。
- `MetaOrigin` 不应用于边解析置信来源；只允许作为业务域局部元数据兼容项。新代码应优先新增更具体的 key，例如 `MetaTemporalNameOrigin`。

### 4. Meta Key：只表达字典键

`Meta*` 前缀应专用于 `Meta map[string]any` 的 key。当前 `const_meta.go` 混入了部分 value 常量，需要拆分。

推荐拆分：

| 新文件 | 内容 |
| --- | --- |
| `const_meta_core.go` | 通用 key：`MetaSource / MetaType / MetaValue / MetaKind / MetaName / MetaMethod` |
| `const_meta_symbol.go` | 符号/类型 key：`MetaSignature / MetaReturnType / MetaParams / MetaReceiver*` |
| `const_meta_import.go` | import/source key：`MetaImportPath / MetaImportType / MetaIncludeKind / MetaStdImport / MetaReplace` |
| `const_meta_dataflow.go` | 数据流 key：`MetaArgIndex / MetaArgPosition / MetaReturnPosition / MetaCalleeTarget` |
| `const_meta_contract.go` | contract/HTTP/shape key：`MetaContractID / MetaPathParams / MetaShape / MetaStatusCodes` |
| `const_meta_framework.go` | 框架 key：Spring/Gin/Temporal/gRPC/RN/Fabric/Symfony 等 |
| `const_meta_metrics.go` | 指标 key：complexity/coverage/churn/score/count |
| `const_meta_legacy.go` | 兼容或待淘汰 key：`MetaIsExternal / MetaOrigin / MetaExternal` 等 |

命名规则：

- `MetaXxx` 只表示 key，不表示 value。
- 如果是 value，不能命名为 `MetaXxx`。
- key 的注释必须说明：
  - 值类型：`string / bool / int / []string / map[string]any`
  - 主使用域：parser / resolver / codeindex / semantic / mgsast
  - 是否兼容字段

### 5. Meta Value：单独命名，不和 key 混放

当前混放示例：

- `MetaModeGoroutine = "goroutine"`：这是 `MetaMode` 的 value，不是 key。
- `MetaDispatchStatic = "static"`：这是 `MetaDispatch` 的 value，不是 key。
- `FrameworkSymfony = "symfony"`：这是 `MetaFramework` 的 value。
- `ResolverScopeCodeIndex / ResolverScopeBuiltin`：这是 `MetaResolverScope` 的 value。

推荐迁移命名：

| 当前常量 | 推荐常量 | 说明 |
| --- | --- | --- |
| `MetaModeGoroutine` | `ModeGoroutine` | `MetaMode` 的值 |
| `MetaDispatchStatic` | `DispatchStaticValue` 或 `MetaValueDispatchStatic` | 避免与 `codeindex/pkg/lang.DispatchStatic` 混淆 |
| `FrameworkSymfony` | `FrameworkSymfony` | 可保留，但应移动到 `const_framework.go` |
| `ResolverScopeCodeIndex` | `ResolverScopeCodeIndex` | 可保留，移动到 `const_resolver_scope.go` |
| `ResolverReasonCrossFileOrDynamic` | `ResolverReasonCrossFileOrDynamic` | 可保留，移动到 `const_resolver_scope.go` |

新增 value 常量建议按域命名：

- `Mode*`
- `Dispatch*Value`
- `Framework*`
- `ResolverScope*`
- `ResolverReason*`
- `SemanticCategory*`
- `EventKind*`
- `Source*`
- `ReturnUsage*`
- `Visibility*`

### 6. `Via` 常量

`Edge.Via` 是边结构上的一等字段，用于表达“这条边通过什么框架/推导通道生成”。

当前状态：
- parser 生产代码已迁移到 `edge.Via = basetypes.Via*`。
- `legacy via meta key` 不再作为主语义写入；`legacy via meta key` 仅保留 legacy 兼容。
- codeindex SQLite 已持久化 `edges.via`，读写和查询列序已与 `scanEdge` 对齐。

规则：
- `Via*` 常量只能作为 `Edge.Via` 的值。
- via 不参与边身份、去重键、`Origin` 或 `Tier` 推导。
- via 不表达 import 来源分类；stdlib / third_party / workspace 只能使用 `Edge.Source` / `Source*`。
- 新代码禁止写 `edge.Meta[ via]`。

## 需要明确的兼容/淘汰关系

### 已被新格式替代，不应继续扩展

| 旧格式/旧方向 | 新格式 | 处理 |
| --- | --- | --- |
| `ImportOrigin*` | `Edge.Source` + `Source*` | 不再新增 |
| `MetaIsExternal` 作为来源主判定 | `Edge.Source` / `MetaSource` | 仅兼容 |
| `MetaOrigin` 表示边解析来源 | `Edge.Origin` | 禁止新用法 |
| `legacy via meta key` 作为主语义 | `Edge.Via` | 已迁移，禁止新写入 |
| 字符串 `"stdlib"` 判断 import 来源 | `SourceStd` | 替换 |
| 字符串 `"third_party"` 判断 import 来源 | `SourceDep` | 替换 |

### 同值但不应合并

这些常量字面量相同，但语义域不同，不能为了“去重”合并：

- `KindFunction` vs `ImportTypeFunction`
- `KindField` vs `MetaField` vs `RefContextField`
- `KindModule` vs `MetaModule` vs `ImportTypeModule`
- `KindTopic` vs `MetaTopic` vs `ContractTopic`
- `KindPackage` vs `ImportTypePackage` vs `VisibilityPackage`
- `SourceUnknown` vs `ModuleKindUnknown`

判断标准：如果赋值目标字段不同，就保留不同常量。

## 文件重构方案

### P0：只拆文件，不改语义

目标：降低 `const_meta.go` 复杂度，不改变任何导出常量名。

1. 按上面的 `const_meta_*.go` 拆分 `const_meta.go`。
2. 保持所有现有常量名和值不变。
3. 增加每组 key 的类型注释。
4. 新增 `const_meta_values.go`，先把 value 常量移动过去，但不重命名。
5. 全项目 `go test ./...`。

### P1：建立新命名并保留别名

目标：让新代码使用清晰命名，同时不破坏旧代码。

示例：

```go
const (
	ModeGoroutine = "goroutine"

	// Deprecated: use ModeGoroutine.
	MetaModeGoroutine = ModeGoroutine
)
```

适用对象：

- `MetaModeGoroutine`
- `MetaDispatchStatic`
- 后续发现的其他 `Meta*` value 常量

### P2：集中废弃兼容常量

目标：明确历史债务，但不立即删除。

建议新增 `const_deprecated.go` 或 `const_meta_legacy.go`：

- `MetaIsExternal`
- `MetaOrigin`
- `MetaExternal`
- 未使用的 `ImportTypeFile / ImportTypeFunction / ImportTypeConstant / ImportTypeVariable`

每个 deprecated 常量必须写明替代方案。

### P3：加静态检查

目标：防止常量化退化。

建议增加脚本或测试：

1. 禁止 `.Meta["..."]`。
2. 禁止 `meta["..."]`。
3. 禁止 `Meta: map[string]any{"...": ...}`。
4. 禁止新增 `ImportOrigin*`。
5. 禁止 `Meta*` value 常量，除非放在 legacy 别名区。

## 新增常量决策规则

新增常量时按以下顺序判断：

1. 是字段主枚举吗？
   - 节点类型 → `NodeKind`
   - 边类型 → `EdgeKind`
   - 语言 → `Language*`
   - import source → `Source*`
   - origin/tier → `Origin* / Tier*`
2. 是 `Meta` 的 key 吗？
   - 使用 `Meta*`
   - 放到对应 `const_meta_*.go`
3. 是某个 `Meta` key 的 value 吗？
   - 不使用 `Meta*` 前缀
   - 使用 `Mode* / Framework* / ResolverScope* / SemanticCategory*` 等域名前缀
4. 是测试期或兼容期临时字段吗？
   - 放入 legacy 区，并写替代方案或删除条件

## 推荐下一步实施顺序

1. P0：拆分 `const_meta.go`，不改任何常量名和值。
2. P1：把 `MetaModeGoroutine`、`MetaDispatchStatic` 改为新 value 常量 + deprecated alias。
3. P2：把 `MetaIsExternal / MetaOrigin / legacy via meta key` 的兼容语义写入代码注释。
4. P3：增加常量化静态测试，阻止新的硬编码 Meta key。
5. P4：逐步清理未引用常量；如暂不删除，统一移动到 legacy/predefined 区。
