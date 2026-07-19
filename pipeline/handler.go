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
	ExtractNodes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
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
	ProcessDataflow(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ClosureProcessor P2 闭包捕获接口
// 负责：KindClosure 节点 + EdgeMemberOf/EdgeCaptures/EdgeSpawns 边的发射
type ClosureProcessor interface {
	ProcessClosures(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FrameworkProcessor P2 框架语义检测接口
// 负责：ORM/PubSub/Temporal/gRPC/SQL/DI/Web/Observability 等框架特定边的发射
type FrameworkProcessor interface {
	ProcessFramework(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// CallProcessor 调用边发射接口（从 Dataflow 拆分）
// 负责：函数调用边、方法调用边、构造器调用边的发射
type CallProcessor interface {
	ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// SQLProcessor SQL 查询/调用站点检测接口
// 负责：内联 SQL 语句、Supabase RPC、SQLAlchemy func 调用站的识别
type SQLProcessor interface {
	ProcessSQL(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// PubSubProcessor 消息队列事件检测接口
// 负责：Kafka/RabbitMQ 等发布/订阅调用的边发射
type PubSubProcessor interface {
	ProcessPubSub(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ObservabilityProcessor 监控遥测检测接口
// 负责：Prometheus/OpenTelemetry 等监控调用的边发射
type ObservabilityProcessor interface {
	ProcessObservability(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// RouteProcessor 路由注册检测接口
// 负责：Gin/Express/Flask 等框架路由注册的边发射
type RouteProcessor interface {
	ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// WebSocketProcessor WebSocket 升级检测接口
// 负责：WebSocket 握手升级调用的边发射
type WebSocketProcessor interface {
	ProcessWebSocket(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ConfigProcessor 配置键引用检测接口
// 负责：环境变量、配置键读取的边发射
type ConfigProcessor interface {
	ProcessConfigKeys(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FlagProcessor 功能标志检测接口
// 负责：功能开关、特性标志检测的边发射
type FlagProcessor interface {
	ProcessFlags(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ExtractPipeline 提取流水线，统一入口
// 自身实现 basetypes.Extractor 接口，可直接注册到 forest 调度层
//
// 各语言 handler 的初始化配置直接在各自的构造函数或 SetXxx 方法中完成，
// 不走 pipeline 中转，避免配置路径延迟和隐式合约。
type ExtractPipeline struct {
	handler NodeHandler
}

// NewExtractPipeline 创建提取流水线
func NewExtractPipeline(h NodeHandler) *ExtractPipeline {
	return &ExtractPipeline{handler: h}
}

// Run 对单文件执行完整提取流程
func (p *ExtractPipeline) Run(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	return p.RunWithContext(filePath, src, nil)
}

// RunWithContext 对单文件执行完整提取流程，并注入只读 parser 上下文。
//
// 入参说明：
//   - filePath 是当前文件路径。
//   - src 是当前文件源码。
//   - pc 是调用方提供的工作区/模块上下文，可为 nil。
//
// 返回值说明：返回单文件提取结果或解析错误。
func (p *ExtractPipeline) RunWithContext(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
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
		Tree:    NewParseTree(tree, src, p.handler.Language()),
		Context: pc,
	}
	pkgName := langutils.DerivePackageName(filePath, p.handler.Language(), root, src)
	fileNode := &basetypes.Node{
		Kind:      basetypes.KindFile,
		Name:      filePath,
		FilePath:  filePath,
		StartLine: 1,
		EndLine:   int(root.EndPoint().Row) + 1,
		Language:  p.handler.Language(),
		PkgName:   pkgName,
	}
	basetypes.ApplyParserContextToNode(fileNode, pc)
	fileNode.InitID()
	result.AddNode(fileNode)
	em := basetypes.NewNodeEmitter(root, filePath, fileNode.ID, p.handler.Language(), result)
	em.PkgName = pkgName
	em.Context = pc
	ctx := basetypes.NewHandlerCtx()

	// 第 2 步：P0 节点提取（语言自己控制流程）
	p.handler.ExtractNodes(src, &em, ctx)

	// 第 3 步：P2 后处理（可选接口，Pipeline 统一调度）
	if dp, ok := p.handler.(DataflowProcessor); ok {
		dp.ProcessDataflow(src, &em, ctx)
	}
	if cp, ok := p.handler.(ClosureProcessor); ok {
		cp.ProcessClosures(src, &em, ctx)
	}
	if cp, ok := p.handler.(CallProcessor); ok {
		cp.ProcessCalls(src, &em, ctx)
	}
	if sp, ok := p.handler.(SQLProcessor); ok {
		sp.ProcessSQL(src, &em, ctx)
	}
	if pp, ok := p.handler.(PubSubProcessor); ok {
		pp.ProcessPubSub(src, &em, ctx)
	}
	if op, ok := p.handler.(ObservabilityProcessor); ok {
		op.ProcessObservability(src, &em, ctx)
	}
	if rp, ok := p.handler.(RouteProcessor); ok {
		rp.ProcessRoutes(src, &em, ctx)
	}
	if wp, ok := p.handler.(WebSocketProcessor); ok {
		wp.ProcessWebSocket(src, &em, ctx)
	}
	if cfp, ok := p.handler.(ConfigProcessor); ok {
		cfp.ProcessConfigKeys(src, &em, ctx)
	}
	if ffp, ok := p.handler.(FlagProcessor); ok {
		ffp.ProcessFlags(src, &em, ctx)
	}
	if fp, ok := p.handler.(FrameworkProcessor); ok {
		fp.ProcessFramework(src, &em, ctx)
	}

	// 统一后处理：先解析当前文件内局部绑定端点，再填充空 PkgName/QualName（与 LightweightPipeline 一致）
	langutils.ResolveFileLocalBindings(&em)
	langutils.NormalizeEmptyKindEndpoints(&em)
	langutils.ResolveFileSymbolEndpoints(&em)
	langutils.ResolveFileCallableEndpoints(&em)
	langutils.ResolveFileValueReferenceEndpoints(&em)
	langutils.ResolveFileFieldEndpoints(&em)
	langutils.ResolveFileCaptureEndpoints(&em)
	langutils.MaterializeParserOwnedEndpoints(&em)
	langutils.FillPkgNames(&em)
	langutils.MarkResolverOwnedUnresolvedEdges(result)
	result.DeduplicateEdges()
	return result, nil
}

// Language 实现 basetypes.Extractor 接口
func (p *ExtractPipeline) Language() string { return p.handler.Language() }

// Extensions 实现 basetypes.Extractor 接口
func (p *ExtractPipeline) Extensions() []string { return p.handler.Extensions() }

// Extract 实现 basetypes.Extractor 接口，转发到 Run
func (p *ExtractPipeline) Extract(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	return p.Run(filePath, src)
}

// ExtractWithContext 实现 basetypes.ContextExtractor 接口，转发到 RunWithContext。
//
// 入参说明：
//   - filePath 是当前文件路径。
//   - src 是当前文件源码。
//   - pc 是只读 parser 上下文，可为 nil。
//
// 返回值说明：返回单文件提取结果或解析错误。
func (p *ExtractPipeline) ExtractWithContext(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	return p.RunWithContext(filePath, src, pc)
}

// 编译期校验：确保 ExtractPipeline 完整实现 basetypes.Extractor 接口
var _ basetypes.Extractor = (*ExtractPipeline)(nil)
var _ basetypes.ContextExtractor = (*ExtractPipeline)(nil)
