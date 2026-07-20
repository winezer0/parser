package basetypes

const (
	// MetaScopeClass 标记 Java 类作用域名称。
	MetaScopeClass = "scope_class"
	// MetaScopeIface 标记 Java 接口作用域名称。
	MetaScopeIface = "scope_iface"
	// MetaIsAbstract 标记抽象类型或抽象成员。
	MetaIsAbstract = "is_abstract"
	// MetaCrossLanguage 标记跨语言语义边。
	MetaCrossLanguage = "cross_language"
	// MetaTemporalNameParam 标记 Temporal 名称参数来源。
	MetaTemporalNameParam = "temporal_name_param"
	// MetaController 标记框架路由控制器名称。
	MetaController = "controller"
	// MetaAction 标记框架路由动作名称。
	MetaAction = "action"
	// MetaWrapper 标记包装函数或内联包装来源。
	MetaWrapper = "wrapper"
	// MetaFilePattern 标记文件路径模式来源。
	MetaFilePattern = "file_pattern"
	// MetaRouteType 标记路由来源类型。
	MetaRouteType = "route_type"
	// MetaContractNodeID 标记契约事实对应的实际图节点 ID。
	MetaContractNodeID = "contract_node_id"
	// MetaMapping 标记框架映射类型。
	MetaMapping = "mapping"
	// MetaInjection 标记依赖注入形式。
	MetaInjection = "injection"
	// MetaDispatchMacro 标记框架调度宏。
	MetaDispatchMacro = "dispatch_macro"
	// MetaLaravelMiddleware 标记 Laravel middleware 类名。
	MetaLaravelMiddleware = "laravel_middleware"
	// MetaDynReceiver 标记动态访问接收者。
	MetaDynReceiver = "dyn_receiver"
)
