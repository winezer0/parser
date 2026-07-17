# Implementation Notes

本文件记录实现过程中规范未明确说明而必须做出的决策、需修改的内容、权衡取舍以及其他需要了解的信息。

---

## 缺陷报告 #001：MakeToNodeMETH IsResolved 语义矛盾

**发现日期**：2026-07-16
**状态**：已修复
**修复日期**：2026-07-16
**影响模块**：`parser/basetypes/tonode_id_make.go`、`parser/basetypes/tonode_id.go`、各语言提取器调用方

---

### 四、实际修复方案

#### 4.1 方案选择

经分析发现，原方案 A（新增 `MakeToNodeExtMETH`）不够彻底。进一步审查发现：

1. `MakeToNodeMETH` 的 `filePath` 和 `typeName` 参数在所有 11 处调用中**全部为空字符串**
2. 同样的错位也存在于 `MakeToNodeFUNC`（4 处调用）和 `MakeToNodeTYPE`（18 处调用）——它们的 `filePath` 参数也**全部为空**
3. 这三个函数的设计意图（有源码坐标的本地符号）与实际使用（无坐标的外部符号）完全不匹配

最终选择：**删除三个工厂函数，调用方直接构造 `ToNode`**。

#### 4.2 核心修改

**删除的函数**（`tonode_id_make.go`）：
- `MakeToNodeFUNC(filePath, name, pkg string) ToNode`
- `MakeToNodeTYPE(filePath, name, pkg string) ToNode`
- `MakeToNodeMETH(filePath, typeName, method, pkg string) ToNode`

**修改 `isComplete()`**（`tonode_id.go`）：将 `SourceExt` 快捷入口改为 Source 优先分区判定：

```go
func (t ToNode) isComplete() bool {
    // 外部/标准库符号：通过逻辑字段标识（Source 优先判定）
    if t.Source != "" && t.Source != SourceLocal {
        baseOk := t.PkgName != "" && t.Language != ""
        if t.NodeKind == KindMethod {
            return baseOk && t.Method != ""
        }
        return baseOk && t.Name != ""
    }
    // ... 本地符号判定不变
}
```

**关键改动**：
- 去掉了 `Source == SourceExt` 特殊入口，所有外部来源（SourceExt/SourceStd/SourceSys/SourceRpc）共用统一逻辑
- `KindMethod` 外部场景正确检查 `Method` 而非 `Name`

#### 4.3 调用方迁移统计

| 语言 | 文件数 | 替换次数 |
|------|--------|----------|
| Go | 8 | 25 |
| Python | 4 | 14 |
| Java | 6 | 12 |
| Kotlin | 1 (+langutils 1) | 2 |
| C++ | 1 | 1 |
| **合计** | **21** | **54** |

#### 4.4 不变量

- **已移除**：所有 `MakeToNode*` 函数（`MakeToNodePARAM`、`MakeToNodeIMPORT`、`MakeToNodeIMPORTWithAlias`、`MakeToNodeFIELDREAD`、`MakeToNodeINDEXREAD`、`MakeToNodeCALL` 等）——统一改为 `basetypes.ToNode{...}` 直接构造
- **保留**：`IsResolved` 字段——在其他场景中有合法用途（如已确定 ID 的边目标）

---

### 一、问题情况

#### 1.1 现象

外部方法调用（如 `fmt.Println`、`os.File.Write`）的 `ToNode` 被标记为 `IsResolved: true`，但 `EncodeToNode()` 输出的标识符前缀却是 `UNRS::`——语义自相矛盾。

#### 1.2 矛盾产生的代码路径

```
MakeToNodeMETH(filePath="", method="Println", pkg="fmt")
  → 返回 ToNode { IsResolved: true, FilePath: "", StartLine: 0, Source: "" }

EncodeToNode()
  → t.IsResolved (=true) && t.isComplete() (=false)
  → 输出 "UNRS::..."
```

#### 1.3 根因分析

**三层设计断裂**：

