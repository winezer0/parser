# ParserContext 上下文应用收敛方案

## 一、实施基线

本方案在 `refactor/edge-emitter` 合并后执行，并以该分支已经完成的 parser 构造层重构为基线：

1. Tree-sitter 解析器统一复用已有 `*NodeEmitter`；
2. 节点和边只通过 `Node(NodeSpec)`、`Edge(EdgeSpec)` 构造；
3. `PrepareNode`、`PrepareEdge`、`MakeEdge`、`MakeEdgeWithMeta` 已删除，不得恢复兼容入口；
4. 已知的 `Meta`、`Vias`、`SourceFile`、Alias、Origin 和解析字段在 `NodeSpec/EdgeSpec` 中提供；
5. `Edge` 的动态后处理只用于构造时无法确认的推导结果；
6. UNRS 目标统一由 `ToNode.ToNodeID()` 生成；
7. 静态检查禁止生产代码使用临时 `NewNodeEmitter(...).Edge(...)` 和旧构造入口。

因此，本方案不再迁移 Edge 构造方式，只收敛 ParserContext 的规则所有权、注入时机和对象生命周期。

项目处于开发阶段，不保留旧 API、旧参数元数据或旧行为兼容层。

## 二、当前剩余问题

`basetypes` 当前提供三个类型安全的上下文函数：

```go
func ApplyParserContextToNode(n *Node, pc *ParserContext)
func ApplyParserContextToToNode(t *ToNode, pc *ParserContext)
func ApplyParserContextToEdge(e *Edge, pc *ParserContext)
```

实施前基线存在以下问题（当前均已收敛）：

1. `pipeline` 曾在创建 emitter 后通过 `em.Context = pc` 注入上下文，初始化可遗漏，原始 Context 也可在 emitter 生命周期内被外部修改；
2. Go、Java、Kotlin、C#、C++、PHP、Rust 和 `langutils` 仍存在直接调用 `ApplyParserContextToToNode` 的路径；
3. `NodeEmitter.Edge` 已在序列化前处理 ToNode，但 `ApplyParserContextToEdge` 又解析并重编码 `Edge.To`，形成重复目标处理；
4. `ApplyParserContextToEdge` 还同步参数位置键，与 Context 职责无关；
5. Node、ToNode、Edge 各自重复读取可空的 Workspace/Module Context；
6. 当前 `InitNodeID()` 明确包含 `QualName`，但 `NodeEmitter.Node` 仍可能先生成 ID 再更新 QualName；
7. Direct Parser 需要继续使用 basetypes，但不能形成第二套通用构造器。

## 三、设计目标

1. ParserContext 字段提取和映射规则只有一套权威实现；
2. Context 在 `NodeEmitter` 创建时深拷贝为私有快照，禁止后续替换或受外部修改影响；
3. Tree-sitter 语言包不直接调用底层 `ApplyParserContextToXxx`；
4. Node 和 Edge 从结构化 Spec 一次完成默认值、Context、规范化和身份生成；
5. Direct Parser 保持不依赖 Tree-sitter；
6. Edge Context 应用只负责 Edge Meta，不承担 target 重编码、参数元数据兼容、ImportBinding 推导或 resolver 逻辑；
7. 下游仍需要的 Edge workspace/module Meta 保持完整。

## 四、非目标

- 不新增 `ApplyParserContext(any, pc)` 或反射、泛型分派入口；
- 不恢复 `PrepareNode/PrepareEdge`；
- 不增加 `PrepareTarget`、第二种 Edge 工厂或通用构造兼容层；
- 不让 semantic、codeindex、mgsast 使用 Tree-sitter `NodeEmitter`；
- 不提前抽取供单个 Direct Parser 使用的公共 emitter；
- 不在本方案中改变 UNRS、ImportBinding 或 SourceCol 的最终数据契约。

## 五、最终职责边界

### 5.1 basetypes

`basetypes` 是 ParserContext 映射规则的唯一所有者，保留三个类型安全函数，供 `NodeEmitter`、Direct Parser 和基础构造入口复用。

新增深拷贝函数，复制 Workspace、Module 及其嵌套值，使 emitter 不持有调用方可变 Context：

```go
func CloneParserContext(pc *ParserContext) *ParserContext
```

引入私有只读值对象，一次展开可空 Context：

```go
type parserContextValues struct {
    repoPrefix     string
    workspaceID    string
    projectID      string
    scopeID        string
    workspaceRoot  string
    moduleName     string
    moduleRoot     string
    moduleLanguage string
}

func parserContextValuesFrom(pc *ParserContext) parserContextValues
```

