# `parser/langmeta` — 语言元数据工具包

## 返回类型契约

所有语言的 `stdlib` 和 `externalapi` 配置统一使用 `return_types`，列表顺序对应从 0 开始的返回槽位。单返回值也使用列表；未声明表示返回类型未知。已移除 `return_type`，严格加载器会拒绝旧字段。

```yaml
# One direct result.
return_types: ['*archive/tar.Reader']

# Two direct results.
return_types: ['*os.File', error]

# One direct asynchronous result and its explicitly declared awaited result.
return_types: ['Task<HttpResponseMessage>']
awaited_return_type: HttpResponseMessage
```

`awaited_return_type` 是等待后的结果类型，与直接返回的 Task、Promise 或 Future 具有不同语义，因此保留；该字段要求显式声明且仅声明一个直接返回值。`return_package` 描述主结果（有 awaited 声明时为等待后结果）的归属包，不作用于其他返回槽位；完整类型中的显式包限定优先。

共享入口位于根 `langmeta` 包：`ReturnTypeAt` 按槽位读取完整签名；`ReceiverIdentity` 从签名派生接收者名称和包；`ReturnSignature.ReceiverAt` 统一处理槽位、包归属、await 与成功解包证据。完整签名保留指针和泛型，调用方不在 YAML 或运行时 DTO 中另存简化的主返回类型。Rust 的 `Result` 解包必须满足 `content_model.result_projection` 所需的实际成功证据；异步结果不因函数名看起来异步而自动解包。

缺少泛型实参绑定时保留类型参数，例如 Java `HttpResponse<T>.body()` 的返回类型为 `T`，不额外配置 `Object` 作为第二份返回类型事实。

## 概述

`langmeta` 是多语言代码解析器的**语言元数据层**，提供与具体语法解析无关的语言知识服务。它为 `parser` 引擎的四个核心判断提供支撑：

1. **某行代码是不是声明？** — `decl` 包
2. **某个符号是不是语言内置？** — `builtin` 包
3. **某个导入路径是不是标准库？** — `stdlib` 包
4. **某个导入路径是不是常用第三方包？** — `thirdparty` 包
5. **某个第三方 API 是否有精确元数据？** — `externalapi` 包
6. **某文件是什么语言？** — `detect` 包

这些判断独立于 Tree-sitter 语法解析，可在提取流水线的各个阶段（P0 节点识别 → P2 边解析 → 图后处理）按需调用。

---

## 包结构

```
langmeta/
├── internal/
│   ├── catalog/     共享 YAML catalog 加载与 callable 分组
│   ├── matcher/     统一 exact / prefix / root 匹配与归一化
│   └── metaconfig/  严格 schema、重复项和 arity 校验
├── decl/          声明行检测 + 项目配置文件识别
│   ├── decl.go        核心函数 IsTypeDeclLine
│   ├── loader.go      YAML 数据加载
│   └── data.yaml       公共规则与各语言声明关键字配置
│
├── builtin/       支持同名多 kind 的语言内置符号表
│   ├── builtin.go     注册表 + 查询 API + ToNode 生成
│   ├── loader.go      YAML 数据加载
│   └── data_*.yaml    按语言拆分的内置符号配置
│
├── detect/         文件级语言检测（路径 + 内容综合判断）
│   ├── detect.go       DetectFile 统一入口 + 内容探测
│   ├── loader.go       YAML 数据加载
│   └── data.yaml        各语言文件名、扩展名和解释器配置
│   └── detect_test.go  表驱动 + 子测试
│
├── stdlib/        标准库导入路径检测
    ├── stdlib.go       核心函数 IsStdLib + 各语言专用检测
    ├── loader.go       YAML 数据加载与索引构建
    ├── symbols.go      精确标准库函数、工厂、receiver 方法及全局符号查询
    └── data_*.yaml      按语言拆分的标准库配置

├── thirdparty/     常用第三方包分类
│   ├── package.go      常用包匹配 API
│   ├── loader.go       YAML 数据加载与索引构建
│   └── data_*.yaml      按语言拆分的包规则配置
│
└── externalapi/   第三方 API 精确目录
    ├── catalog.go      Function / Factory / Method 查询 API
    ├── loader.go       YAML 数据加载与索引构建
    └── data_*.yaml      按语言拆分的 API 配置
```

---

## 各子包详细说明

### 1. `decl` — 声明行检测