| 层次 | 函数 | 问题 |
|---|---|---|
| 构造层 | `MakeToNodeMETH()` | 硬编码 `IsResolved: true`，无 `Source`/`StartLine` 参数，无法表达"外部符号" |
| 判定层 | `isComplete()` | 对 `KindMethod` 仅检查源码坐标(`FilePath+StartLine`)，外部符号走不通 |
| 编码层 | `EncodeToNode()` | `IsResolved=true` 但 `isComplete()=false` → 输出 `UNRS::` |

#### 1.4 `isComplete()` 对 `KindMethod` 的判定逻辑

```go
// tonode_id.go:104-106 — SourceExt 快捷路径（可在外部符号上返回 true）
if t.Source == SourceExt {
    return t.Name != "" && t.PkgName != "" && t.Language != ""
}

// tonode_id.go:117-118 — KindMethod 默认路径（依赖源码坐标）
case KindMethod:
    return t.FilePath != "" && t.StartLine > 0 && (t.Name != "" || t.Method != "")
```

矛盾点：`MakeToNodeMETH()` 既不设置 `Source=SourceExt`（无此参数），也不设置 `StartLine`（无此参数），导致快捷路径和默认路径都不满足。

#### 1.5 所有调用方均存在此问题

| 文件 | 行 | 调用方式 |
|---|---|---|
| `languages/golang/call_edges.go` | 55 | `MakeToNodeMETH("", "", c.method, "")` |
| `languages/golang/call_edges.go` | 66 | `MakeToNodeMETH("", "", c.method, importPath)` |
| `languages/golang/call_edges.go` | 71 | `MakeToNodeMETH("", "", c.method, "")` |
| `languages/java/calls_processor.go` | 26 | `MakeToNodeMETH("", "", c.name, "*")` |
| `languages/java/calls_processor.go` | 63 | `MakeToNodeMETH("", "", c.name, "*")` |
| `languages/python/edges.go` | 68 | `MakeToNodeMETH("", "", c.name, importPath)` |
| `languages/python/edges.go` | 77 | `MakeToNodeMETH("", "", c.name, "")` |
| `languages/python/edges.go` | 102 | `MakeToNodeMETH("", "", c.name, importPath)` |

全部传入 `FilePath=""`，无一方设置 `Source` 或 `Language`。

#### 1.6 对比：已正确实现的路径

`semantic/goanalysis/externals_node.go:11-32` 的 `externalNodeID()` **不使用 `MakeToNodeMETH()`**，而是直接构造 `ToNode` 并设置 `Source: SourceExt`：

```go
tn := basetypes.ToNode{
    NodeKind:   kind,
    Name:       obj.Name(),
    PkgName:    importPath,
    Language:   basetypes.LanguageGo,
    Source:     basetypes.SourceExt,       // ← 关键
    IsResolved: true,
}
```

该路径下 `isComplete()` 走 `SourceExt` 快捷路径 → 返回 `true` → `EncodeToNode` 输出 `NODE::`，无矛盾。

---

### 二、影响修改的范围

#### 2.1 核心文件

| 文件 | 修改类型 | 说明 |
|---|---|---|
| `parser/basetypes/tonode_id_make.go` | 函数签名变更 | `MakeToNodeMETH` 增加 `Source`/`Language` 参数，或新增专用函数 |
| `parser/basetypes/tonode_id.go` | 判定逻辑调整（可选） | 确认 `isComplete()` 对 `KindMethodSourceExt` 场景无需 `Method` 字段 |

#### 2.2 调用方迁移（8 处）

| 文件 | 行数 | 当前问题 | 迁移方案 |
|---|---|---|---|
| `languages/golang/call_edges.go` | 55, 66, 71 | `FilePath=""`, 无 `Source`/`Language` | 补充 `SourceExt` + `LanguageGo` |
| `languages/java/calls_processor.go` | 26, 63 | `FilePath=""`, 无 `Source`/`Language` | 补充 `SourceExt` + `LanguageJava` |
| `languages/python/edges.go` | 68, 77, 102 | `FilePath=""`, 无 `Source`/`Language` | 补充 `SourceExt` + `LanguagePython` |

