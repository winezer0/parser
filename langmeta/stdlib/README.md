# parser/langmeta/stdlib

维护标准库的精确符号、参数与返回类型、版本／平台条件和有限内容模型。名称、包和接收者共同确定 API 身份；项目运行环境只提供适用性线索，不用于排除审计目标。

同名重载使用 `overloads` 列出独立的 `arity`、`param_types`、`return_types`、`availability` 和 `content_model`。组级只允许身份字段；拒绝空组、重复输入签名和混用行为字段。内置与外部 API 目录暂不接受这种语法，避免消费者静默丢失签名。

消费者通过 `MatchFunction`／`MatchMethod` 按实际调用事实选择签名。参数数量范围的包络只用于描述，不能填补不存在的重载。无法唯一选择时，只保留所有兼容签名共同的类型和模型；未知转换和可变参数装箱不代表完成语言级重载决议。

内容模型描述可能的数据依赖，不能证明输入安全。接收者的部分写入保留旧内容；`filepath.Clean`／`Join` 和 `os.path.join` 不构成目录约束或净化。Python 路径拼接的返回类型取决于字符串、字节和 PathLike 输入，未证明输入类型时不声明固定的 `str`。

新增条目应来自实际未解析边界和官方签名，并提供参数边界、原生解析、Memory／SQLite 重开和内容传播回归。修改目录需更新 `CatalogVersion`；完整声明参与 fingerprint，旧索引必须重建。