提供**无语言上下文**的声明行识别能力，在被调用方不知道源码语言时使用。

#### 核心函数

| 函数 | 说明 |
|------|------|
| `IsTypeDeclLine(line string) bool` | 判断单行文本是否以已知声明关键字开头 |
| `ProjectConfigFiles() []string` | 返回已知的项目根目录标记文件列表（`go.mod`、`Cargo.toml`、`package.json` 等） |

#### 判断逻辑

1. 将输入行与 `allDeclPrefixes` 做前缀匹配（覆盖 Go / Python / TS / JS / Java / C# / Rust / Swift）
2. 若前缀不匹配，回退到启发式检测：包含 `(` 但不含 `=` 或 `;`，且不以控制流关键字开头
3. 启发式会排除 `if`、`for`、`switch`、`while`、`return`、`catch` 等误报场景

#### 典型用途

- AST 解析失败时的降级节点提取
- walk 阶段快速判断是否需要为该行创建节点
- 跨语言语言的行级分类（diff / blame / codeowners 解析）

---

### 2. `builtin` — 语言内置符号表

维护每种语言的**预定义符号注册表**，用于区分「语言内置」与「用户定义 / 第三方符号」。

#### 构建方式

每种语言一个 `data_<lang>.yaml` 文件，通过 `go:embed` 在包初始化时加载。配置只负责声明数据，加载器统一校验 schema、匹配模式和重复项，再构建只读索引。

#### 符号分类

| 类型 | 说明 | 示例 |
|------|------|------|
| `BuiltinFunc` | 内置函数 | `append`, `len`, `make`, `print` |
| `BuiltinType` | 内置类型 | `bool`, `int`, `error`, `string` |
| `BuiltinConst` | 内置常量 | `nil`, `true`, `false`, `iota` |
| `BuiltinMethod` | 内置方法 | `slice.append`, `map.delete` |

#### 已支持语言（8 种）

Go、Python、JavaScript、PHP、Java、C#、Ruby、Swift

#### 核心 API

| 函数 | 说明 |
|------|------|
| `LookupUnique(lang, name string) (basetypes.NodeKind, bool)` | 仅当符号只有一种 kind 时返回节点类型 |
| `LookupKind(lang, name string, kind basetypes.NodeKind) bool` | 按语法上下文要求的节点类型精确查询同名符号 |
| `IsBuiltin(lang, name string) bool` | 快速判断是否为内置 |
| `MakeToNode(lang, name string) basetypes.ToNode` | 生成内置符号的 ToNode（使用 `basetypes.ToNode{...}` 直接构造） |
| `MakeToNodeID(lang, name string) string` | 生成内置符号的规范化节点 ID |
| `MakeToNodeWithKind(lang, name, kind)` | 使用调用方已确认的显式 kind 生成 ToNode |
| `GetLanguageBuiltins(lang string) map[string][]basetypes.NodeKind` | 获取某语言的全部内置符号及多 kind 拷贝 |
| `GetRegisteredLanguages() []string` | 获取已注册语言列表 |

#### 典型用途

- 提取器遇到标识符时判断是否跳过（内置函数不生成节点）
- 解析器调用边时区分内置调用与用户调用
- 图查询时过滤内置符号节点

---

### 3. `stdlib` — 标准库导入路径检测

回答核心问题：**某个包路径是不是该语言的标准库？**

检测策略因语言而异：

| 语言 | 检测策略 |
|------|----------|
| Go | 启发式：第一个路径段不含 `.` 即为标准库 |
| Python | 顶层模块名查静态表（`os`、`json`、`re` 等 60+ 模块） |
| JavaScript | Node.js 核心模块静态表（`fs`、`path`、`http` 等 30+ 模块） |
| Rust | 根 crate 名查静态表（`std`、`core`、`alloc` 等） |
| 其他 10 种语言 | YAML 前缀匹配表（Java / Kotlin / Scala / C# / F# / C++ / PHP / Dart / TypeScript / Ruby） |

#### 核心 API

| 函数 | 说明 |
|------|------|
| `IsStdLib(lang, pkgPath string) bool` | 判断导入路径是否属于该语言的标准库 |
| `LookupFunction(language, packagePath, name string)` | 查询精确标准库函数 |
| `LookupFactoryReturn(language, packagePath, function string)` | 查询标准库工厂返回的 receiver 类型 |
| `LookupReceiverMethod(language, packagePath, receiver, method string)` | 查询精确标准库 receiver 方法 |
| `hasDottedPrefix(importPath string, roots ...string) bool` | 判断路径是否匹配给定根前缀（点号分隔） |

