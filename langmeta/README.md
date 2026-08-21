# `parser/langmeta` — 语言元数据工具包

## 概述

`langmeta` 是多语言代码解析器的**语言元数据层**，提供与具体语法解析无关的语言知识服务。它为 `parser` 引擎的四个核心判断提供支撑：

1. **某行代码是不是声明？** — `decl` 包
2. **某个符号是不是语言内置？** — `builtin` 包
3. **某个导入路径是不是标准库？** — `stdlib` 包
4. **某文件是什么语言？** — `detect` 包

这四个判断独立于 Tree-sitter 语法解析，可在提取流水线的各个阶段（P0 节点识别 → P2 边解析 → 图后处理）按需调用。

---

## 包结构

```
langmeta/
├── decl/          声明行检测 + 项目配置文件识别
│   ├── decl.go        核心函数 IsTypeDeclLine
│   └── decl_data.go   跨语言声明关键字前缀表
│
├── builtin/       语言内置符号表（func / type / const / method）
│   ├── builtin.go     注册表 + 查询 API + ToNode 生成
│   ├── data_go.go     Go 内置函数、类型、常量
│   ├── data_python.go Python 内置符号
│   ├── data_javascript.go JavaScript 内置符号
│   ├── data_php.go    PHP 内置符号
│   ├── data_java.go   Java 内置符号
│   ├── data_csharp.go C# 内置符号
│   ├── data_ruby.go   Ruby 内置符号
│   └── data_swift.go  Swift 内置符号
│
├── detect/         文件级语言检测（路径 + 内容综合判断）
│   ├── detect.go       DetectFile 统一入口 + 静态映射表 + 内容探测
│   └── detect_test.go  表驱动 + 子测试
│
└── stdlib/        标准库导入路径检测
    ├── stdlib.go      核心函数 IsStdLib + 各语言专用检测
    ├── stdlib_data.go 静态前缀匹配表（14 种语言）
    ├── symbols.go     精确标准库函数、工厂和 receiver 方法查询
    └── symbols_go.go  Go 标准库 API 目录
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

每种语言一个 `data_<lang>.go` 文件，在 `init()` 时调用 `Register()` 一次性写入全局注册表。所有注册是**启动时一次性**完成，运行时只读查询，通过 `sync.RWMutex` 保证并发安全。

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
| `Lookup(lang, name string) (basetypes.NodeKind, bool)` | 查询单个符号的节点类型，支持精确名称和 `*.Method` 通配符 |
| `IsBuiltin(lang, name string) bool` | 快速判断是否为内置 |
| `MakeToNode(lang, name string) basetypes.ToNode` | 生成内置符号的 ToNode（使用 `basetypes.ToNode{...}` 直接构造） |
| `MakeToNodeID(lang, name string) string` | 生成内置符号的规范化节点 ID |
| `LookupAndMakeToNode(lang, name string) (basetypes.ToNode, bool)` | 查询 + 生成 ToNode 一步完成 |
| `GetLanguageBuiltins(lang string) map[string]basetypes.NodeKind` | 获取某语言的全部内置符号节点类型拷贝 |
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
| 其他 10 种语言 | 前缀匹配静态表（Java / Kotlin / Scala / C# / F# / C++ / PHP / Dart / TypeScript / Ruby） |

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

---

### 4. `detect` — 文件级语言检测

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
1. **零依赖**：四个子包都不依赖 Tree-sitter（无 CGO），可在 `CGO_ENABLED=0` 环境编译
2. **纯函数 + 内部注册表**：除 `builtin` 的全局注册表外，所有函数无副作用，并发安全
3. **数据驱动**：新增语言支持只需添加 `data_<lang>.go` 或在前缀表追加条目，无需修改核心逻辑
4. **独立可测试**：每个子包自带 `_test.go`，全部表驱动 + `t.Run()` 子测试
