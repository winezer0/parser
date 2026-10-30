# `parser` 包说明及使用

## 概述

Java、C#、Rust、PHP、C、C++ 已完成词法 producer、消费者、resolver、双存储及四 module 完整工作区验收，历史证据见[六语言实施方案](../codeindex/TODO/[已实施]Java及其余五语言词法绑定实施方案.md)和[C++ 验收记录](../codeindex/TODO/[已实施]Cpp词法绑定实施记录.md)。真实项目首批泛型 throws 修复见[首批评估记录](../codeindex/TODO/[已实施]六语言真实项目评估首批记录.md)。后续 [C# 评估](../codeindex/TODO/[已实施]CSharp真实项目词法绑定评估记录.md)修复接口继承、构造函数调用归属及恢复语法的参数计数；[Rust 评估](../codeindex/TODO/[已实施]Rust真实项目词法绑定评估记录.md)修复 turbofish 泛型调用遗漏。当前 lexical wire 8、parser contract 51、Java extractor 34、C# extractor 38、Rust extractor 44、PHP extractor 37、C extractor 6、C++ extractor 26、resolver rule 50，旧索引需重建；各批次最终验收状态以关联记录为准。

Go、Python、JavaScript、TypeScript、Kotlin 已接入统一文件词法事实及查询。Kotlin 扩大回归问题已修复，相关证据见[Kotlin 验收记录](../codeindex/TODO/[已实施]Kotlin词法绑定验收记录.md)和[修复记录](../codeindex/TODO/[已实施]Kotlin扩大回归修复验收记录.md)。缺乏类型、导入、宏或依赖证据的复杂派发保留 unknown，词法占用不替代可调用性和重载判断。

`parser` 是**多语言代码解析与语义图提取引擎**，基于 Tree-sitter 语法分析器，当前提供 12 种内置语义提取器，将源代码解析为由**节点（Node）
** 和**边（Edge）** 构成的语义代码图。

节点代表代码符号（函数、类型、变量、文件等），边代表符号间的关系（调用、导入、继承等）。

---

## 包结构

```
parser/
├── basetypes/       核心数据类型（Node, Edge, NodeEmitter, HandlerCtx）
│                    纯 Go，零 CGO 依赖
├── pipeline/        提取流水线（NodeHandler 接口 + ExtractPipeline 调度器）
│                    CGO 相关，承接 basetypes 中与 tree-sitter 交互的部分
├── tsmgr/           提取器注册中心（Registry）
├── prequery/        Tree-sitter 查询引擎（预编译查询、对象池）
├── tsitter/         Tree-sitter C 绑定适配层 + 30+ 语言语法包
├── langmeta/      语言知识工具包（声明/内置/标准库/文件检测）
│   ├── decl/          声明行检测
│   ├── builtin/       内置符号表
│   ├── stdlib/        标准库路径检测
│   └── detect/        文件级语言检测（含 DetectFile 统一入口）
├── config/          YAML 配置类型
├── languages/       11 种手写语言提取器（每语言独立子包）
│   ├── golang/      Go 语言
│   ├── python/      Python
│   ├── java/        Java
│   ├── typescript/  TypeScript
│   ├── javascript/  JavaScript
│   ├── php/         PHP
│   ├── rust/        Rust
│   ├── kotlin/      Kotlin
│   ├── csharp/      C#
│   ├── cpp/         C++
│   ├── c_lang/      C
│   └── langutils/   跨语言通用工具函数
├── crashpool/       崩溃隔离子进程池
├── sql/             SQL 语句解析工具
├── cpptypes/        C++ 类型标准化
└── go-pointer/      CGo 指针分片（替代 go-pointer 全局锁）
```

---

## 架构设计：三层架构

