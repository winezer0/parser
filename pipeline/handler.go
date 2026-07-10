package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
)

// NodeHandler 核心接口，各语言实现后通过 ExtractPipeline 统一驱动
//
// 设计原则：
//   - Pipeline 提供：已解析的 AST + NodeEmitter + HandlerCtx
//   - 语言自己决定：用 EachMatch 还是 walkNode，跑几遍，怎么 switch
//   - 方法名是约定：各语言内部代码组织仍遵循 emitFunction/emitType/emitImport 命名
//
// 语义边界约定：
//
//	ExtractNodes = P0 节点提取（Function/Method/Type/Import 节点 + defines/member_of 边 + 调用采集）
//	DataflowProcessor = P2 数据流（EdgeValueFlow/EdgeArgOf/EdgeReturnsTo + 字段读写 + 调用边发射）
//	ClosureProcessor = P2 闭包捕获（KindClosure 节点 + EdgeMemberOf/EdgeCaptures/EdgeSpawns）
//	CallProcessor = P2 调用边（从 Dataflow 拆分，EdgeCalls 发射）
//	SQLProcessor = P2 SQL 检测（内联 SQL、RPC 调用站点）
//	PubSubProcessor = P2 消息队列（Kafka/RabbitMQ 发布/订阅）
//	ObservabilityProcessor = P2 监控遥测（Prometheus/OpenTelemetry）
//	RouteProcessor = P2 路由注册（Gin/Express/Flask 等）
//	WebSocketProcessor = P2 WebSocket 升级检测
//	ConfigProcessor = P2 配置键引用检测
//	FlagProcessor = P2 功能标志检测
//	FrameworkProcessor = P2 框架语义（ORM/PubSub/Temporal/gRPC/DI/Web/Observability）
//	ExtractNodes 内应完成 P0 项，P2 后处理放入对应的可选接口
type NodeHandler interface {
	// Language 返回语言名称
	Language() string
	// Extensions 返回文件后缀列表
	Extensions() []string
	// Grammar 返回 tree-sitter 语法对象
	// 多语法语言额外实现 GrammarRouter 可选接口
	Grammar() *tsitter.Language

	// ExtractNodes 接收已解析的 AST 和基础设施，语言自己控制完整提取流程
	// 负责 P0 节点提取：Function/Method/Type/Import 等节点的创建和 defines/member_of 边
	// 不包括：语法解析（Pipeline）、文件节点创建（Pipeline）、P2 后处理（DataflowProcessor 等）
	ExtractNodes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// GrammarRouter 多语法路由接口
// TypeScript 等双语法语言实现此接口，Pipeline 在解析前检测并替换默认语法
// handler 内部用 em.FilePath 自行选择预编译查询
type GrammarRouter interface {
	GrammarFor(filePath string) *tsitter.Language
}

// DataflowProcessor P2 数据流分析接口
// 负责：EdgeValueFlow/EdgeArgOf/EdgeReturnsTo 边的发射、字段读写边、延迟调用边解析
// Pipeline 在 ExtractNodes 完成后检测并调用
type DataflowProcessor interface {
	ProcessDataflow(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ClosureProcessor P2 闭包捕获接口
// 负责：KindClosure 节点 + EdgeMemberOf/EdgeCaptures/EdgeSpawns 边的发射
type ClosureProcessor interface {
	ProcessClosures(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FrameworkProcessor P2 框架语义检测接口
// 负责：ORM/PubSub/Temporal/gRPC/SQL/DI/Web/Observability 等框架特定边的发射
type FrameworkProcessor interface {
	ProcessFramework(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// CallProcessor 调用边发射接口（从 Dataflow 拆分）
// 负责：函数调用边、方法调用边、构造器调用边的发射
type CallProcessor interface {
	ProcessCalls(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// SQLProcessor SQL 查询/调用站点检测接口
// 负责：内联 SQL 语句、Supabase RPC、SQLAlchemy func 调用站的识别
type SQLProcessor interface {
	ProcessSQL(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// PubSubProcessor 消息队列事件检测接口
// 负责：Kafka/RabbitMQ 等发布/订阅调用的边发射
type PubSubProcessor interface {
	ProcessPubSub(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ObservabilityProcessor 监控遥测检测接口
// 负责：Prometheus/OpenTelemetry 等监控调用的边发射
type ObservabilityProcessor interface {
	ProcessObservability(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// RouteProcessor 路由注册检测接口
// 负责：Gin/Express/Flask 等框架路由注册的边发射
type RouteProcessor interface {
	ProcessRoutes(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// WebSocketProcessor WebSocket 升级检测接口
// 负责：WebSocket 握手升级调用的边发射
type WebSocketProcessor interface {
	ProcessWebSocket(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ConfigProcessor 配置键引用检测接口
// 负责：环境变量、配置键读取的边发射
type ConfigProcessor interface {
	ProcessConfigKeys(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FlagProcessor 功能标志检测接口
// 负责：功能开关、特性标志检测的边发射
type FlagProcessor interface {
	ProcessFlags(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// Initializable 处理器初始化配置接口
// Pipeline 在 ExtractNodes 前检测并调用 Init，用于传递语言无关的初始化配置
// 替代各语言提取器上的硬编码 SetXxx 方法，统一配置入口。
//
// 当前状态：接口已定义、GoHandler 已实现 Init()，但 SetConfig 暂无外部调用者。
// 保留供未来使用——当需要从外部注入配置到语言 handler 时（如扩展 env_helpers 白名单），
// 调用 pipeline.SetConfig(config) 即可，无需为每个 handler 添加单独的 SetXxx 方法。
type Initializable interface {
	Init(config map[string]any)
}

// ExtractPipeline 提取流水线，统一入口
// 自身实现 basetypes.Extractor 接口，可直接注册到 forest 调度层
type ExtractPipeline struct {
	handler       NodeHandler
	config        map[string]any  // 初始化配置，由 SetConfig 设置，Run 首次执行时传递给 Initializable handler
	configApplied bool            // 确保 Init 只执行一次（Run 可能被多次调用）
}

// NewExtractPipeline 创建提取流水线
func NewExtractPipeline(h NodeHandler) *ExtractPipeline {
	return &ExtractPipeline{handler: h}
}

// SetConfig 设置初始化配置，在 Run 首次调用前执行。
// 配置将在第一次 ExtractNodes 之前传递给实现了 Initializable 接口的 handler。
// 当前无外部调用者，保留供未来扩展使用。
func (p *ExtractPipeline) SetConfig(config map[string]any) {
	p.config = config
	p.configApplied = false
}

// Run 对单文件执行完整提取流程
func (p *ExtractPipeline) Run(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	// 第 0 步：初始化配置（可选接口，仅首次执行）
	// 当前 config 始终为 nil（SetConfig 无外部调用者），此块处于休眠状态。
	// 保留供未来使用：调用 SetConfig(config) 后，此处会将配置传递给实现了 Initializable 的 handler。
	if !p.configApplied {
		p.configApplied = true
		if init, ok := p.handler.(Initializable); ok && p.config != nil {
			init.Init(p.config)
		}
	}

	// 第 1 步：语法解析（支持 GrammarRouter）
	lang := p.handler.Grammar()
	if gr, ok := p.handler.(GrammarRouter); ok {
		lang = gr.GrammarFor(filePath)
	}
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		return nil, err
	}

	root := tree.RootNode()

	// 创建文件节点 + emitter
	// 始终存储 ParseTree，由 indexer 统一释放（不调 tree.Close()）
	result := &basetypes.ExtractionResult{
		Tree: NewParseTree(tree, src, p.handler.Language()),
	}
	fileNode := &basetypes.Node{
		ID:        filePath,
		Kind:      basetypes.KindFile,
		Name:      filePath,
		FilePath:  filePath,
		StartLine: 1,
		EndLine:   int(root.EndPoint().Row) + 1,
		Language:  p.handler.Language(),
	}
	result.AddNode(fileNode)
	em := basetypes.NewNodeEmitter(filePath, fileNode.ID, p.handler.Language(), result)
	ctx := basetypes.NewHandlerCtx()

	// 第 2 步：P0 节点提取（语言自己控制流程）
	p.handler.ExtractNodes(root, src, &em, ctx)

	// 第 3 步：P2 后处理（可选接口，Pipeline 统一调度）
	if dp, ok := p.handler.(DataflowProcessor); ok {
		dp.ProcessDataflow(root, src, &em, ctx)
	}
	if cp, ok := p.handler.(ClosureProcessor); ok {
		cp.ProcessClosures(root, src, &em, ctx)
	}
	if cp, ok := p.handler.(CallProcessor); ok {
		cp.ProcessCalls(root, src, &em, ctx)
	}
	if sp, ok := p.handler.(SQLProcessor); ok {
		sp.ProcessSQL(root, src, &em, ctx)
	}
	if pp, ok := p.handler.(PubSubProcessor); ok {
		pp.ProcessPubSub(root, src, &em, ctx)
	}
	if op, ok := p.handler.(ObservabilityProcessor); ok {
		op.ProcessObservability(root, src, &em, ctx)
	}
	if rp, ok := p.handler.(RouteProcessor); ok {
		rp.ProcessRoutes(root, src, &em, ctx)
	}
	if wp, ok := p.handler.(WebSocketProcessor); ok {
		wp.ProcessWebSocket(root, src, &em, ctx)
	}
	if cfp, ok := p.handler.(ConfigProcessor); ok {
		cfp.ProcessConfigKeys(root, src, &em, ctx)
	}
	if ffp, ok := p.handler.(FlagProcessor); ok {
		ffp.ProcessFlags(root, src, &em, ctx)
	}
	if fp, ok := p.handler.(FrameworkProcessor); ok {
		fp.ProcessFramework(root, src, &em, ctx)
	}

	// 统一后处理：填充空 PkgName/QualName（与 LightweightPipeline 一致）
	langutils.FillPkgNames(&em)
	return result, nil
}

// Language 实现 basetypes.Extractor 接口
func (p *ExtractPipeline) Language() string { return p.handler.Language() }

// Extensions 实现 basetypes.Extractor 接口
func (p *ExtractPipeline) Extensions() []string { return p.handler.Extensions() }

// Extract 实现 basetypes.Extractor 接口，转发到 Run
func (p *ExtractPipeline) Extract(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	return p.Run(filePath, src)
}

// 编译期校验：确保 ExtractPipeline 完整实现 basetypes.Extractor 接口
var _ basetypes.Extractor = (*ExtractPipeline)(nil)
