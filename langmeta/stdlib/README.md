# parser/langmeta/stdlib

维护标准库的精确符号、参数与返回类型、版本／平台条件和有限内容模型。名称、包和接收者共同确定 API 身份；项目运行环境只提供适用性线索，不用于排除审计目标。

同名重载使用 `overloads` 列出独立的 `arity`、`param_types`、`return_types`、`availability` 和 `content_model`。组级只允许身份字段；拒绝空组、重复输入签名和混用行为字段。内置与外部 API 目录暂不接受这种语法，避免消费者静默丢失签名。

消费者通过 `MatchFunction`／`MatchMethod` 按实际调用事实选择签名。参数数量范围的包络只用于描述，不能填补不存在的重载。无法唯一选择时，只保留所有兼容签名共同的类型和模型；未知转换和可变参数装箱不代表完成语言级重载决议。

内容模型描述可能的数据依赖，不能证明输入安全。接收者的部分写入保留旧内容；`filepath.Clean`／`Join` 和 `os.path.join` 不构成目录约束或净化。Python 路径拼接的返回类型取决于字符串、字节和 PathLike 输入，未证明输入类型时不声明固定的 `str`。

新增条目应来自实际未解析边界和官方签名，并提供参数边界、原生解析、Memory／SQLite 重开和内容传播回归。修改目录需更新 `CatalogVersion`；完整声明参与 fingerprint，旧索引必须重建。

Python 实参类型仅用字面量的 `builtins.*` 身份筛选目录签名；源码注解不证明运行时类型。固定列表／元组展开与普通实参共用有序槽位；未知长度展开、嵌套展开或命名参数之前的已知位置前缀仍可筛选返回类型，后续位置不猜测。内容模型仍要求精确参数数量，未知展开保留候选内容路径，不声明完整返回证明。