内部按真实语义拆分字段写入，不使用 `includeIdentity bool` 一类策略参数：

```go
func applyContextToNodeFields(n *Node, values parserContextValues)
func applyContextToTargetFields(t *ToNode, values parserContextValues)
func applyContextToNodeMeta(meta *map[string]any, values parserContextValues)
func applyContextToEdgeMeta(meta *map[string]any, values parserContextValues)
```

统一规则：

- 只填充空字段；
- 不覆盖调用方显式值和已有 Meta；
- 空值不创建 Meta map；
- Node workspace 身份保存在结构化字段中，不重复写入 Node Meta；
- Edge 保留 workspace/module Meta，供下游解析阶段使用；
- `ApplyParserContextToToNode` 只补充目标结构化身份；
- `ApplyParserContextToEdge` 只补充 Edge workspace/module Meta，不读取或重写 `Edge.To`；
- resolved、unresolved 和非 canonical target 的处理都不再隐藏在 Edge Context 应用中。

### 5.2 NodeEmitter

Tree-sitter 解析器只通过 `NodeEmitter` 构造 Node 和 Edge。Context 必须在构造时注入：

```go
type NodeEmitterConfig struct {
    Root     *sitter.Node
    FilePath string
    FileID   string
    Language string
    Result   *basetypes.ExtractionResult
    Context  *basetypes.ParserContext
}

func NewNodeEmitter(config NodeEmitterConfig) *NodeEmitter
```

构造函数必须调用 `basetypes.CloneParserContext(config.Context)`，将结果保存在不可导出的 `context` 字段。不得返回原始 Context 指针；调用方确需读取时，仅提供 `ScopeID()`、`ModuleRoot()` 等按需只读方法。

不得增加旧五参数构造函数兼容包装。一次性修改全部调用方。

### 5.3 Direct Parser

MyBatis 等 Direct Parser 继续依赖 `basetypes`，由 extraction state 保存 `ParserContext`，并使用少量局部方法组织调用：

```go
func (s *myBatisExtractionState) node(spec ...)
func (s *myBatisExtractionState) toNode(spec ...)
func (s *myBatisExtractionState) edge(spec ...)
```

这些方法只适配 Direct Parser 状态，不复制 ParserContext 映射、ID 编码和 Edge 规范化规则。Direct Parser 构造目标时必须先调用 `ApplyParserContextToToNode`，再调用 `ToNodeID()`；不得依赖 `ApplyParserContextToEdge` 事后修正目标。出现第二个稳定且等价的 Direct Parser 场景后，才重新评估无 AST emitter。

### 5.4 下游模块

semantic、codeindex、mgsast 不依赖 `tsemitter`。它们继续消费已经完成 Context 应用的 basetypes Node/Edge，并通过结构化字段或既定 Meta 获取作用域信息。

## 六、唯一生命周期

### 6.1 Node

`NodeEmitter.Node(spec)` 的固定顺序：

```text
应用 emitter 默认 FilePath、Language、PkgName
→ 写入 NodeSpec 显式字段
→ 提升 import 临时分类到结构化字段
→ 应用 ParserContext
→ 生成最终 QualName
→ 最后生成或验证 Node.ID
```

约束：

- 自动 ID 生成后不得修改参与身份的字段；
- `QualName` 已确认参与 `InitNodeID()`，自动生成 ID 时必须先完成 QualName；
- `NodeSpec.ID` 继续表示调用方已经生成的权威 canonical identity，`NodeEmitter` 不重新计算或静默替换；
- 逐一审计生产代码中的 `NodeSpec.ID` 调用点，确保 ID 在最终 Context、QualName 和结构化身份确定后生成；
- 对可解析的显式 ID 增加契约测试，校验其身份字段与最终 Node 一致；不为此改变 `Node()` 返回签名；
- `Node()` 不追加结果，调用方只执行一次 `Result.AddNode`。

### 6.2 Edge

`NodeEmitter.Edge(spec)` 的固定顺序：

```text
应用 ToNode 默认 Language
→ 对 ToNode 应用 ParserContext
→ 由 ToNode 生成 canonical target ID
→ 一次写入 EdgeSpec 的全部已知字段
→ 填充默认 Origin、ResolutionState 和 unresolved 原因
→ 应用只写 Meta 的 Edge Context
→ 清理 parser 临时 import 分类 Meta
```

约束：

- 已知 Meta、Vias、Alias、SourceFile 必须进入 `EdgeSpec`；
- Context 不负责猜测调用目标、ImportBinding 或 receiver；
- `ApplyParserContextToEdge` 不再解析、补充或重新编码 `Edge.To`；
- Edge 构造后仅允许动态推导阶段补充当时无法确定的信息；
- `Edge()` 不追加结果，调用方只执行一次 `Result.AddEdge`。

