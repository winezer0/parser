package basetypes

// Via constants are individual Edge.Vias values. Do not store via semantics in Edge.Meta.
const (
	// ViaContracts identifies contract synthesis and matching edges.
	ViaContracts = "contracts"

	ViaCallbackCandidate  = "callback_candidate"
	ViaSQLCallsite        = "sql.callsite"
	ViaEFCoreDbSet        = "efcore.dbset"
	ViaActixServer        = "actix.server"
	ViaSpringDI           = "spring.di"
	ViaFastAPIDepends     = "fastapi.Depends"
	ViaPHP8Attribute      = "php8.attribute"
	ViaMybatisInclude     = "mybatis.include"
	ViaMybatisMapper      = "mybatis.mapper"
	ViaInjectDecorator    = "@Inject"
	ViaTemplateHandler    = "template_handler"
	ViaValueRefCandidate  = "value_ref_candidate"
	ViaTemporalStub       = "temporal.stub"
	ViaTemporalStart      = "temporal.start"
	ViaTemporalRegister   = "temporal.register"
	ViaTemporalSignalSend = "temporal.signal-send"
	ViaTemporalQueryCall  = "temporal.query-call"
	ViaTemporalHandler    = "temporal.handler"
	ViaTemporalDispatch   = "temporal.dispatch"
	ViaGRPCStub           = "grpc.stub"
	ViaFrameworkEntry     = "framework.entry"
	ViaQtSignal           = "qt.signal"
	ViaRNNative           = "rn.native"
	ViaRNBridge           = "rn.bridge"
)
