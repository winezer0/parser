package basetypes

// MetaVia 是历史兼容 Meta key。
// Deprecated: 新代码应使用 Edge.Via 字段承载 Via* 值。
const MetaVia = "via"

// Via 常量，作为 Edge.Via 字段的值，标识边的生成来源/推导途径。
// 各语言提取器统一引用此处常量，避免魔法字符串。
const (
	// ViaAspnetAction ASP.NET action 路由：边由控制器 action 路由推导触发
	ViaAspnetAction = "aspnet.action"

	// ViaCallbackCandidate 函数值引用候选：边由函数被作为值传递触发
	ViaCallbackCandidate = "callback_candidate"

	// ViaSQLCallsite SQL 调用点：边由静态 SQL 字符串解析触发
	ViaSQLCallsite = "sql.callsite"

	// ViaEFCoreDbSet EF Core DbSet 属性：边由 DbContext.DbSet<T> 推导触发
	ViaEFCoreDbSet = "efcore.dbset"

	// ViaSymfonyRoute Symfony 路由：边由 Route 注解/属性推导触发
	ViaSymfonyRoute = "symfony.route"

	// ViaLaravelRoute Laravel 路由：边由 Laravel 路由注册推导触发
	ViaLaravelRoute = "laravel.route"

	// ViaThinkPHPRoute ThinkPHP 路由：边由 ThinkPHP 路由配置推导触发
	ViaThinkPHPRoute = "thinkphp.route"

	// ViaAxumRoute Axum 路由：边由 Rust axum 路由注册推导触发
	ViaAxumRoute = "axum.route"

	// ViaActixRoute Actix 路由：边由 Rust actix-web 路由注册推导触发
	ViaActixRoute = "actix.route"

	// ViaActixServer Actix server：边由 actix server 配置推导触发
	ViaActixServer = "actix.server"

	// ViaKtorRoute Ktor 路由：边由 Kotlin Ktor 路由注册推导触发
	ViaKtorRoute = "ktor.route"

	// ViaSpringMVC Spring MVC 路由：边由 Spring MVC 注解推导触发
	ViaSpringMVC = "spring.mvc"

	// ViaSpringDI Spring DI：边由 Spring 依赖注入推导触发
	ViaSpringDI = "spring.di"

	// ViaFastAPIDepends FastAPI Depends：边由 FastAPI 依赖声明推导触发
	ViaFastAPIDepends = "fastapi.Depends"

	// ViaPHP8Attribute PHP 8 attribute：边由 PHP attribute 推导触发
	ViaPHP8Attribute = "php8.attribute"

	// ViaMybatisInclude MyBatis include：边由 MyBatis SQL include 推导触发
	ViaMybatisInclude = "mybatis.include"

	// ViaMybatisMapper MyBatis mapper：边由 MyBatis mapper 映射推导触发
	ViaMybatisMapper = "mybatis.mapper"

	// ViaInjectDecorator DI Inject decorator：边由 @Inject 装饰器推导触发
	ViaInjectDecorator = "@Inject"

	// ViaTemplateHandler 模板事件处理程序：边由 Vue/Svelte 模板事件绑定触发
	ViaTemplateHandler = "template_handler"

	// ViaValueRefCandidate 值引用候选：边由常量/变量值引用触发
	ViaValueRefCandidate = "value_ref_candidate"

	// ViaTemporalStub Temporal 工作流存根：边由 Temporal 工作流/活动注册触发
	ViaTemporalStub = "temporal.stub"

	// ViaTemporalStart Temporal 工作流启动：边由 Temporal 工作流启动调用触发
	ViaTemporalStart = "temporal.start"

	ViaTemporalRegister = "temporal.register"

	// ViaTemporalSignalSend Temporal 信号发送：边由 Temporal 信号发送触发
	ViaTemporalSignalSend = "temporal.signal-send"

	// ViaTemporalQueryCall Temporal 查询调用：边由 Temporal 查询调用触发
	ViaTemporalQueryCall = "temporal.query-call"

	// ViaTemporalHandler Temporal 处理器：边由 Temporal handler 推导触发
	ViaTemporalHandler = "temporal.handler"

	// ViaTemporalDispatch Temporal dispatch：边由 Temporal dispatch 推导触发
	ViaTemporalDispatch = "temporal.dispatch"

	// ViaGRPCStub gRPC 存根调用：边由 gRPC 客户端存根方法调用触发
	ViaGRPCStub = "grpc.stub"

	ViaQtSignal = "qt.signal"
)

const (
	// ViaRNNative marks the JS→native placeholder call edge the JS/TS
	// extractor emits (mirrors languages.rnNativeVia, kept as a literal
	// so the resolver doesn't import the parser package).
	ViaRNNative = "rn.native"
	// ViaRNBridge marks a synthesized JS→native-implementation edge.
	ViaRNBridge = "rn.bridge"
)