## 七、参数元数据与 Context 解耦

当前 `ApplyParserContextToEdge` 会同步 `MetaArgIndex` 和 `MetaArgPosition`。该行为与 ParserContext 无关，必须移除。

由于项目不保留旧兼容，统一选择 `MetaArgIndex` 作为唯一参数位置字段。该修改作为独立的跨模块原子提交实施；实施前的下游审计只用于确认迁移范围，不再保留双字段方案：

1. parser 各语言和 dataflow materializer 统一只生产 `MetaArgIndex`；
2. basetypes flow fact 与 codeindex 消费端统一读取该字段；
3. semantic、mgsast 若存在透传、快照或查询字段，同步修改；
4. 删除 `MetaArgPosition`、双写逻辑和兼容测试；
5. 参数字段规范化发生在 fact/materializer 边界，不进入 ParserContext 代码。

## 八、调用方迁移

### 8.1 pipeline

将：

```go
em := NewNodeEmitter(root, filePath, fileID, language, result)
em.Context = pc
```

改为一次构造：

```go
em := NewNodeEmitter(NodeEmitterConfig{
    Root: root, FilePath: filePath, FileID: fileID,
    Language: language, Result: result, Context: pc,
})
```

### 8.2 Tree-sitter 语言包

清理语言包中的直接 Context 应用：

```go
ApplyParserContextToToNode(&target, em.Context)
edge := em.Edge(EdgeSpec{To: target, ...})
```

改为只传入结构化目标：

```go
edge := em.Edge(EdgeSpec{To: target, ...})
```

重点覆盖 Go、Java、Kotlin、C#、C++、PHP、Rust 和 `langutils`。语言逻辑负责表达事实，Context 补全由 emitter 统一完成。

### 8.3 基础入口

- `PrepareFileNode` 可继续调用 `ApplyParserContextToNode`，但必须在最终 QualName 和 ID 生成前执行；
- `ToNodeIDWithContext` 仅属于 basetypes/Direct Parser 边界；语言层使用已有 emitter 的 `ToNodeID`，无调用的旧包装直接删除；
- 无调用的包装函数直接删除，不保留 deprecated 兼容入口。

### 8.4 静态检查边界

生产代码静态检查新增以下规则：

1. 禁止 `parser/languages` 直接调用三个 `ApplyParserContextToXxx`；
2. 禁止 `parser/languages` 调用 `ContextSnapshot` 或 `ToNodeIDWithContext`，也不得恢复完整 Context 读取能力；
3. 禁止任何生产代码执行 `em.Context = ...` 或访问可写 Context 字段；
4. 允许 `basetypes`、`tsemitter` 内部实现和明确的 Direct Parser/基础入口调用类型安全函数；
5. 测试可直接调用 basetypes 函数验证契约，但不得恢复旧构造 API。

## 九、实施阶段

### Phase 0：合并基线

1. 合并 `refactor/edge-emitter`；
2. 确认旧构造符号和 `Prepare*` 静态检查通过；
3. 确认 parser、semantic、codeindex、mgsast 基线测试通过。

### Phase 1：固定 Context 契约

1. 补齐 Node、ToNode、Edge 的表驱动测试；
2. 固化只填空值、Meta 不覆盖，以及 ToNode 补充 Context 后生成 canonical unresolved ID 的规则；
3. 固化下游需要的 Edge workspace/module Meta；
4. 固化 ToNode 在序列化前补充 Context、Edge Context 不重写 target 的规则；
5. 固化自动 ID 在 QualName 后生成，并固定显式 ID 的权威输入契约。

### Phase 2：收敛 basetypes 实现

1. 引入 `parserContextValues`；
2. 提取类型明确的字段和 Meta 写入函数；
3. 保持三个公开 Context 函数的类型边界；
4. 增加 `CloneParserContext` 深拷贝；
5. 从 `ApplyParserContextToEdge` 删除 target 重编码和参数位置同步。

### Phase 3：固定 NodeEmitter 初始化

1. 引入 `NodeEmitterConfig`；
2. 构造时保存 Context 深拷贝，并隐藏可写 Context 字段；
3. 一次性迁移生产代码和测试调用方；
4. 不保留五参数构造兼容函数。

### Phase 4：迁移语言调用方

