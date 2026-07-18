package basetypes

// Edge元数据统一Key常量，解析器/查询模块统一读写，避免魔法字符串
// TODO 持续补充键名 将键名常用的允许的值列表也作为固定、常量处理
const (
	MetaSemanticSource = "semantic_source" // 标记边由语义分析引擎生成，值：ast/lsp
	// MetaVisibility visibility 允许的常量请查看 basetypes/const_visibility.go
	MetaVisibility = "visibility" // 符号可见性标记，值：public/private/protected
	//MetaRefContext 允许的常量请查看 basetypes/const_edge_ref_context.go
	MetaRefContext = "ref_context" // 手动标注引用上下文，优先级高于自动推导，示例：parameter_type
	//MetaReturnUsage 允许的常量请查看 basetypes/const_return_usage.go
	MetaReturnUsage = "return_usage" // 存储函数返回值使用场景标识，示例：discarded/assigned
	MetaSpeculative = "speculative"  // 推测型低可信度边，true=默认查询过滤，仅手动开启可见
	MetaDoc         = "doc"          // 临时存储文档注释字符串

	MetaIsTest      = "is_test"      // 是否为测试相关节点/边，true代表测试代码
	MetaTestRole    = "test_role"    // 测试角色：用例/套件/断言等，示例：test_case
	MetaTestRunner  = "test_runner"  // 测试运行器标识，示例：go_test/jest
	MetaIsTestFile  = "is_test_file" // 是否测试文件，true为xxx_test.go / *.test.ts
	MetaSectionText = "section_text" // 代码分段文本描述，用于代码块归类展示

	MetaMode           = "mode"             // 关系异步/同步执行模式，值：sync/async/goroutine
	MetaFieldType      = "field_type"       // 字段原始声明类型字符串，示例：[]int、*User
	MetaScopeParent    = "scope_parent"     // 符号直接父级类型ID，用于追溯结构体/类归属
	MetaReceiver       = "receiver"         // 方法/字段/属性所属接收者类型名 接受者==Go类名
	MetaReceiverType   = "receiver_type"    // 边命中的接收者类型名
	MetaReturnType     = "return_type"      // 方法/函数声明的返回类型字符串
	MetaParams         = "params"           // 方法/函数参数名列表
	MetaIsStatic       = "is_static"        // 节点是否为静态成员
	MetaIsStaticAccess = "is_static_access" // 边是否命中静态成员访问
	MetaAlias          = "alias"            // 导入别名，示例：np
	MetaPath           = "path"             // 导入路径/模块路径，示例：numpy
	MetaCalleeTarget   = "callee_target"    // 调用目标的符号名/路径，用于数据流追踪
	MetaReturnPosition = "return_position"  // 返回值在调用结果中的位置索引（int）
	MetaRecvName       = "recv_name"        // 方法接收者变量名（非类型），示例：s
	MetaImplTrait      = "impl_trait"       // Rust impl Trait for Type 的 trait 路径
	MetaScopePkg       = "scope_pkg"        // 作用域所属包名
	MetaThrowsError    = "throws_error"     // 标记函数可能返回错误
	MetaAnonymous      = "anonymous"        // 标记匿名类型/函数
	MetaTableName      = "table_name"       // ORM 表名
	MetaEventKind      = "event_kind"       // 事件种类（C# event）
	MetaFabricProps    = "fabric_props"     // Fabric 属性映射
	MetaChainType      = "chain_type"       // 链式调用类型传播路径
	MetaResolverScope  = "resolver_scope"   // ???????????????
	MetaResolverReason = "resolver_reason"  // ?????????????????

	// 跨语言通用布尔标记
	MetaIsClosure     = "is_closure"     // 标记闭包/匿名函数节点
	MetaIsConstructor = "is_constructor" // 标记构造函数
	MetaIsExternal    = "is_external"    // 标记外部符号（跨文件/跨包引用）
	MetaIsReexport    = "is_reexport"    // 标记重导出（barrel 文件导出）
	MetaIsEvent       = "is_event"       // 标记事件（C# event/委托）
	MetaIsIndexer     = "is_indexer"     // 标记索引器（C# indexer）
	MetaIsOperator    = "is_operator"    // 标记运算符重载（C++ operator）
	MetaIsInterface   = "is_interface"   // 标记接口成员属性

	// 标记 TypeScript
	MetaIsIndexSig         = "is_index_sig"         // 标记 TypeScript 索引签名（[key: string]: any）
	MetaIsConstructorParam = "is_constructor_param" // 标记 TS 构造函数参数属性（constructor(public x: T)）

	// 跨语言通用字符串元数据
	MetaSignature = "signature" // 函数/方法签名描述
	MetaKind      = "kind"      // 节点子类型（struct/enum/class/trait/object）
	MetaBinding   = "binding"   // 依赖注入绑定类型（gorm/annotation/decorator）
	MetaDispatch  = "dispatch"  // 分发类型（static/subclass）
	MetaOrigin    = "origin"    // 来源标记

	// 通用名称/标识元数据
	MetaName     = "name"     // 符号/变量/捕获的通用名称
	MetaMethod   = "method"   // 方法名/操作名（框架路由/调用）
	MetaSource   = "source"   // 数据来源标记（config/env/inline）
	MetaType     = "type"     // 类型标识（泛型绑定/类型参数）
	MetaTarget   = "target"   // 目标标识（调度/属性目标）
	MetaValue    = "value"    // 值标记（字符串上下文）
	MetaKey      = "key"      // 配置键标记
	MetaRole     = "role"     // 角色标识（pubsub/symfony）
	MetaOp       = "op"       // 操作类型（config/flags read/write/register）
	MetaPosition = "position" // 位置索引（函数参数）
	MetaLevel    = "level"    // 日志级别

	MetaTypeName = "type_name" // 类信息

	// 调用/参数相关
	MetaArgIndex    = "arg_index"    // 实参索引
	MetaArgPosition = "arg_position" // 实参位置
	MetaArgs        = "args"         // 参数列表
	MetaCallee      = "callee"       // 被调用函数名
	MetaHandler     = "handler"      // 处理函数名（框架路由）
	MetaVariadic    = "variadic"     // 可变参数标记

	// 数据流/类型约束
	MetaBound           = "bound"            // 类型约束边界（Java泛型）
	MetaCapturedVar     = "captured_var"     // 闭包捕获的变量名
	MetaTypeParams      = "type_params"      // 类型参数列表
	MetaEnum            = "enum"             // 枚举标记（TypeScript/其他）
	MetaFunctionPointer = "function_pointer" // 函数指针标记（C语言）

	// 复杂度/代码度量
	MetaComplexity           = "complexity"            // 圈复杂度数值
	MetaCyclomaticComplexity = "cyclomatic_complexity" // 圈复杂度（全名）
	MetaCognitive            = "cognitive"             // 认知复杂度数值
	MetaCognitiveComplexity  = "cognitive_complexity"  // 认知复杂度（全名）
	MetaLinesOfCode          = "lines_of_code"         // 代码行数
	MetaLoopDepth            = "loop_depth"            // 循环嵌套深度

	// ORM/数据库相关
	MetaDerivation  = "derivation"   // ORM派生方式（convention/annotation）
	MetaDialect     = "dialect"      // SQL方言
	MetaORM         = "orm"          // ORM框架名（gorm/entity_framework）
	MetaSchema      = "schema"       // 数据库模式名
	MetaTable       = "table"        // 数据表名
	MetaColumn      = "column"       // 数据库列名
	MetaSQLFunction = "sql_function" // SQL函数名

	// 消息/事件/发布订阅
	MetaChannel    = "channel"     // 通信通道名（Go channel/pubsub）
	MetaTopic      = "topic"       // 消息主题名
	MetaTransport  = "transport"   // 通信传输层（redis/nats/kafka）
	MetaMessage    = "message"     // 消息标识
	MetaSignalName = "signal_name" // 信号名（Qt signal）
	MetaBridge     = "bridge"      // 桥接标记（rn/跨平台）

	// 路由/HTTP
	MetaRoutePath   = "route_path"   // 路由路径
	MetaRouteMethod = "route_method" // 路由HTTP方法
	MetaHTTPMethod  = "http_method"  // HTTP方法（ASP.NET）
	MetaChildName   = "child_name"   // 子组件名（JSX渲染）

	// 依赖注入/框架
	MetaDIToken     = "di_token"     // 依赖注入标识令牌
	MetaProvidesFor = "provides_for" // 为谁提供服务（DI绑定）
	MetaProvider    = "provider"     // 提供方标识（config/flags）
	MetaOwnerObject = "owner_object" // 宿主对象名（Kotlin companion）
	MetaRecvField   = "recv_field"   // 接收字段名
	MetaRecvSelf    = "recv_self"    // 接收者自身标识
	MetaFramework   = "framework"    // 框架名

	// 导入/配置
	MetaImportType   = "import_type"   // 导入类型（C语言include风格）
	MetaIncludeKind  = "include_kind"  // 包含类型（C语言 include）
	MetaUsesCGO      = "uses_cgo"      // 是否使用CGO
	MetaPragmas      = "pragmas"       // Go编译指令列表
	MetaHostLanguage = "host_language" // 宿主语言（Databricks notebook）

	// 函数/方法修饰
	MetaFnValueName        = "fn_value_name"       // 函数值名（回调候选）
	MetaFunctionShape      = "function_shape"      // 函数形状（arrow/arrow_field）
	MetaPrototype          = "prototype"           // 函数原型标记（C语言声明）
	MetaAttribute          = "attribute"           // 属性标识（dispatch attribute）
	MetaFrameworkAttribute = "framework_attribute" // 框架属性名（Rust）
	MetaDispatchAttribute  = "dispatch_attribute"  // 调度属性名
	MetaDispatchDecorator  = "dispatch_decorator"  // 调度装饰器名
	MetaMethods            = "methods"             // 接口方法列表

	// 上下文/环境
	MetaContext   = "context"   // 上下文标识
	MetaNotebook  = "notebook"  // Notebook标记
	MetaRaw       = "raw"       // 原始值标记
	MetaOperation = "operation" // 操作类型（通用）

	// 框架特定：Temporal
	MetaTemporalKind           = "temporal_kind"            // Temporal类型（workflow/activity）
	MetaTemporalName           = "temporal_name"            // Temporal注册名称
	MetaTemporalWrapper        = "temporal_wrapper"         // Temporal包装器映射
	MetaTemporalHandlerKind    = "temporal_handler_kind"    // Temporal处理器类型
	MetaTemporalLocal          = "temporal_local"           // Temporal本地调用标记
	MetaTemporalReturn         = "temporal_return"          // Temporal返回类型
	MetaTemporalSignalName     = "temporal_signal_name"     // Temporal信号名
	MetaTemporalNameOrigin     = "temporal_name_origin"     // Temporal名称来源
	MetaTemporalEnvKey         = "temporal_env_key"         // Temporal环境变量键
	MetaTemporalEnvSource      = "temporal_env_source"      // Temporal环境变量来源
	MetaTemporalRegisteredName = "temporal_registered_name" // Temporal注册选项中覆盖的名称
	MetaTemporalRegisterPlural = "temporal_register_plural" // Temporal批量注册标记

	// 框架特定：gRPC
	MetaGRPCService         = "grpc_service"          // gRPC服务名
	MetaGRPCMethod          = "grpc_method"           // gRPC方法名
	MetaGRPCRegisterService = "grpc_register_service" // gRPC注册的服务名
	MetaGRPCRegisterImpl    = "grpc_register_impl"    // gRPC注册的实现名

	// 框架特定：ASP.NET / EF Core
	MetaAspnetController = "aspnet_controller" // ASP.NET控制器标记
	MetaEFCoreDbContext  = "efcore_dbcontext"  // EF Core数据库上下文标记
	MetaEFCoreEntity     = "efcore_entity"     // EF Core实体标记
	MetaEntityType       = "entity_type"       // 实体类型

	// 框架特定：Spring
	MetaSpringBean       = "spring_bean"        // Spring Bean标记
	MetaSpringEntity     = "spring_entity"      // Spring实体标记
	MetaSpringConfigKeys = "spring_config_keys" // Spring配置键列表

	// 框架特定：Gin
	MetaGinDispatcher = "gin_dispatcher" // Gin路由分发器标记
	MetaGinHandlers   = "gin_handlers"   // Gin处理函数列表

	// 框架特定：React Native
	MetaRNModule = "rn_module" // React Native模块名
	MetaRNMethod = "rn_method" // React Native方法名

	// 框架特定：Qt
	MetaQtObject = "qt_object" // Qt对象标记

	// 框架特定：Laravel / Symfony
	MetaLaravelObserver = "laravel_observer" // Laravel观察者
	MetaSymfonyEvent    = "symfony_event"    // Symfony事件
	MetaSymfonyMessage  = "symfony_message"  // Symfony消息

	// 框架特定：Rust
	MetaRustPath = "rust_path" // Rust模块路径
	MetaRustRecv = "rust_recv" // Rust接收者(self/Self)

	// 框架特定：Fabric
	MetaFabricComponent = "fabric_component" // Fabric组件
	MetaFabricNative    = "fabric_native"    // Fabric原生标记

	// 契约/路由规范
	MetaContractID   = "contract_id"   // 规范化契约标识（http::GET::/api/users/{p1}）
	MetaPathParams   = "path_params"   // 路径参数名列表
	MetaShape        = "shape"         // 类型字段级结构（Shape 结构体）
	MetaJSONTag      = "json_tag"      // JSON序列化标签
	MetaWireName     = "wire_name"     // 序列化名称
	MetaIsRequired   = "is_required"   // 字段是否必须
	MetaIsRepeated   = "is_repeated"   // 字段是否为数组/切片
	MetaFieldComment = "field_comment" // 字段级注释

	// 语义分类：标记数据流边的业务语义
	MetaSemanticCategory = "semantic_category" // 语义分类键
	MetaQueryKey         = "query_key"         // 查询参数键名
	MetaBindingVar       = "binding_var"       // 请求绑定目标变量名
	MetaHelper           = "helper"            // 辅助函数/方法名

	// 其他
	MetaSourceAttr = "source_attr"     // 来源属性
	MetaNativeLang = "native_language" // React Native方法名
)

const (
	// ResolverScopeCodeIndex ????????????? codeindex/resolver ??????
	ResolverScopeCodeIndex = "codeindex"
	// ResolverReasonCrossFileOrDynamic ?? parser ??????????????????
	ResolverReasonCrossFileOrDynamic = "cross_file_or_dynamic"
)
