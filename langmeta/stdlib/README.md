# parser/langmeta/stdlib

维护标准库的精确符号、参数与返回类型、版本／平台条件和有限内容模型。名称、包和接收者共同确定 API 身份；项目运行环境只提供适用性线索，不用于排除审计目标。

同名重载使用 `overloads` 列出独立的 `arity`、`param_types`、`return_types`、`availability` 和 `content_model`。组级只允许身份字段；拒绝空组、重复输入签名和混用行为字段。内置与外部 API 目录暂不接受这种语法，避免消费者静默丢失签名。

消费者通过 `MatchFunction`／`MatchMethod` 按实际调用事实选择签名。参数数量范围的包络只用于描述，不能填补不存在的重载。无法唯一选择时，只保留所有兼容签名共同的类型和模型；未知转换和可变参数装箱不代表完成语言级重载决议。

内容模型描述可能的数据依赖，不能证明输入安全。接收者的部分写入保留旧内容；`filepath.Clean`／`Join` 和 `os.path.join` 不构成目录约束或净化。Python 路径拼接的返回类型取决于字符串、字节和 PathLike 输入，未证明输入类型时不声明固定的 `str`。

新增条目应来自实际未解析边界和官方签名，并提供参数边界、原生解析、Memory／SQLite 重开和内容传播回归。修改目录需更新 `CatalogVersion`；完整声明参与 fingerprint，旧索引必须重建。

Python 实参类型仅用字面量的 `builtins.*` 身份筛选目录签名；源码注解不证明运行时类型。固定列表／元组展开与普通实参共用有序槽位；未知长度、嵌套展开和命名参数保留未知。Java／Go 的可变参数装箱仍不作未经证明的类型排除。

Commons CLI `TypeHandlerTest.java` 的实际 `Paths.get` 调用驱动补充 Java String 可变参数与 URI 两种签名及输入到返回内容模型，依据 [Java SE 8 Paths](https://docs.oracle.com/javase/8/docs/api/java/nio/file/Paths.html)。`Runtime.getRuntime` 按 [官方方法声明](https://docs.oracle.com/javase/8/docs/api/java/lang/Runtime.html#getRuntime--) 归属 Runtime 类，零参数返回 Runtime；它不是无所属类的自由函数，也不声明内容转换、净化或新分配对象。