1. 删除语言包直接 `ApplyParserContextToXxx`；
2. 所有 ToNode Context 应用交给 `NodeEmitter.Node/Edge`；
3. 保留 Direct Parser 和基础边界的显式 basetypes 调用；
4. 增加静态检查，禁止 `parser/languages` 绕过 emitter。

### Phase 5：跨模块删除参数兼容语义

1. 确认唯一参数位置字段；
2. 在同一提交中迁移 parser、codeindex 及实际受影响的 semantic、mgsast 消费端；
3. 删除双写、同步和旧 fixture；
4. 验证 dataflow 边身份及参数顺序不变。

### Phase 6：文档与完整验证

1. 更新语言解析器规范和实现流程；
2. 更新 `parser/implementation-notes.md`；
3. 检索旧入口、可写 Context 和重复字段映射；
4. 完成四模块快速及完整测试。

ParserContext Phase 1—4 完成后，再实施《UNRS 与 ImportBinding 优化实施方案》的 SourceCol 和目标语义修改；Phase 5 可独立完成，但不得与 SourceCol/ImportBinding 大范围变更混成一个提交。

## 十、测试方案

### 10.1 basetypes

- nil Context 和 nil 目标；
- 只填充缺失字段，不覆盖显式值；
- 空 Context 不创建 Meta；
- Node workspace 身份不重复进入 Meta；
- Edge workspace/module Meta 完整；
- `ApplyParserContextToToNode` 补充 ScopeID 后，由调用方生成 canonical unresolved ID；
- `ApplyParserContextToEdge` 对 resolved、unresolved 和非 canonical target 均不修改；
- `CloneParserContext` 完整深拷贝，修改原始 Context 不影响快照；
- 参数位置处理与 Context 完全独立。

### 10.2 tsemitter

- Context 在 config 构造时生效；
- Context 不能在构造后替换，修改原始 Context 不影响 emitter；
- Node 在最终身份字段确定后生成 ID；
- 自动 Node ID 包含最终 QualName；可解析的显式 Node ID 与最终身份字段一致；
- EdgeSpec.To 在第一次序列化前应用 Context；
- 已知 Meta、Vias、Alias、SourceFile 不依赖后处理；
- Node/Edge 各只追加一次；
- 不存在临时 `NewNodeEmitter(...).Edge(...)` 生产调用。

### 10.3 语言与下游回归

- Go、Java、Kotlin、C#、C++、PHP、Rust import target；
- endpoint、receiver、value reference 和 dataflow target；
- MyBatis resolved/unresolved target；
- Direct Parser 的 ToNode 在 `ToNodeID()` 前完成 Context 应用；
- codeindex importlink、resolver/calltarget 对 Edge scope Meta 的消费；
- semantic Edge 重写后 Context Meta 保留；
- Memory Graph 与 SQLite Graph 行为一致。

## 十一、验收标准

1. `parser/languages` 生产代码不直接调用 `ApplyParserContextToNode/ToNode/Edge`；
2. Tree-sitter 解析器只通过现有 `*NodeEmitter` 的 `Node/Edge` 构造图元素；
3. 不存在 `PrepareNode`、`PrepareEdge`、`MakeEdge`、`MakeEdgeWithMeta`；
4. Context 在 emitter 构造时深拷贝并固定，不存在 `em.Context = pc`；
5. ParserContext 映射只有一套权威实现；
6. Edge Context 代码不再重编码 target，也不再同步参数位置键；
7. 自动 Node ID 在最终身份字段和 QualName 确定后生成，显式 ID 调用点满足权威输入契约；
8. ToNode 在首次序列化前携带正确 ScopeID，Edge Context 不再事后修正 target；
9. 下游需要的 Edge workspace/module Meta 保持完整；
10. Direct Parser 不依赖 Tree-sitter，也不复制 Context 映射；
11. 静态检查、parser 全量测试和四模块 workspace 测试通过；
12. 不保留旧构造函数、旧字段双写或数据库兼容代码。

## 十二、最终结构

```text
ParserContext
    │
    ├── basetypes parserContextValues（唯一字段提取和映射）
    │       ├── ApplyParserContextToNode
    │       ├── ApplyParserContextToToNode
    │       └── ApplyParserContextToEdge
    │
    ├── NodeEmitter（Tree-sitter 唯一构造入口）
    │       ├── Node(NodeSpec)
    │       └── Edge(EdgeSpec)
    │
    └── Direct Parser state
            └── 复用 basetypes 的局部适配
```

本方案收敛的是 ParserContext 规则所有权和构造生命周期。`Node`、`ToNode`、`Edge` 的类型安全函数因语义边界不同而保留，但 Tree-sitter 语言包只能通过 `NodeEmitter` 使用这些规则。
