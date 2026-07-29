package basetypes

// Framework-specific metadata keys.
const (
	// Temporal.
	MetaTemporalKind           = "temporal_kind"            // Temporal kind such as workflow or activity.
	MetaTemporalName           = "temporal_name"            // Temporal registered name.
	MetaTemporalWrapper        = "temporal_wrapper"         // Temporal wrapper mapping.
	MetaTemporalHandlerKind    = "temporal_handler_kind"    // Temporal handler kind.
	MetaTemporalLocal          = "temporal_local"           // Temporal local-call marker.
	MetaTemporalReturn         = "temporal_return"          // Temporal return type.
	MetaTemporalSignalName     = "temporal_signal_name"     // Temporal signal name.
	MetaTemporalNameOrigin     = "temporal_name_origin"     // Source of the Temporal name.
	MetaTemporalEnvKey         = "temporal_env_key"         // Temporal environment variable key.
	MetaTemporalEnvSource      = "temporal_env_source"      // Source of the Temporal environment variable.
	MetaTemporalRegisteredName = "temporal_registered_name" // Name overridden in Temporal registration options.
	MetaTemporalRegisterPlural = "temporal_register_plural" // Temporal bulk-registration marker.

	// gRPC.
	MetaGRPCService         = "grpc_service"          // gRPC service name.
	MetaGRPCMethod          = "grpc_method"           // gRPC method name.
	MetaGRPCRegisterService = "grpc_register_service" // Registered gRPC service name.
	MetaGRPCRegisterImpl    = "grpc_register_impl"    // Registered gRPC implementation name.

	// ASP.NET / EF Core.
	MetaAspnetController = "aspnet_controller" // ASP.NET controller marker.
	MetaEFCoreDbContext  = "efcore_dbcontext"  // EF Core DbContext marker.
	MetaEFCoreEntity     = "efcore_entity"     // EF Core entity marker.
	MetaEntityType       = "entity_type"       // Entity type.

	// Spring.
	MetaSpringBean       = "spring_bean"        // Spring bean marker.
	MetaSpringEntity     = "spring_entity"      // Spring entity marker.
	MetaSpringConfigKeys = "spring_config_keys" // Spring configuration key list.

	// Gin.
	MetaGinDispatcher = "gin_dispatcher" // Gin route dispatcher marker.
	MetaGinHandlers   = "gin_handlers"   // Gin handler function list.

	// React Native.
	MetaRNModule = "rn_module" // React Native module name.
	MetaRNMethod = "rn_method" // React Native method name.

	// Qt.
	MetaQtObject = "qt_object" // Qt object marker.

	// Laravel / Symfony.
	MetaLaravelObserver = "laravel_observer" // Laravel observer.
	MetaSymfonyEvent    = "symfony_event"    // Symfony event.
	MetaSymfonyMessage  = "symfony_message"  // Symfony message.

	// Rust.
	MetaRustPath = "rust_path" // Rust module path.
	MetaRustRecv = "rust_recv" // Rust receiver such as self or Self.

	// Fabric.
	MetaFabricComponent = "fabric_component" // Fabric component.
	MetaFabricNative    = "fabric_native"    // Fabric native marker.
)
