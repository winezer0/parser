package basetypes

// 契约类型常量 — 用于 KindContract 节点的 Source 字段，区分契约协议类型
const (
	ContractHTTP       = "http"       // HTTP REST 接口契约
	ContractGRPC       = "grpc"       // gRPC RPC 服务契约
	ContractTopic      = "topic"      // 消息队列 Topic 契约
	ContractGraphQL    = "graphql"    // GraphQL 查询接口契约
	ContractWS         = "ws"         // WebSocket 长连接契约
	ContractEnv        = "env"        // 环境变量依赖契约
	ContractDI         = "di"         // 依赖注入绑定契约
	ContractThrift     = "thrift"     // Apache Thrift 服务契约
	ContractOpenAPI    = "openapi"    // OpenAPI 规范契约
	ContractDependency = "dependency" // 第三方代码包依赖契约
)
