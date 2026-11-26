# 统一 Code 节点到数据流端点解析方案

## 1. 背景

规则扫描和调用流搜索都需要把用户或规则得到的节点转换成可查询的数据流端点，但两者入口不同：

- `CODE` 模式先通过正则得到代码范围，再解析为一个或多个可能的图节点；
- `NODE` 模式直接从规则或用户请求得到图节点；
- `CF` 只关心调用关系；
- `SR` 从 Sink 反向查找调用者；
- `TF` 还需要确定 Source 返回值和 Sink 参数的绑定关系。

本方案统一“节点候选到数据流端点”的处理原则，但不强行统一 CODE、NODE、规则扫描和 WebUI 的完整业务流程。

## 2. 约束

规则格式保持不变，继续使用现有的 `sources`、`sinks`、`mode` 等字段。

不新增以下用户配置字段：

- `source_bindings`；
- `sink_bindings`；
- `entrypoints`；
- 用于指定返回槽或参数槽的规则字段。

返回槽、参数槽和调用点信息由图中的 `returns_to`、`arg_of`、`value_flow` 及调用元数据派生。运行时可以使用内部端点对象，但不能将其暴露为规则格式。

## 3. 总体流程

```mermaid
flowchart TD
    A[规则或用户输入] --> B{Locate}

    B -->|CODE| C[正则匹配代码范围]
    C --> D[代码范围解析图节点候选列表]

    B -->|NODE| E[解析已有图节点]

    D --> F[按 source/sink 角色过滤候选]
    E --> F
    F --> G{Flow Mode}

    G -->|CF| H[调用关系查询]
    G -->|SR| I[以 Sink 为根反向查询]
    G -->|TF| J{候选节点是否为数据流端点}

    J -->|是| K[直接使用节点及图证据]
    J -->|函数或方法| L[按角色发现关联数据流节点]

    L --> M{角色}
    M -->|Source| N[正向发现返回值型 Source]
    M -->|Sink| O[发现参数消费型 Sink]

    K --> P[候选端点独立查询]
    N --> P
    O --> P
    P --> Q[verified / candidate / execution_only]
```

## 4. CODE 模式

CODE 模式只负责文本和代码范围匹配，不直接把正则命中当作最终 Source 或 Sink。

```text
正则匹配
  → 代码范围
  → 图节点候选列表
  → 角色过滤
  → 按 NODE 模式继续解析
```

### 4.1 候选列表

代码范围可能对应多个节点，必须保留候选列表，不能无条件只取第一个节点。候选可能包括：

- 调用函数或方法；
- 包含该代码的外层函数；
- 局部变量、表达式值或字段节点；
- 同名或同位置的多个解析候选。

每个候选需要保留匹配证据、遍历节点、载体节点和缺口信息。

### 4.2 CODE 到 NODE

代码候选解析完成后，CODE 模式进入与 NODE 模式相同的角色处理流程：

- CF：使用调用节点进行调用流查询；
- SR：使用 Sink 候选进行反向查询；
- TF：根据候选是否为数据流端点，决定直接查询或继续发现关联端点。

## 5. NODE 模式

### 5.1 CF

Source 和 Sink 节点直接进入调用流查询：

```text
Source Node → calls → Sink Node
```

不要求返回槽或参数槽。

### 5.2 SR

SR 不需要 Source。Sink 节点作为反向查询根：

```text
Sink Node ← calls ← Caller
```

Sink 候选应优先保留可调用节点，但不能因为缺少 `arg_of` 就在 SR 阶段丢弃。

### 5.3 TF

TF 的处理分为两类：

#### 数据流节点

如果节点已经是明确的数据流端点，直接使用图中已有的绑定证据进行查询。

#### 函数或方法节点

函数或方法通常是入口点或容器，不一定是实际的数据流 Source/Sink，需要继续发现：

- Source 角色：沿函数内部调用和数据流关系正向发现返回值型 Source；
- Sink 角色：沿函数内部关系发现参数消费型 Sink；
- 每个发现结果独立执行 Source→Sink 查询。

函数节点本身不能仅因为存在调用路径就直接成为 verified TF Source。

## 6. Source 方向过滤

Source 候选应优先检查以下证据：