#### 典型用途

- P2 导入边解析时区分「标准库导入」与「项目内 / 第三方导入」
- 依赖图构建时过滤标准库节点
- 契约分析时忽略标准库内部调用链
- resolver 物化未索引的标准库函数和 receiver 方法

标准库路径判断与 API 符号判断是两个独立层次：`IsStdLib` 只能证明包路径类别，不能单独证明具体函数或方法存在；后者必须使用精确的 `Lookup*` 查询。

标准库符号按职责分为 `Function`、`Factory` 和 `Method` 三种模型，并通过不可变索引执行精确查询。当前 Go 目录优先覆盖 `database/sql`、`net/http` 和 `os/exec` 的审计相关 API。

标准库 YAML 按语言拆分，但由 `internal/catalog.LoadLanguageCatalog` 一次严格解码，同时生成包规则和 callable 元数据，避免同一文件被重复读取和解析。`normalization` 可省略，省略时默认为 `identity`；只有 Python、Rust、Node.js 等需要特殊包路径归一化的语言显式配置对应模式。

### 4. `thirdparty` — 常用第三方包分类

该包只负责判断导入路径是否属于已登记的常用第三方包：

- `IsCommonPackage(lang, packagePath)`：判断是否属于已登记的常用第三方包；
- `data_<lang>.yaml` 保存包规则，并使用 `internal/catalog.LoadPackageRules` 的统一严格加载与匹配机制。

该判断结果用于生成 `SystemLayerCommon`，不表示包内具体 API 一定存在。

### 5. `externalapi` — 第三方 API 精确目录

该包独立维护选定第三方 API 的结构化元数据：

- `LookupFunction`、`LookupFactoryReturn`、`LookupReceiverMethod`：精确查询第三方 API；
- `data_<lang>.yaml` 只保存 `symbols`；
- API 命中是 enrichment 信息，不会因为未收录而拒绝依赖边。

它与 `stdlib` 共用 catalog 解码、callable 校验和 function/factory/method 分组逻辑，但不共用数据源或运行时索引。

---

### 6. `detect` — 文件级语言检测

综合文件路径与文件内容判断编程语言，是语言区分的高层统一入口。

#### 检测优先级

1. 完整精确文件名匹配（如 "Makefile"、"Dockerfile"）
2. 复合后缀（如 .blade.php、.html.erb）
3. 单一文件后缀静态映射（如 .go、.py）；对 .h、.m、.xml 三类歧义后缀额外做内容探测
4. 文件首行 #! 解释器行

#### 核心 API

| 函数 | 说明 |
|------|------|
| `DetectFile(filePath, content) (string, bool)` | 统一高层入口 |
| `DetectShebang(content) (string, bool)` | 解析 #! 解释器行 |
| `DetectAmbiguousExt(ext, content) (string, bool)` | 歧义后缀内容探测 |

#### 已支持语言

静态映射 22 种扩展名 + shebang 25 种解释器 + 歧义后缀内容探测（C/C++/ObjC/MATLAB/Mathematica/MyBatis/Spring）

#### 典型用途

- 提取器 Extract 流程预过滤（如 grpc/graphql/cfgscan 判断文件类型后决定处理路径）
- 无 tsmgr.Registry 引用场景的语言快速检测
- 歧义后缀文件的精确语言识别（她 bang / 内容探测兜底）

#### 使用示例

```go
// 7. 文件级语言检测
lang, ok := detect.DetectFile("main.go", src)
fmt.Println(lang, ok)  // go true

// 歧义后缀（.h）内容探测
lang, ok = detect.DetectFile("header.h", []byte("#import <Foundation/Foundation.h>"))
fmt.Println(lang, ok)  // objc true
```

---

## 设计原则
1. **零依赖**：这些子包都不依赖 Tree-sitter（无 CGO），可在 `CGO_ENABLED=0` 环境编译
2. **纯函数 + 内部注册表**：除 `builtin` 的全局注册表外，所有函数无副作用，并发安全
3. **数据驱动**：新增语言支持只需在对应的 `data.yaml` 或 `data_<lang>.yaml` 中添加配置，无需修改核心逻辑；可选字段使用统一默认值
4. **独立可测试**：每个子包自带 `_test.go`，全部表驱动 + `t.Run()` 子测试