```
┌──────────────────────────────────────────────────────────────────────┐
│  Layer 1: basetypes.Extractor（纯 Go 接口，零 CGO）                  │
│                                                                      │
│  type Extractor interface {                                          │
│      Language() string                                               │
│      Extensions() []string                                           │
│      Extract(filePath, src) → ExtractionResult                       │
│  }                                                                   │
│                                                                      │
│  外部调用方（tsmgr、crashpool）只通过此接口交互，不感知底层实现         │
└──────────────────────────────────────────────────────────────────────┘
                           ▲
                           │ implements
               ┌───────────┴───────────┐
               ▼                       ▼
┌────────────────────────┴────────────────────────┐
│  Layer 2: pipeline（CGO 层）                     │
│                                                  │
│  NodeHandler 核心接口（语言必须实现）：            │
│  ├── Language() / Extensions() / Grammar()       │
│  └── ExtractNodes()  ← P0 节点提取               │
│                                                  │
│  可选接口（P2 后处理，按需实现，自动调度）：        │
│  ├── GrammarRouter        多语法路由              │
│  ├── ContractProcessor    外部入口和契约事实      │
│  ├── StructuralProcessor  结构事实                │
│  ├── CallProcessor        调用边                  │
│  ├── BaseValueFlowProcessor 基础值流              │
│  ├── FullValueFlowProcessor 完整值流（默认关闭）   │
│  ├── ClosureProcessor     闭包捕获                │
│  ├── SQLProcessor         SQL 检测                │
│  ├── PubSubProcessor      消息队列                │
│  ├── ObservabilityProcessor 监控遥测              │
│  ├── RouteProcessor       路由注册                │
│  ├── WebSocketProcessor   WebSocket 升级          │
│  ├── ConfigProcessor      配置键引用              │
│  ├── FlagProcessor        功能标志                │
│  └── FrameworkProcessor   其他框架语义            │
│                                                  │
│  ExtractPipeline（桥接层，自身实现 Extractor）：    │
│  Run(): Parse → ExtractNodes → P2 后处理 → 结果   │
└──────────────────────────────────────────────────┘
```

### 设计原则

**接口只定义方法名和 I/O 格式，不定义调用流程。** Pipeline
提供基础设施（语法解析、NodeEmitter、HandlerCtx），语言自己控制提取流程（EachMatch / walkNode / 多遍查询均可）。

所有处理器接口签名统一为 `(src []byte, em *NodeEmitter, ctx *HandlerCtx)`，保持跨语言一致性。语言按需实现，Pipeline
通过类型断言自动检测调度，未实现的接口自动跳过。`FullValueFlow` 默认关闭，可通过 `ExtractOptions` 按文件或候选函数开启。

---

## 各子包详细说明

### 1. `basetypes` — 核心数据类型（纯 Go，零 CGO）

定义语义代码图的基础数据结构，几乎所有其他子包都依赖它。**不依赖任何 CGO 包**，可在 `CGO_ENABLED=0` 环境下编译。

**核心类型：**

| 类型                 | 说明                                                                                                         |
|--------------------|------------------------------------------------------------------------------------------------------------|
| `Node`             | 图节点，代表一个代码符号。字段：`ID`, `Kind`, `Name`, `QualName`, `FilePath`, `StartLine`, `EndLine`, `Language`, `Meta` 等 |
| `Edge`             | 图边，代表两个节点间的关系。字段：`From`, `To`, `Kind`, `FilePath`, `Line`, `Confidence`, `Origin` 等                        |
| `NodeEmitter`      | 节点/边发射器，封装了去重、ID 构建等逻辑                                                                                     |
| `HandlerCtx`       | 处理器上下文，聚合 TypeEnv/Imports/Seen + 语言扩展数据                                                                    |
| `NodeKind`         | 节点类型枚举（~40+），如 `KindFile`, `KindFunction`, `KindMethod`, `KindType`, `KindInterface` 等                     |
| `EdgeKind`         | 边类型枚举，如 `EdgeCalls`, `EdgeDependsOnModule`, `EdgeExtends`, `EdgeImplements` 等                                |
| `ParseTreeHandle`  | 语法解析树句柄接口（具体实现由 `pipeline` 包提供）                                                                            |
| `EdgeOrigin`       | 6 级置信度来源                                                                                                   |
| `ToNode`           | 统一的边目标构造器（resolved + unresolved）                                                                           |
| `ExtractionResult` | 提取结果：`Nodes`, `Edges`, `Tree`                                                                              |

**关键辅助函数：**

- `GetTyped[T](ctx, key)` — 类型安全地从 HandlerCtx 获取语言扩展数据
- `NodeEmitter.Edge(EdgeSpec{...})` — 创建边并统一应用目标解析状态、元数据和上下文
- `BuildNodeID(filePath, line, col, kind, name)` — 构建节点 ID

---

