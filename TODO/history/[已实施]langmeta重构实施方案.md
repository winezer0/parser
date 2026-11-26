# langmeta 重构实施方案

## 目标

统一语言元数据的职责边界，保留现有匹配策略，并为节点和边提供统一的系统来源分类：

```go
type SystemLayer string

const (
    SystemLayerNone    SystemLayer = ""
    SystemLayerBuiltin SystemLayer = "builtin"
    SystemLayerStdlib  SystemLayer = "stdlib"
    SystemLayerCommon  SystemLayer = "common"
)
```

`SystemLayer` 表示符号来源层级，`PkgName` 保存真实包名。系统层级不再通过 `_x_builtin_`、`_x_stdlib_` 等伪包名表达。

## 模块边界

### builtin

只负责语言本身提供的全局符号：函数、类型、常量和内建方法。保留精确匹配和 `*.Method` 通配匹配。

当前注册表中属于标准库或第三方库的 API 必须迁移到对应目录，不能继续通过 builtin 语义识别。

### stdlib

负责标准库包归属和标准库 API 元数据，保留各语言已有的包匹配策略：Go 启发式、Python 顶层模块、Java/Kotlin 前缀、JS/TS `node:` 归一化、Rust crate 根名以及 C/C++ 命名空间前缀。

标准库 API 使用真实包路径，并继续支持函数、工厂函数、receiver 方法、参数范围和参数类型匹配。

Parser 主动创建标准库占位节点的名称表不属于标准库事实，迁移到 `parser/languages/langutils`。

### thirdparty

只负责常用第三方包分类。包规则只判断来源，支持精确、前缀和语言特定根包匹配，不承载 API 风险或用户自定义无用包规则。

### externalapi

独立提供选定第三方 API 的精确结构化元数据，保留 `Function`、`Factory`、`Method`、`ArgCount`、`ReturnType`、`ReceiverType` 和 `ParamTypes`。不新增 `risk` 等字段，也不与 `SystemLayer` 合并。

### declare、detect、projectconfig

继续保持独立职责：声明语法识别、文件语言检测和项目根标记文件识别。它们不参与系统来源分类。

## 统一分类入口

新增 `langmeta/system` 组合层。它不保存数据，只调用 `builtin`、`stdlib` 和 `thirdparty` 的已有查询能力；externalapi 仅供 API 精确查询方使用：

1. 无包名且命中 builtin，返回 `builtin`。
2. 包名命中标准库匹配器，返回 `stdlib`。
3. 包名命中 thirdparty 的常用包匹配器，返回 `common`。
4. 其他情况返回空层级。

分类层不得把精确匹配改写成简单 map 查找，不得削弱现有前缀、根包、通配符和参数范围匹配。

## Node/ToNode 身份

`Node` 和 `ToNode` 增加 `SystemLayer` 字段。该字段参与规范 ID 编码和解析，确保同名、同包、不同来源层级的节点不会发生身份碰撞。

示例：

```text
len             -> SystemLayer: builtin, PkgName: ""
fmt.Println     -> SystemLayer: stdlib,  PkgName: "fmt"
yaml.Marshal    -> SystemLayer: common,  PkgName: "gopkg.in/yaml.v3"
app.Service     -> SystemLayer: none,    PkgName: "app"
```

## 实施步骤

1. 在 `basetypes` 增加 `SystemLayer`，接入 Node/ToNode 和 ID 往返解析。
2. 删除 `language_intrinsic.go` 的重复函数名表，将语言内建属性归入 builtin 注册数据。
3. 清理 builtin 中非语言内建 API 的归属，补齐 stdlib 或 thirdparty 的真实包路径。
4. 将 parser-owned 名称表移至 `parser/languages/langutils`。
5. 新增 `langmeta/thirdparty`、`langmeta/externalapi` 和 `langmeta/system`。
6. Parser 创建系统节点时统一填写 `SystemLayer` 与真实 `PkgName`。
7. CodeIndex 使用 `SystemLayer + PkgName + Symbol`，移除旧伪包名及兼容转换。
8. 补充分类、匹配、ID、Parser 和 CodeIndex 回归测试。
9. 运行定向测试、完整测试和慢测试，修复回归。

## 验收标准

- 不再产生 `_x_builtin_`、`_x_stdlib_`。
- `len`、`fmt.Println`、常用第三方包分别得到正确系统层级。
- 现有标准库前缀、根包、Node 核心模块、通配符方法和参数范围行为不变。
- `externalapi` 字段和查询语义不扩展、不改变。
- Parser、CodeIndex、全量测试和慢测试通过。
