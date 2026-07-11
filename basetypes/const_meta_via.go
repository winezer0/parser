package basetypes

const MetaVia = "via"

// Via 常量，作为边元数据 basetypes.MetaVia 键的值，
// 标识边的生成来源/推导途径。
// 各语言提取器统一引用此处常量，避免魔法字符串。
const (
	// ViaCallbackCandidate 函数值引用候选：边由函数被作为值传递触发
	ViaCallbackCandidate = "callback_candidate"

	// ViaSQLCallsite SQL 调用点：边由静态 SQL 字符串解析触发
	ViaSQLCallsite = "sql.callsite"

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