Java／Go 的无界可变参数签名分别按 `T[]`／`[]T` 解释末项；Go 另保存源码中的 `...` 展开事实，区分普通元素与展开切片。只按已有类型兼容契约排除已证明的冲突，未知子类型、转换和声明约定保留候选。依据 [JLS 15.12.4.2](https://docs.oracle.com/javase/specs/jls/se8/html/jls-15.html#jls-15.12.4.2)、[Go 参数展开](https://go.dev/ref/spec#Passing_arguments_to_..._parameters) 与 [filepath.Join](https://pkg.go.dev/path/filepath#Join)。

Commons CLI `TypeHandlerTest.java` 的实际 `Paths.get` 调用驱动补充 Java String 可变参数与 URI 两种签名及输入到返回内容模型，依据 [Java SE 8 Paths](https://docs.oracle.com/javase/8/docs/api/java/nio/file/Paths.html)。`Runtime.getRuntime` 按 [官方方法声明](https://docs.oracle.com/javase/8/docs/api/java/lang/Runtime.html#getRuntime--) 归属 Runtime 类，零参数返回 Runtime；它不是无所属类的自由函数，也不声明内容转换、净化或新分配对象。

同一文件第 207 行的转换链继续驱动补充 `Path.toAbsolutePath`、`Path.toUri` 和 `URI.toURL`，依据 [Path](https://docs.oracle.com/javase/8/docs/api/java/nio/file/Path.html) 与 [URI](https://docs.oracle.com/javase/8/docs/api/java/net/URI.html)。零参数、精确返回类型和接收者内容依赖分别声明；路径绝对化与 URI／URL 转换不证明目录约束、文件／网络访问、净化或 fresh 对象。

转换链末端的 [`URL.toString`](https://docs.oracle.com/javase/8/docs/api/java/net/URL.html#toString--) 为零参数、返回 `java.lang.String`。它委托可替换的协议处理器生成表示，因此只记录接收者到返回值的可能内容依赖，不声明 `complete_returns` 或 fresh 状态。

Commons CLI 原始 `TypeHandlerTest.java` 第 107、185、186 行的 File 调用驱动补充 [`File.getAbsoluteFile`、`File.toPath` 和 `File.toString`](https://docs.oracle.com/javase/8/docs/api/java/io/File.html)。三项均为零参数，分别返回 `java.io.File`、`java.nio.file.Path`、`java.lang.String`；官方声明前两项 since 为 1.2、1.7，`toString` 未给出 since，因此不猜测补填。绝对路径依赖系统与工作目录，`toPath` 使用默认文件系统且可缓存，`toString` 委托可覆写的 `getPath`。仅声明接收者到零号返回值的可能依赖，不声明 `complete_returns`、fresh、访问、目录约束或净化。对应版本／平台信息只作证据；精确签名、错误参数数、第三方／源码同名、双后端更新／删除／重开和完整原仓库调用均有回归。

Commons CLI 原始 `OptionValidatorTest.setup` 第 145–155 行驱动补充 [`StringBuilder.indexOf(String)`、`indexOf(String,int)` 和 `deleteCharAt(int)`](https://docs.oracle.com/javase/8/docs/api/java/lang/StringBuilder.html)。前两项返回 `int`，记录搜索输入、接收者和起点对结果的依赖，不声明完整返回。删除方法返回同一接收者，部分修改 `$content` 并保留可能的旧内容，不视为净化。删除索引没有声明为输出字符来源；由于接收者部分写入仍保留未知调用回退，公共查询中仍可能存在索引到结果的候选依赖，不能把模型未声明依赖解释为已证明不传播。三项的 since=1.5 只记录适用信息，不排除审计候选。

同一原文件第 116、145、155 行以及原始 `OptionValidator.validate` 第 122 行继续驱动补充 [`String.toCharArray()`](https://docs.oracle.com/javase/8/docs/api/java/lang/String.html#toCharArray--) 与 [`Character.toString(char)`](https://docs.oracle.com/javase/8/docs/api/java/lang/Character.html#toString-char-)。前者零参数返回复制接收者 UTF-16 代码单元的 `char[]`，后者单参数返回含该代码单元的 `String`；分别声明接收者／首个实参到零号返回的完整内容依赖，不证明净化、成功执行或一般对象别名。后者 since=1.4；前者官方方法条目未给 since，不猜测补填。Java 未知转换仍按共享兼容契约保留候选，精确声明不等于完成编译器重载决议。Catalog 35 使旧图失效。

Commons CLI 原始 `OptionValidator.validate` 第 125、132 行驱动补充 [`String.format(String,Object...)` 与 `String.format(Locale,String,Object...)`](https://docs.oracle.com/javase/8/docs/api/java/lang/String.html#format-java.lang.String-java.lang.Object...-)。最少实参数分别为 1、2，返回 `String`，两项 since=1.5；可变参数可以为空或传入数组。依据 [`Formatter`](https://docs.oracle.com/javase/8/docs/api/java/util/Formatter.html)，格式、区域设置、对象转换和 `Formattable` 都可能影响行为。仅声明全部实参到返回值的可能内容依赖，不声明 `complete_returns`、fresh、callback 执行或净化。未使用的多余参数仍可能进入保守候选路径，这不证明它实际出现在格式化结果中。Catalog 36 使旧图失效。双后端原生生命周期验证替换、恢复和重开；原始 validate 不再有未解析调用。JUnit 未索引依赖及 Servlet 未知继承遮蔽仍保留各自边界。


Commons CLI 原始 `HelpFormatterTest.testPrintOptions` 及其 helper 的 `StringBuffer` 调用驱动补充 [StringBuffer](https://docs.oracle.com/javase/8/docs/api/java/lang/StringBuffer.html) 类型、`append(String)`／`append(char)`、`setLength(int)` 和 `toString()`。append 返回接收者并部分写入 `$content`；setLength 返回 void，保留可能的旧内容，不根据名称或未知 length 猜测清空；toString 返回当前内容的 String。这里只覆盖实际观察到的有限重载，不把所有 StringBuilder 方法复制到 StringBuffer；不推断未知转换、并发执行或净化。官方类条目的 JDK1.0 不外推为每个方法的 since。Catalog 37 使旧图失效；Memory／SQLite 原始文件、别名、独立对象、调用前快照、替换／恢复／重开均有回归。JUnit 未索引边界继续保留。
