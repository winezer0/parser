package basetypes

const (
	SourceLocal = "local" // 本地定义节点
	SourceStd   = "std"   // 标准库来源
	SourceExt   = "ext"   // 外部来源（含 dep 和 ext）
	SourceRpc   = "rpc"   // 远程调用来源（gRPC、REST API 等）
	SourceSys   = "sys"   // 系统底层
)

// 契约类型常量 — 用于 KindContract 节点的 Source 字段，区分契约协议类型
const (
	ContractHTTP      = "http"      // HTTP REST 接口契约
	ContractGRPC      = "grpc"      // gRPC RPC 服务契约
	ContractTopic     = "topic"     // 消息队列 Topic 契约
	ContractGraphQL   = "graphql"   // GraphQL 查询接口契约
	ContractWS        = "ws"        // WebSocket 长连接契约
	ContractEnv       = "env"       // 环境变量依赖契约
	ContractDI        = "di"        // 依赖注入绑定契约
	ContractThrift    = "thrift"    // Apache Thrift 服务契约
	ContractOpenAPI   = "openapi"   // OpenAPI 规范契约
	ContractDependency = "dependency" // 第三方代码包依赖契约
)

// IsExternalSource 判断节点ID是否为存根节点
//
// 存根节点（stub node）是本仓库源码中仅存在引用、但找不到定义的符号的占位节点。
// 例如调用 fmt.Println 但未索引 Go 标准库源码时，会为它生成一个存根节点。
//
// 在新统一格式中，存根节点通过 Source 字段标识：
//   - SourceStd / SourceExt / SourceSys / SourceRpc → 是存根
//   - SourceLocal → 本地定义，不是存根
//   - 无 Source 字段 → 不是存根
func IsExternalSource(id string) bool {
	tn := ParseUnifiedNodeID(id)
	if tn.Source == "" {
		return false
	}
	return tn.Source != SourceLocal
}

// IsStdlibSource 判断节点ID是否为标准库存根节点
func IsStdlibSource(id string) bool {
	tn := ParseUnifiedNodeID(id)
	if tn.Source == "" {
		return false
	}
	return tn.Source == SourceStd
}

// GetPkgName 获取存根节点ID的后缀内容
func GetPkgName(id string) string {
	tn := ParseUnifiedNodeID(id)
	if tn.Source == "" {
		return ""
	}
	if tn.PkgName != "" && tn.Name != "" {
		return tn.PkgName + "::" + tn.Name
	}
	if tn.Name != "" {
		return tn.Name
	}
	return tn.PkgName
}