- 节点是函数或方法调用；
- 存在 `returns_to`；
- 存在有效 `return_position`；
- 后续存在 `value_flow`、`arg_of` 等值传播关系。

以下关系不能单独证明 TF Source：

- `calls`；
- `reads`；
- `member_of`；
- `depends_on_module`；
- 普通函数容器关系。

缺少返回槽证据时，不应直接删除候选，而应降级为候选结果并记录 Source binding 缺口。

## 7. Sink 方向过滤

`arg_of` 和 `arg_index` 是 Sink 参数绑定证据，不是 Sink 候选资格的硬条件。

Sink 处理应分层：

```text
Sink 模式匹配成功
  → 保留 Sink 候选
  → 尝试解析参数绑定
  → 根据绑定证据分类
```

### 7.1 绑定状态

- 有 `arg_of` 和有效 `arg_index`：参数已绑定，可进入 verified 判定；
- 有 `value_flow`、receiver 或调用点元数据：保留为 candidate；
- 没有参数绑定证据：保留节点，记录 `sink_slot_missing`；
- 节点不符合 Sink 角色：才拒绝。

这样可以覆盖：

- 参数边尚未展开的查询范围；
- 函数声明节点和具体调用点分离的情况；
- receiver、字段、可变参数和包装函数；
- 不同语言使用不同数据流边表示参数关系的情况；
- CF/SR 中不需要参数槽的 Sink。

## 8. 证据和结果分类

节点候选资格、槽位绑定证据和最终路径分类必须分开。

```text
节点匹配成功
  ≠ Source/Sink 已绑定
  ≠ 数据流已验证
```

建议分类如下：

| 状态 | 含义 |
|---|---|
| `matched` | 节点或代码候选匹配成功 |
| `bound` | Source 返回槽或 Sink 参数槽已绑定 |
| `verified` | 路径、调用点和槽位证据均满足要求 |
| `candidate` | 存在部分数据流证据，但仍有候选或绑定缺口 |
| `execution_only` | 只有调用关系，没有足够值传播证据 |
| `code_only` | 只有代码匹配，无法解析图节点 |

## 9. 多候选处理

多个节点或多个 Source 候选必须独立查询：

```text
SourceCandidate A → Sink → 结果 A
SourceCandidate B → Sink → 结果 B
```

禁止：

- 合并不同候选的 Source 返回槽；
- 合并不同规则上下文的 Sink 参数槽；
- 用一个候选的成功证据提升另一个候选；
- 只保留第一个节点而丢弃其他候选。

候选去重只允许基于节点身份、角色、槽位和调用上下文进行，不能只按节点名称去重。

## 10. 组件职责

```text
codeanchor
    代码范围 → 图节点候选

规则扫描适配器
    规则 sources/sinks → 节点候选

TF 端点解析
    节点候选 → 运行时 Source/Sink 端点

Graph Flow Query
    端点 → CF/TF/SR 路径

WebUI
    请求解析、候选展示和结果组装
```

不建议新增一个包含 `Locate`、`Mode`、`DiscoverNestedSources` 等大量开关的总入口。应共享无副作用的匹配、槽位派生和证据转换能力，保留规则扫描与 WebUI 各自的编排流程。

## 11. 实施顺序

1. 保持规则 YAML 格式不变。
2. 将 CODE 节点候选统一转换为 NODE 端点候选。
3. 为 Source 和 Sink 增加角色感知的候选过滤。
4. 将槽位解析作为图证据派生，不作为规则配置。
5. TF 函数/方法节点增加限界的内部数据流节点发现。
6. 多候选按独立查询和独立证据传播处理。
7. 统一 `verified`、`candidate`、`execution_only` 和缺口分类。
8. 增加 CODE、NODE、CF、SR、TF 以及多候选回归测试。

## 12. 验收重点

- CODE 正则命中多个节点时不会丢失候选；
- CODE Source/Sink 能进入对应的 NODE 处理链路；
- CF 不受 TF 槽位约束影响；
- SR 不因缺少 `arg_of` 而丢失 Sink；
- TF 直接选择数据流节点时可以直接查询；
- TF 选择普通函数或方法时可以发现关联 Source/Sink；
- 缺少槽位证据时结果降级而不是静默丢弃；
- 多个候选之间不存在证据串扰；
- 规则文件格式无需增加 Source/Sink slot 配置。