#### 2.3 潜在影响分析

- **数据兼容性**：修改仅影响 `EncodeToNode()` 输出格式（`UNRS::` → `NODE::`），已持久化的节点 ID 需重编码
- **下游依赖**：`EncodeToNode` 有 22+ 调用方（见 blast radius），但本次修改仅改变输出前缀，不影响字段结构
- **测试影响**：所有断言 `EncodeToNode` 输出为 `UNRS::` 的测试用例需同步更新

#### 2.4 不做修改的部分

- `MakeToNodeFUNC` / `MakeToNodeTYPE` / `MakeToNodeFIELD` 等类似函数本次**不修改**，因为它们目前仅用于有源码坐标的场景。如果后续发现同类问题，可统一重构。
- `isComplete()` 整体判定框架不做调整，仅确认现有 `SourceExt` 路径能正确覆盖外部方法场景。

---

### 三、修复思路

#### 3.1 方案对比

| 方案 | 描述 | 优点 | 缺点 |
|---|---|---|---|
| **A：扩展 `MakeToNodeMETH` 参数** | 增加 `Source`、`Language` 参数 | 改动集中 | 参数增至 6 个（突破≤5约束）；签名变动影响全部 8 个调用方 |
| **B：新增专用函数 `MakeToNodeExtMETH`** | 保持 `MakeToNodeMETH` 不变，新建专用函数 | 职责分离，不影响现有签名；调用方可按需选用 | 函数表膨胀 |
| **C：MakeToNodeMETH改为可变参数/Option模式** | `MakeToNodeMETH(typeName, method, pkg, opts...)` | 向后兼容；扩展灵活 | Go 没有默认参数，所有调用方仍需传零值 |

#### 3.2 推荐方案：B — 新增 `MakeToNodeExtMETH`

**理由**：
1. `MakeToNodeMETH` 当前用于"有源码坐标"的本地方法（如有调用应传 `FilePath`），语义上不应与外部方法混用
2. 外部方法是一个明确的独立场景（`Source=SourceExt`），与 `MakeToNodeMODULE`、`MakeToNodeGRPC` 的设计哲学一致
3. 新增函数遵循现有命名模式（`MakeToNode<Category>`），保持一致性

#### 3.3 函数签名设计

```go
// MakeToNodeExtMETH 创建外部/标准库方法调用的已解析 ToNode。
// 与 MakeToNodeMETH 不同：本函数无需源码坐标（FilePath/StartLine），
// 通过 Source+Language+PkgName+Method 唯一定位外部符号。
//
// 参数：
//   - source: 来源标识，如 SourceExt（第三方包）或 SourceStd（标准库）
//   - language: 语言标识，如 LanguageGo、LanguageJava
//   - pkg: 包路径（如 "fmt"、"os"）
//   - typeName: 接收者类型名（如 "File"），非方法调用传 ""
//   - method: 方法名（如 "Println"、"Write"）
//
// 返回值：
//   - IsResolved=true, Source=source 的 KindMethod/KindFunction ToNode
func MakeToNodeExtMETH(source, language, pkg, typeName, method string) ToNode {
    kind := KindMethod
    if typeName == "" {
        kind = KindFunction
    }
    return ToNode{
        NodeKind:  kind,
        TypeName:  typeName,
        Method:    method,
        PkgName:   pkg,
        Language:  language,
        Source:    source,
        IsResolved: true,
    }
}
```

#### 3.4 调用方迁移示例

```go
// before (golang/call_edges.go:66)
toNode := basetypes.MakeToNodeMETH("", "", c.method, importPath)
toNode.Name = c.method

// after
toNode := basetypes.MakeToNodeExtMETH(
    basetypes.SourceExt,
    basetypes.LanguageGo,
    importPath,   // pkg
    "",           // typeName (无接收者信息)
    c.method,     // method
)
```

#### 3.5 isComplete() 验证

新增函数产出的 `ToNode` 进入 `isComplete()`：

