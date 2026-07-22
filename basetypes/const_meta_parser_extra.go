package basetypes

const (
	// MetaScopeClass marks the Java class scope name.
	MetaScopeClass = "scope_class"
	// MetaScopeIface marks the Java interface scope name.
	MetaScopeIface = "scope_iface"
	// MetaIsAbstract marks an abstract type or abstract member.
	MetaIsAbstract = "is_abstract"
	// MetaCrossLanguage marks a cross-language semantic edge.
	MetaCrossLanguage = "cross_language"
	// MetaTemporalNameParam marks the source of a Temporal name parameter.
	MetaTemporalNameParam = "temporal_name_param"
	// MetaController marks the framework route controller name.
	MetaController = "controller"
	// MetaAction marks the framework route action name.
	MetaAction = "action"
	// MetaWrapper marks a wrapper function or inline wrapper source.
	MetaWrapper = "wrapper"
	// MetaFilePattern marks the file path pattern source.
	MetaFilePattern = "file_pattern"
	// MetaRouteType marks the route source type.
	MetaRouteType = "route_type"
	// MetaContractNodeID marks the actual graph node ID for a contract fact.
	MetaContractNodeID = "contract_node_id"
	// MetaMapping marks the framework mapping type.
	MetaMapping = "mapping"
	// MetaInjection marks the dependency injection form.
	MetaInjection = "injection"
	// MetaDispatchMacro marks the framework dispatch macro.
	MetaDispatchMacro = "dispatch_macro"
	// MetaLaravelMiddleware marks the Laravel middleware class name.
	MetaLaravelMiddleware = "laravel_middleware"
	// MetaDynReceiver marks a dynamic access receiver.
	MetaDynReceiver = "dyn_receiver"
)