### 2. `pipeline` — 提取流水线（CGO 相关）

承接口 basetypes 中与 tree-sitter 交互的部分，提供 `NodeHandler` 接口和 `ExtractPipeline` 调度器。

**核心类型：**

| 类型                | 说明                                                                             |
|-------------------|--------------------------------------------------------------------------------|
| `NodeHandler`     | 语言提取器必须实现的接口，定义 `Language()` / `Extensions()` / `Grammar()` / `ExtractNodes()` |
| `ExtractPipeline` | 提取流水线，自身实现 `basetypes.Extractor`，可直接注册到 `tsmgr`                                |
| `ParseTree`       | 引用计数的 tree-sitter 解析树包装器，实现 `basetypes.ParseTreeHandle`                        |

**使用方式：**

```go
// 语言包中创建一个工厂函数（以 Go 为例）
func NewGoExtractor() *pipeline.ExtractPipeline {
    return pipeline.NewExtractPipeline(NewGoHandler())
}
```

---

### 3. `tsmgr` — 提取器注册中心

管理所有语言提取器的注册和发现。

**核心类型：**

| 类型              | 说明                                     |
|-----------------|----------------------------------------|
| `Registry`      | 注册表，按语言名/扩展名/文件名映射到 Extractor          |
| `RegisterAll()` | 注册全部内置语言提取器（通过 build tag 控制 full/slim） |

**核心函数：**

| 函数                                                  | 说明            |
|-----------------------------------------------------|---------------|
| `NewRegistry()`                                     | 创建空注册表        |
| `Registry.Register(e)`                              | 注册提取器，冲突时返回错误 |
| `Registry.Replace(e)`                               | 显式替换同语言提取器并返回错误 |
| `Registry.GetByLanguage(lang)`                      | 按语言名查找        |
| `Registry.GetByExtension(ext)`                      | 按文件扩展名查找      |
| `Registry.DetectLanguage(filePath)`                 | 纯文件名检测        |
| `Registry.DetectLanguageContent(filePath, content)` | 内容感知检测        |
| `Registry.RegisterAll()`                            | 注册所有内置语言，返回错误 |

**使用示例：**

```go
reg := tsmgr.NewRegistry()
if err := reg.RegisterAll(); err != nil {
	panic(err)
}
ext, _ := reg.GetByLanguage("go")
result, _ := ext.Extract("main.go", src)
```

---

### 4. `prequery` — Tree-sitter 查询引擎

高性能、池化的 Tree-sitter S-expression 查询执行层。

**核心类型：**

| 类型              | 说明                                  |
|-----------------|-------------------------------------|
| `PreparedQuery` | 预编译查询，线程安全                          |
| `QueryResult`   | `Captures map[string]*CapturedNode` |

**核心函数：**

| 函数                                 | 说明                              |
|------------------------------------|---------------------------------|
| `MustPreparedQuery(pattern, lang)` | 编译查询（panic on error）            |
| `EachMatch(pq, node, src, fn)`     | **高性能流式迭代** — 通过对象池复用内存         |
| `ParseFile(src, lang)`             | 解析源码字节（5 秒超时），返回 `*sitter.Tree` |

---

### 5. `tsitter` — Tree-sitter 适配层

兼容层，封装官方 `go-tree-sitter` 库。

**核心类型：**

- `Parser` — 支持 `ParseCtx(ctx, old, src)` 上下文感知解析
- `Node` — 带缓存的 `Type()` 查找（零 CGO 开销）
- `Query` / `QueryCursor` — 预缓存捕获名的查询

**子包 `tsitter/<lang>/`：** 30+ 语言包，每个导出 `GetLanguage() *Language`。

---

### 6. `languages` — 手写语言提取器

11 种语言的深度语义分析提取器，每语言独立子包。每个语言包包含：

| 文件                  | 职责                                                      |
|---------------------|---------------------------------------------------------|
| `handler.go`        | `NodeHandler` 实现 + 可选阶段接口                            |
| `extractor.go`      | 工厂函数 `NewXxxExtractor()`，返回 `*pipeline.ExtractPipeline` |
| `nodes.go`          | 节点生成逻辑（Function, Class, Method, Type 等）                 |
| `edges.go`          | 边生成逻辑（Calls, Imports, Extends 等）                        |
| `closures.go`       | 闭包捕获                                                    |
| `queries.go`        | tree-sitter 查询定义                                        |
| `helpers.go`        | 辅助函数                                                    |
| `imports.go`        | 导入解析                                                    |
| `function_shape.go` | 函数签名结构化                                                 |
| 框架文件                | `gin.go`, `laravel.go`, `flask.go` 等                    |