- `Source = SourceExt` → 命中第 104 行快捷路径
- 检查 `Name != "" && PkgName != "" && Language != ""`
- 对于方法（`typeName != ""`）：需确保 `Method` 不为空；`Name` 由设计上可为空（方法场景用 `Method` 标识）

**注意**：`isComplete()` 的 `SourceExt` 路径检查的是 `Name` 而非 `Method`。需确认当 `Name==""` 但 `Method!=""` 时能否通过。如果不能，需在该快捷路径中补充 `Method` 的检查：

```go
// 建议调整：SourceExt 快捷路径
if t.Source == SourceExt {
    baseOk := t.PkgName != "" && t.Language != ""
    if t.NodeKind == KindMethod {
        return baseOk && t.Method != ""
    }
    return baseOk && t.Name != ""
}
```

#### 3.6 实施步骤

1. **新增 `MakeToNodeExtMETH` 函数** → `tonode_id_make.go`
2. **编写 `MakeToNodeExtMETH` 单元测试** → `tonode_id_make_test.go`
3. **迁移 8 个调用方** → 分 Go / Java / Python 三批处理
4. **验证 `isComplete()` 对 `SourceExt+KindMethod` 的判定** → 补充调整或确认无需调整
5. **更新受影响的测试断言** → `UNRS::` → `NODE::`

---

---

## 方案 B：提取器不预解析外部节点（IsResolved 语义修正）

**提出日期**：2026-07-16
**状态**：待实施

---

### 一、核心原则

1. **解析器阶段 `IsResolved: true` 表示"已链接到具体定义节点"**——即目标 ID 可通过 `graph.GetNode(id)` 获取到节点对象。
2. **提取器只知道当前文件内定义的节点**。对于接收者在 imports map 中的调用（如 `pkgutils.Execute`），提取器无法确定该包是否已被索引、目标方法是否存在。
3. **因此，提取器不应为"接收者在 imports 中"的调用设置 `IsResolved: true`**。这类调用应交给 resolver 做包级匹配。

### 二、当前问题

提取器对导入包调用的处理：

```go
// 当前代码（以 Go 为例）
if importPath, ok := imports[c.receiver]; ok {
    return ToNode{
        KindMethod, Method: c.method,
        PkgName: importPath,
        Source: SourceExt, IsResolved: true,  // ← 问题：标记为已解析
    }
}
```

**后果**：

| 场景 | 当前编码 | 问题 |
|------|----------|------|
| `fmt.Println`（未索引） | `NODE::` SourceExt | 正确（确实无源码） |
| `pkgutils.Execute`（已索引） | `NODE::` SourceExt | 错误！源码可达但编码标记为外部 |

- `fmt.Println` 和 `pkgutils.Execute` 编码完全相同，无法区分。
- Resolver 看到 `IsResolved: true` 跳过处理——已索引的方法无法链接到源码。
- 导致跨文件调用无法审计源码。

### 三、修复方案

#### 3.1 提取器改动

**去掉 `Source: SourceExt` 和 `IsResolved: true`，改为编码 `extern::` 前缀**，交给 resolver 的现有 `resolveExtern` 逻辑处理：

```go
// 改动后（Go）
if importPath, ok := imports[c.receiver]; ok {
    return ToNode{
        NodeKind: KindMethod, Method: c.method,
        PkgName: importPath,
        IsResolved: false,  // ← 交给 resolver
    }
}
```

**编码结果对比**：

| 场景 | 改动前 | 改动后 |
|------|--------|--------|
| `fmt.Println`（未索引） | `NODE::[method]::...::[PkgName:fmt]` | `UNRS::[method]::...::[PkgName:fmt]` |
| `pkgutils.Execute`（已索引） | `NODE::[method]::...::[PkgName:pkgutils]` | `UNRS::[method]::...::[PkgName:pkgutils]` |

#### 3.2 Resolver 复用

Resolver 已有 `resolveExtern` 逻辑，按名称匹配 + 按导入路径目录过滤：

