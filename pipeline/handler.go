package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
)

// NodeHandler is the core interface. Each language implements it and is driven uniformly
// through ExtractPipeline.
//
// Design principles:
//   - Pipeline provides: parsed AST + NodeEmitter + HandlerCtx
//   - Language decides: use EachMatch or walkNode, how many passes, how to switch
//   - Method names are by convention: per-language internal code still follows the
//     emitFunction / emitType / emitImport naming pattern
//
// Semantic boundary conventions:
//
//	ExtractNodes = P0 node extraction (Function/Method/Type/Import nodes + defines/member_of edges + call collection)
//	DataflowProcessor = P2 data flow (EdgeValueFlow/EdgeArgOf/EdgeReturnsTo + field reads/writes + call edge emission)
//	ClosureProcessor = P2 closure capture (KindClosure nodes + EdgeMemberOf/EdgeCaptures/EdgeSpawns)
//	CallProcessor = P2 call edges (split from Dataflow, EdgeCalls emission)
//	SQLProcessor = P2 SQL detection (inline SQL, RPC call sites)
//	PubSubProcessor = P2 message queue (Kafka/RabbitMQ pub/sub)
//	ObservabilityProcessor = P2 monitoring & telemetry (Prometheus/OpenTelemetry)
//	RouteProcessor = P2 route registration (Gin/Express/Flask, etc.)
//	WebSocketProcessor = P2 WebSocket upgrade detection
//	ConfigProcessor = P2 config key reference detection
//	FlagProcessor = P2 feature flag detection
//	FrameworkProcessor = P2 framework semantics (ORM/PubSub/Temporal/gRPC/DI/Web/Observability)
//
// ExtractNodes should complete all P0 items; P2 post-processing goes into the corresponding
// optional interfaces.
type NodeHandler interface {
	// Language returns the language name.
	Language() string
	// Extensions returns the list of file extensions.
	Extensions() []string
	// Grammar returns the tree-sitter grammar object.
	// Multi-grammar languages additionally implement the GrammarRouter optional interface.
	Grammar() *tsitter.Language

	// ExtractNodes receives the parsed AST and infrastructure; the language controls the
	// full extraction flow. Responsible for P0 node extraction: creating Function/Method/
	// Type/Import nodes and their defines/member_of edges.
	// Does NOT include: syntax parsing (handled by Pipeline), file node creation (handled
	// by Pipeline), or P2 post-processing (handled by DataflowProcessor etc.).
	ExtractNodes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// GrammarRouter is the multi-grammar routing interface.
// Languages like TypeScript (with dual grammars) implement this interface. Pipeline detects it
// before parsing and replaces the default grammar. The handler uses em.FilePath to select
// pre-compiled queries internally.
type GrammarRouter interface {
	GrammarFor(filePath string) *tsitter.Language
}

// DataflowProcessor is the P2 data-flow analysis interface.
// Responsible for emitting EdgeValueFlow/EdgeArgOf/EdgeReturnsTo edges, field read/write edges,
// and deferred call edges. Pipeline detects and calls this after ExtractNodes completes.
type DataflowProcessor interface {
	ProcessDataflow(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ClosureProcessor is the P2 closure capture interface.
// Responsible for emitting KindClosure nodes and EdgeMemberOf/EdgeCaptures/EdgeSpawns edges.
type ClosureProcessor interface {
	ProcessClosures(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FrameworkProcessor is the P2 framework-semantics detection interface.
// Responsible for emitting framework-specific edges for ORM/PubSub/Temporal/gRPC/SQL/DI/Web/Observability.
type FrameworkProcessor interface {
	ProcessFramework(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// CallProcessor is the call-edge emission interface (split from Dataflow).
// Responsible for emitting function call edges, method call edges, and constructor call edges.
type CallProcessor interface {
	ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// SQLProcessor is the SQL query / call-site detection interface.
// Responsible for identifying inline SQL statements, Supabase RPC calls, and SQLAlchemy func call sites.
type SQLProcessor interface {
	ProcessSQL(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// PubSubProcessor is the message-queue event detection interface.
// Responsible for emitting edges for Kafka/RabbitMQ pub/sub calls.
type PubSubProcessor interface {
	ProcessPubSub(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ObservabilityProcessor is the monitoring and telemetry detection interface.
// Responsible for emitting edges for Prometheus/OpenTelemetry monitoring calls.
type ObservabilityProcessor interface {
	ProcessObservability(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// RouteProcessor is the route registration detection interface.
// Responsible for emitting edges for framework route registrations (Gin/Express/Flask, etc.).
type RouteProcessor interface {
	ProcessRoutes(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// WebSocketProcessor is the WebSocket upgrade detection interface.
// Responsible for emitting edges for WebSocket handshake upgrade calls.
type WebSocketProcessor interface {
	ProcessWebSocket(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ConfigProcessor is the config key reference detection interface.
// Responsible for emitting edges for environment variable and config key reads.
type ConfigProcessor interface {
	ProcessConfigKeys(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FlagProcessor is the feature flag detection interface.
// Responsible for emitting edges for feature toggle and feature flag detection.
type FlagProcessor interface {
	ProcessFlags(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ExtractPipeline is the extraction pipeline and unified entry point.
// It implements the basetypes.Extractor interface and can be registered directly into the
// forest dispatch layer.
//
// Per-language handler initialization is done directly in each handler's constructor or
// SetXxx methods — it does not flow through the pipeline, avoiding configuration-path
// delays and implicit contracts.
type ExtractPipeline struct {
	handler NodeHandler
}

// NewExtractPipeline creates an extraction pipeline.
func NewExtractPipeline(h NodeHandler) *ExtractPipeline {
	return &ExtractPipeline{handler: h}
}

// Run executes the full extraction flow for a single file, injecting the read-only parser context.
//
// Parameters:
//   - filePath is the current file path.
//   - src is the current file source code.
//   - pc is the caller-provided workspace/module context; may be nil.
//
// Returns: the single-file extraction result, or a parse error.
//
// Step 1: syntax parsing (supports GrammarRouter).

func (p *ExtractPipeline) Run(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	lang := p.handler.Grammar()
	if gr, ok := p.handler.(GrammarRouter); ok {
		lang = gr.GrammarFor(filePath)
	}
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		return nil, err
	}

	root := tree.RootNode()

	// Create file node + emitter.
	// Always store the ParseTree; the indexer releases it (do not call tree.Close()).
	result := &basetypes.ExtractionResult{
		Tree: NewParseTree(tree, src, p.handler.Language()),
	}
	pkgName := langutils.DerivePackageName(filePath, p.handler.Language(), root, src)
	fileNode := basetypes.PrepareFileNode(basetypes.FileNodeSpec{
		Name:     filePath,
		FilePath: filePath,
		EndLine:  int(root.EndPoint().Row) + 1,
		Language: p.handler.Language(),
		PkgName:  pkgName,
	}, pc)
	result.AddNode(fileNode)
	em := basetypes.NewNodeEmitter(root, filePath, fileNode.ID, p.handler.Language(), result)
	em.PkgName = pkgName
	em.Context = pc
	ctx := basetypes.NewHandlerCtx()

	// Step 2: P0 node extraction (language controls the flow).
	p.handler.ExtractNodes(src, &em, ctx)

	// Step 3: P2 post-processing (optional interfaces, dispatched by Pipeline).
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

	// Unified post-processing: first resolve in-file local binding endpoints, then fill empty
	// PkgName/QualName (consistent with LightweightPipeline).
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

// Language implements the basetypes.Extractor interface.
func (p *ExtractPipeline) Language() string { return p.handler.Language() }

// Extensions implements the basetypes.Extractor interface.
func (p *ExtractPipeline) Extensions() []string { return p.handler.Extensions() }

// Extract implements the basetypes.Extractor interface, forwarding to Run.
//
// Parameters:
//   - filePath is the current file path.
//   - src is the current file source code.
//   - pc is the read-only parser context; may be nil.
//
// Returns: the single-file extraction result, or a parse error.
func (p *ExtractPipeline) Extract(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	return p.Run(filePath, src, pc)
}

// Compile-time check: ensures ExtractPipeline fully implements the basetypes.Extractor interface.
var _ basetypes.Extractor = (*ExtractPipeline)(nil)
