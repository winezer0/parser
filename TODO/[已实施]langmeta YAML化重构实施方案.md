# langmeta YAML 化重构实施方案

## 1. 目标

将 `parser/langmeta` 中的声明式语言元数据从 Go 源码迁移到按数据源组织的 YAML 文件中。符号目录按语言拆分；语言检测、声明识别和项目配置由于单语言文件过短，按包合并为单个 `data.yaml`。Go 代码只负责加载、校验、归一化、索引和匹配，不保留旧 Go 数据回退，也不保留 `_x_builtin_`、`_x_stdlib_` 兼容转换。

本方案覆盖：

- `builtin`：语言内建函数、类型、常量和内建方法。
- `stdlib`：标准库包路径以及标准库 API 元数据。
- `thirdparty`：常用第三方包分类。
- `externalapi`：独立的第三方 API 精确目录。
- `detect`、`declare`、`projectconfig` 中的静态语言元数据。

匹配算法、语言专用路径归一化和内容探测逻辑仍保留在 Go 代码中。

## 2. 文件布局

每个数据源、每种语言使用独立文件，文件名是语言标识的唯一来源：

```text
parser/langmeta/
├── builtin/
│   ├── builtin.go
│   ├── loader.go
│   └── data_<language>.yaml
├── stdlib/
│   ├── stdlib.go
│   ├── loader.go
│   └── data_<language>.yaml
├── thirdparty/
│   ├── package.go
│   ├── loader.go
│   └── data_<language>.yaml
├── externalapi/
│   ├── catalog.go
│   ├── loader.go
│   └── data_<language>.yaml
└── internal/
    ├── matcher/
    ├── metaconfig/
    └── catalog/
```

不再保留 `data_*.go`、`symbols_*.go`、`stdlib_data.go` 或迁移兼容文件。

## 3. YAML 通用约定

### 3.1 基本规则

- 使用 `schema_version: 1`。
- 使用 `snake_case` 字段名。
- 文件名推导语言，不在每条记录中重复保存 `language`。
- 包路径字段统一使用 `package`。
- 匹配字段统一使用 `pattern` 和 `match`。
- 匹配模式只允许 `exact`、`prefix`、`root`。
- 同一文件中的包、符号按稳定顺序排列。
- 不保留空数组和无效占位配置。
- 配置解析使用严格字段校验，未知字段直接报错。

### 3.2 builtin

```yaml
schema_version: 1

symbols:
  - name: len
    kind: function
  - name: int
    kind: type
  - name: nil
    kind: constant
  - receiver: "*"
    name: append
    kind: method
```

通过 `receiver` 表达方法适用范围，不再使用 `*.method` 字符串通配格式。`kind` 只允许 `function`、`method`、`type` 和 `constant`。

### 3.3 stdlib

```yaml
schema_version: 1
# normalization 可省略；省略时默认为 identity

package_rules:
  - pattern: fmt
    match: exact
  - pattern: net
    match: prefix

symbols:
  - package: os
    name: Open
    kind: function
    arity:
      min: 1
      max: 1
  - package: database/sql
    name: Open
    kind: factory
    return_type: DB
  - package: os/exec
    receiver: Cmd
    name: Run
    kind: method
```

`builtin`、`stdlib` 和 `externalapi` 统一使用 `symbols` 列表；函数、工厂和方法通过 `kind` 区分，公共字段只定义一次。

### 3.4 thirdparty

`thirdparty` 只负责常用第三方包分类，配置中只保留 `package_rules`。

```yaml
schema_version: 1

package_rules:
  - pattern: github.com/gin-gonic/gin
    match: prefix
  - pattern: gorm.io/gorm
    match: prefix
```

### 3.5 externalapi

沿用标准库 API 的声明结构，使用独立 Go 包、配置文件、版本号和 fingerprint：

```yaml
schema_version: 1

symbols:
  - package: requests
    name: get
    kind: function
  - package: gorm.io/gorm
    receiver: DB
    name: Raw
    kind: method
```

API 命中不会自动设置 `SystemLayerCommon`，系统层级仍由 `thirdparty` 的包规则决定。

## 4. 统一匹配机制

新增 `parser/langmeta/internal/matcher`，统一实现：

```go
type Mode uint8

const (
    MatchExact Mode = iota
    MatchPrefix
    MatchRoot
)
```