```go
// resolver/resolver.go:1420 resolveExtern
candidates := r.cachedFindNodesByName(symbol)  // 按方法名找候选
for _, c := range candidates {
    dir := r.dirFor(c.FilePath)
    matches := dirMatchesImport(dir, importPath)  // 按导入路径目录匹配
    if matches {
        e.To = c.ID  // 链接到源码节点 ✓
        return
    }
}
// 未匹配 → 标记为 dep:: stub
```

**修复后行为**：

| 场景 | Resolver 行为 | 最终编码 |
|------|---------------|----------|
| `pkgutils.Execute`（同文件已索引） | 目录匹配成功 → 链接定义 | `NODE::[method]::[pkgutils.go]::[42]::...` |
| `fmt.Println`（未索引） | 匹配失败 → dep::stub | `dep::fmt::Println` |

#### 3.3 IsResolved 语义变化

| 状态 | 语义 | 谁能设置 |
|------|------|----------|
| `IsResolved: true` | **已链接到具体定义节点**，`graph.GetNode(id)` 可获取节点 | 仅当提取器确认目标在当前文件中已定义时（同文件调用） |
| `IsResolved: false` | 身份已知但未链接，需 resolver 匹配 | 跨文件调用、导入包调用 |

### 四、实施步骤

1. **统一 `extern::` / `ext::` 常量为 `basetypes.ExternalNodePrefix`**（先做，消除硬编码）
2. **提取器改动**：所有语言的导入包调用分支，去掉 `Source: SourceExt` + `IsResolved: true`，改为 `IsResolved: false`
3. **Resolver 增强**：`resolveExtern` 增加同仓库导入包的目录匹配能力
4. **编码层支持**：确保 `EncodeToNode()` 对 `PkgName` 非空但 `IsResolved=false` 的节点正确编码（保留 `PkgName` 字段）
5. **测试更新**：导入包调用的断言从 `NODE::` 更新为 `UNRS::` 或匹配后的 `NODE::`

### 五、影响范围

- **提取器**：Go / Python / Java / TypeScript / Kotlin / C# / C++ / Rust / PHP 中所有导入包调用分支
- **Resolver**：`resolveExtern` + 新增同仓库包匹配
- **测试**：所有断言导入包调用编码为 `NODE::` 的用例

### 六、风险

- 导入包调用数量较大，resolver 匹配开销略有增加（但有缓存）
- 测试用例需要批量更新
- 外部包（未索引）的调用编码从 `NODE::` 变为 `UNRS::` 或 `dep::`，下游查询需适配

---

*文档持续维护中。每次决策或发现将追加为新条目。*

---

## 迁移记录 #002：Phase 1 ToNode.Source → Edge.Source（Java/Python/其他分组）

**发现日期**：2026-07-17
**状态**：进行中
**影响模块**：`parser/languages/java/*`、`parser/languages/python/*`、`parser/languages/kotlin/nodes.go`、`parser/languages/cpp/generic_params.go`、`parser/langmeta/builtin/builtin.go`、`parser/languages/csharp/imports.go`

### 决策记录

1. 按迁移要求，凡是当前文件内能拿到 `Edge` 对象的场景，统一把 `Source` 从 `ToNode` 挪到 `Edge.Source`。
2. 对仅用于 `ToNodeID()` 或返回 `ToNode` 的场景（如 `parser/langmeta/builtin/builtin.go`），仅删除 `ToNode` 上的 `Source`，不额外引入无意义的边对象。
3. `parser/languages/csharp/imports.go` 中的 `buildCSharpImportToNode` 只负责构造 `ToNode`，真正创建 `EdgeImports` 的逻辑在清单外文件 `parser/languages/csharp/nodes.go`。因此本次仅移除 helper 中的 `ToNode.Source`，并记录该文件需由对应 owner 补上 `edge.Source = basetypes.SourceImport`。
4. `parser/langmeta/builtin/builtin.go` 删除 `SourceStd` 后，会影响清单外测试 `parser/langmeta/builtin/builtin_test.go` 对 `tn.Source` / ID 片段的断言，需要对应 owner 同步调整。