---

### 7. `crashpool` — 崩溃隔离子进程池

在隔离子进程中运行 Tree-sitter 解析，防止 C 语法库的 segfault/OOM 崩溃主进程。

---

### 9. `langmeta/detect` — 文件级语言检测

> 已迁移至 `langmeta/detect` 包，参见 `langmeta/README.md`。

综合文件路径与内容判断编程语言：完整文件名 → 复合后缀 → 静态映射 → shebang → 歧义后缀内容探测。

| 函数 | 说明 |
|------|------|
| `DetectFile(filePath, content)` | 统一高层入口 |
| `DetectShebang(content)` | 解析 `#!` shebang 行 |
| `DetectAmbiguousExt(ext, content)` | 内容探测模糊扩展名 |

---

## 外部项目如何使用 parser 包

### 方式一：通过 Registry 解析单文件（推荐）

```go
package main

import (
	"fmt"
	"os"

	"github.com/winezer0/parser/tsmgr"
)

func main() {
	// 1. 创建注册表并注册所有语言
	reg := tsmgr.NewRegistry()
	if err := reg.RegisterAll(); err != nil {
		panic(err)
	}

	// 2. 读取源文件
	src, _ := os.ReadFile("example.go")

	// 3. 检测语言
	lang, ok := reg.DetectLanguageContent("example.go", src)
	if !ok {
		fmt.Println("cannot detect language")
		return
	}

	// 4. 获取提取器并解析
	ext, _ := reg.GetByLanguage(lang)
	result, err := ext.Extract("example.go", src)
	if err != nil {
		fmt.Printf("extract failed: %v\n", err)
		return
	}

	// 5. 使用结果
	for _, node := range result.Nodes {
		fmt.Printf("node: %s (%s) @ %s:%d\n", node.Name, node.Kind, node.FilePath, node.StartLine)
	}
	for _, edge := range result.Edges {
		fmt.Printf("edge: %s -> %s (%s)\n", edge.From, edge.To, edge.Kind)
	}
}
```

### 方式二：使用崩溃隔离池（大规模索引）

```go
package main

import (
	"github.com/winezer0/parser/crashpool"
	"github.com/winezer0/parser/tsmgr"
)

func main() {
	reg := tsmgr.NewRegistry()
	if err := reg.RegisterAll(); err != nil {
		panic(err)
	}

	pool, _ := crashpool.NewPool(crashpool.Config{
		Workers: 4, RequestTimeout: 30,
	})
	defer pool.Close()

	result := pool.Submit("src/main.go", "go", sourceCode)
	if result.Bad() {
		return
	}
	// 使用 result.Nodes 和 result.Edges
}
```

### 方式三：直接使用 Tree-sitter 查询

```go
package main

import (
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

func main() {
	src := []byte(`package main\nfunc hello() string { return "world" }`)
	tree, _ := prequery.ParseFile(src, golang.GetLanguage())
	defer tree.Close()

	pq := prequery.MustPreparedQuery(
		`(function_declaration name: (identifier) @name)`, golang.GetLanguage())

	prequery.EachMatch(pq, tree.RootNode(), src, func(m prequery.QueryResult) {
		if name := m.Captures["name"]; name != nil {
			println("function:", name.Text)
		}
	})
}
```

---

## 契约与类型提取

除了基础的节点/边提取，parser 还通过 P2 接口和 `basetypes` 工具函数提供以下高级能力：

### 路由规范化 + 契约 ID 构建

`basetypes` 提供了统一的路径规范化和契约 ID 构建函数：

```go
// NormalizeRoutePath 将各种框架的路径参数统一为 {p1}, {p2}... 形式
canonical, paramNames := basetypes.NormalizeRoutePath("/users/:id")
// canonical = "/users/{p1}", paramNames = ["id"]

// BuildContractID 构建契约规范化 ID
cid := basetypes.BuildContractID("http", "GET", "/api/users/{p1}")
// cid = "http::GET::/api/users/{p1}"
```

