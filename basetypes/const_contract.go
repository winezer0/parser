package basetypes

// Contract type constants for the KindContract node contract_type metadata,
// used to distinguish contract protocol types.
const (
	ContractHTTP       = "http"       // HTTP REST API contract
	ContractGRPC       = "grpc"       // gRPC RPC service contract
	ContractTopic      = "topic"      // Message queue topic contract
	ContractGraphQL    = "graphql"    // GraphQL query API contract
	ContractWS         = "ws"         // WebSocket long-lived connection contract
	ContractEnv        = "env"        // Environment variable dependency contract
	ContractDI         = "di"         // Dependency injection binding contract
	ContractThrift     = "thrift"     // Apache Thrift service contract
	ContractOpenAPI    = "openapi"    // OpenAPI specification contract
	ContractDependency = "dependency" // Third-party package dependency contract
)

const (
	// ContractRoleProvider marks a contract exposed by the current codebase.
	ContractRoleProvider = "provider"
	// ContractRoleConsumer marks a contract consumed by the current codebase.
	ContractRoleConsumer = "consumer"
)