统一处理：

- 精确匹配。
- 带命名空间边界的前缀匹配。
- 根包匹配。
- `/`、`.`、`:`、`\\` 分隔符。
- 包路径 trim 和语言专用归一化。

`thirdparty` 和 `stdlib` 不再各自实现 `HasPrefix`、根包提取和分隔符判断。

语言特殊行为只作为归一化策略：

- `identity`：保持完整包路径。
- `top_level`：取 Python 顶层模块。
- `rust_root`：取 Rust 根 crate。
- `node_core`：去除 `node:` 并取 Node.js 核心模块名。

系统层级优先级固定为：

```text
builtin → stdlib → thirdparty common-package → none
```

其中 builtin 是符号级判断，stdlib 和 thirdparty 是包级判断；externalapi 是独立的 API 精确目录。

## 5. YAML 加载机制

各数据包使用 `go:embed` 嵌入本包的 YAML：

```go
//go:embed data_*.yaml
// detect、declare、projectconfig 使用：//go:embed data.yaml
var dataFiles embed.FS
```

加载过程：

1. 枚举并排序 YAML 文件。
2. 从文件名解析语言。
3. 使用 `yaml.Decoder.KnownFields(true)` 严格解析。
4. 只接受 `schema_version == 1`。
5. 校验空字段、未知语言、非法匹配模式和重复项。
6. 完成语言归一化和索引构建。
7. 生成基于规范化数据的 fingerprint。
8. 加载完成后只读，运行时不允许修改。

解析失败属于内置配置错误，必须带文件名和字段信息快速失败，不进行旧格式回退。

## 6. 注册与索引

数据文件只提供配置，不再手工维护跨语言 append 列表。每个 YAML 文件由对应 loader 注册一次。

内部注册阶段完成：

- 按语言建立索引。
- exact/root 规则建立快速索引。
- prefix 规则使用统一边界匹配。
- API 按语言、包、符号、receiver 建立索引。
- 检测重复 symbol 和冲突规则。
- 生成确定性的 catalog fingerprint。

`stdlib`、`thirdparty` 和 `externalapi` 共享 `internal/catalog` 的严格 YAML 解码、语言文件名校验与 `metaconfig` 的 schema/重复项校验；其中 `stdlib` 使用一次解码同时取得 package rules 与 symbols，`thirdparty` 使用 `LoadPackageRules`，`externalapi` 使用 callable 分组。三个包仍保留各自公共 API、索引和业务边界。`thirdparty` 独立提供 package rules fingerprint，不能与 external API fingerprint 混用。

## 7. 其他静态元数据

`detect/consts.go` 中的扩展名、文件名、shebang 和语言别名合并到 `detect/data.yaml` 的 `languages` 节点；内容探测函数仍保留 Go 实现。

`declare/decl_data.go` 中的声明前缀合并到 `declare/data.yaml` 的 `languages` 节点，公共排除关键字放在 `common` 节点；通用声明判断逻辑仍保留 Go 实现。

`projectconfig` 的静态项目配置文件列表也使用结构化 YAML 数据，避免在 Go 代码中维护混合字符串列表。

## 8. 迁移原则

迁移顺序：

1. 先建立共享 schema、loader、matcher 和校验测试。
2. 将现有 Go 数据机械迁移到 YAML。
3. 对迁移前后条目数量、查询结果和 fingerprint 做完整校验。
4. 切换所有调用方到 YAML 生成的只读索引。
5. 删除旧 Go 数据、旧注册数组和旧兼容逻辑。

迁移完成后不同时支持 Go 和 YAML 两套数据，避免数据源分叉。

## 9. 验收标准

- 所有声明式语言数据位于按数据源组织的 YAML 文件；短配置包使用单文件 `data.yaml`，符号目录继续按语言拆分。
- `parser/langmeta` 中不再存在旧 Go 数据表和迁移文件。
- `thirdparty` 与 `stdlib` 使用同一套匹配语义。
- 语言别名和包路径归一化由统一入口处理。
- 规则边界测试覆盖 exact、prefix、root、相似包名和语言特殊路径。
- YAML 未知字段、非法模式、重复项和版本错误均能被拒绝。
- parser 单元测试、workspace 全量测试和慢测试全部通过。
- README 和实现说明同步更新，并确认文档使用 UTF-8 编码。