各语言 RouteProcessor 产出的事件节点 Meta 中包含：
- `contract_id` — 规范化契约标识
- `path_params` — 原始参数名列表
- `path` — 规范化路径

### P2 接口覆盖矩阵

| 接口 \ 语言 | Go | TS | Python | Java | Rust | C# |
|------------|----|----|--------|------|------|-----|
| RouteProcessor（路由规范化） | ✅ Gin | ✅ Express/NestJS | ✅ Flask/FastAPI/Django | ✅ Spring | ✅ Axum/Actix | ✅ ASP.NET |
| StructuralProcessor（结构事实） | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| BaseValueFlowProcessor（基础值流） | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| FullValueFlowProcessor（完整值流，显式开启） | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 语义分类（Edge Meta） | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |

语义分类标签通过数据流边 `EdgeArgOf.Meta` 传递：

```
semantic_category = "query_get" | "response_encode" | "request_binding" | "status_write" | ...
helper           = "request.args.get" | "c.JSON" | "WriteJSON" | ...
query_key        = "name"（form/query/header 参数名）
```

---

## 构建选项

```bash
# 完整模式
go build ./...

# 精简模式（~30 常用语言）
go build -tags slim ./...
```

---

## 依赖关系图

```
外部调用者 (indexer, resolver, testdata-parser, ...)
        │
        ▼
  ┌─ tsmgr.Registry (提取器注册中心)
  │      │
  │      ▼
  │   per-language sub-package (golang/, python/, java/, ...)
  │   │  └─ extractor.go → pipeline.NewExtractPipeline(NewXxxHandler())
  │   │  └─ handler.go → pipeline.NodeHandler 接口实现
  │   │  └─ nodes.go, edges.go, queries.go, imports.go, ...
  │   │  └─ framework_*.go (gin, laravel, flask, ...)
  │   │
  ├── pipeline (ExtractPipeline, NodeHandler, ParseTree)  ← CGO
  ├── basetypes (Node, Edge, NodeEmitter, HandlerCtx)      ← 纯 Go，零 CGO
├── crashpool (崩溃隔离子进程)
├── langmeta (语言元数据：decl/builtin/stdlib/detect)
└── langutils (跨语言工具)

依赖方向：
  pipeline → basetypes (单向)
  languages/* → pipeline → tsitter → CGO
  tsmgr → languages/* → (间接 CGO)
  basetypes → 仅 stdlib（可 CGO_ENABLED=0 编译）
```

---

## Pipeline 调度流程

```
ExtractPipeline.Run(filePath, src):
  1. Parse (语法解析，支持 GrammarRouter 多语法路由)
  2. 创建文件节点 + NodeEmitter + HandlerCtx
  3. handler.ExtractNodes()         // P0 — 语言控制流程
  4. if(ContractProcessor)          // P2 外部入口和契约事实
  5. if(StructuralProcessor)        // P2 结构事实
  6. if(CallProcessor)              // P2 调用边
  7. if(ClosureProcessor)            // P2 闭包
  8. if(BaseValueFlowProcessor)     // P2 基础值流
  9. if(FullValueFlowProcessor)     // P2 完整值流，默认关闭
  10. if(SQL/PubSub/Observability)   // P2 专项语义
  12. if(Route/WebSocket/Config/Flag) // P2 专项语义
  13. if(FrameworkProcessor)         // P2 框架语义
  14. Finalize and return Nodes + Edges
```

## 设计模式

1. **Pipeline + 多接口分阶段**：P0（节点提取）→ P2 后处理（按能力选择性运行）
2. **按需实现**：语言只实现自己需要的接口子集，未实现的自动跳过
3. **语言控制提取流程**：EachMatch / walkNode / 多遍查询均可
4. **Build tag 编译**：当前 slim/full 都注册 12 种语义提取器；full 仅保留扩展点，不额外承诺 grammar 的语义提取能力
5. **崩溃隔离**：子进程运行 Tree-sitter，崩溃文件自动隔离
6. **对象池化**：解析器、游标、查询缓冲区复用
# Parser

Parser package documentation and implementation live in this module.

## Specification checks

Run the parser compliance checks from the module root:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\check_spec.ps1 -SkipSize
```

Omit `-SkipSize` after the file and package restructuring is complete.
