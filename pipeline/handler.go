package pipeline

import (
	"fmt"
	"io"
	"time"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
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
//	StructuralProcessor = P2 structural facts (reads/writes, instantiation, and references)
//	BaseValueFlowProcessor = P2 bounded value flow (EdgeValueFlow/EdgeArgOf/EdgeReturnsTo)
//	FullValueFlowProcessor = P2 complex value propagation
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
	// by Pipeline), or P2 post-processing handled by the corresponding stage interfaces.
	ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// CapabilityProvider is an optional language capability contract. It keeps
// language-specific support declarations out of the mandatory NodeHandler API.
type CapabilityProvider interface {
	Capabilities() basetypes.LanguageCapabilities
}

// GrammarRouter is the multi-grammar routing interface.
// Languages like TypeScript (with dual grammars) implement this interface. Pipeline detects it
// before parsing and replaces the default grammar. The handler uses em.FilePath to select
// pre-compiled queries internally.
type GrammarRouter interface {
	GrammarFor(filePath string) *tsitter.Language
}

// ClosureProcessor is the P2 closure capture interface.
// Responsible for emitting KindClosure nodes and EdgeMemberOf/EdgeCaptures/EdgeSpawns edges.
type ClosureProcessor interface {
	ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FrameworkProcessor is the P2 framework-semantics detection interface.
// Responsible for emitting framework-specific edges for ORM/PubSub/Temporal/gRPC/SQL/DI/Web/Observability.
type FrameworkProcessor interface {
	ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// CallProcessor is the call-edge emission interface (split from Dataflow).
// Responsible for emitting function call edges, method call edges, and constructor call edges.
type CallProcessor interface {
	ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// SQLProcessor is the SQL query / call-site detection interface.
// Responsible for identifying inline SQL statements, Supabase RPC calls, and SQLAlchemy func call sites.
type SQLProcessor interface {
	ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// PubSubProcessor is the message-queue event detection interface.
// Responsible for emitting edges for Kafka/RabbitMQ pub/sub calls.
type PubSubProcessor interface {
	ProcessPubSub(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ObservabilityProcessor is the monitoring and telemetry detection interface.
// Responsible for emitting edges for Prometheus/OpenTelemetry monitoring calls.
type ObservabilityProcessor interface {
	ProcessObservability(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// RouteProcessor is the route registration detection interface.
// Responsible for emitting edges for framework route registrations (Gin/Express/Flask, etc.).
type RouteProcessor interface {
	ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// WebSocketProcessor is the WebSocket upgrade detection interface.
// Responsible for emitting edges for WebSocket handshake upgrade calls.
type WebSocketProcessor interface {
	ProcessWebSocket(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ConfigProcessor is the config key reference detection interface.
// Responsible for emitting edges for environment variable and config key reads.
type ConfigProcessor interface {
	ProcessConfigKeys(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FlagProcessor is the feature flag detection interface.
// Responsible for emitting edges for feature toggle and feature flag detection.
type FlagProcessor interface {
	ProcessFlags(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ExtractPipeline is the extraction pipeline and unified entry point.
// It implements the basetypes.Extractor interface.
//
// Per-language handler initialization is done directly in each handler's constructor or
// SetXxx methods — it does not flow through the pipeline, avoiding configuration-path
// delays and implicit contracts.
type ExtractPipeline struct {
	handler NodeHandler
	options ExtractOptions
}

// NewExtractPipeline creates an extraction pipeline.
func NewExtractPipeline(h NodeHandler) *ExtractPipeline {
	return &ExtractPipeline{handler: h, options: DefaultExtractOptions()}
}

// NewExtractPipelineWithOptions creates an extraction pipeline with stage options.
func NewExtractPipelineWithOptions(h NodeHandler, options ExtractOptions) *ExtractPipeline {
	return &ExtractPipeline{handler: h, options: cloneExtractOptions(options)}
}

// Close releases resources owned by the underlying language handler.
// Call Close only after all runs using this pipeline have completed.
func (p *ExtractPipeline) Close() error {
	if p == nil || p.handler == nil {
		return nil
	}
	if closer, ok := p.handler.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

// StageEnabled reports whether a stage is enabled for the pipeline.
func (p *ExtractPipeline) StageEnabled(stage StageID) bool {
	return p.options.StageEnabled(stage)
}

// SupportsStage reports whether the handler implements a stage.
func (p *ExtractPipeline) SupportsStage(stage StageID) bool {
	return p.supportsStage(stage)
}

// SupportedStages returns the handler's optional stages in pipeline order.
func (p *ExtractPipeline) SupportedStages() []StageID {
	stages := make([]StageID, 0, len(optionalStageIDs))
	for _, stage := range optionalStageIDs {
		if p.supportsStage(stage) {
			stages = append(stages, stage)
		}
	}
	return stages
}

// Capabilities returns the optional semantic capabilities declared by the
// language handler. A handler that does not implement CapabilityProvider has
// no declared optional capabilities.
func (p *ExtractPipeline) Capabilities() basetypes.LanguageCapabilities {
	if p == nil || p.handler == nil {
		return nil
	}
	provider, ok := p.handler.(CapabilityProvider)
	if !ok {
		return nil
	}
	return provider.Capabilities().Copy()
}

// SupportsCapability reports whether the language handler declares capability.
func (p *ExtractPipeline) SupportsCapability(capability basetypes.Capability) bool {
	return p.Capabilities().Has(capability)
}

func (p *ExtractPipeline) supportsStage(stage StageID) bool {
	descriptor, ok := stageDescriptorFor(stage)
	return ok && descriptor.supports(p.handler)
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
	filePath = basetypes.NormalizePhysicalPath(filePath)
	started := time.Now()
	lang := p.handler.Grammar()
	if gr, ok := p.handler.(GrammarRouter); ok {
		lang = gr.GrammarFor(filePath)
	}
	result := &basetypes.ExtractionResult{
		Quality: basetypes.NewFileQualitySummary(filePath, p.handler.Language()),
	}
	parseStarted := time.Now()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		if tree != nil {
			tree.Close()
		}
		elapsed := time.Since(parseStarted)
		result.Timing.Record(basetypes.StageParse, elapsed, 0, 0)
		result.Timing.Total = time.Since(started)
		result.Quality.AddStage(basetypes.StageReport{
			Stage: basetypes.StageParse, Status: basetypes.StageStatusFailed, Duration: elapsed,
			Diagnostics: []basetypes.StageDiagnostic{{Code: basetypes.DiagnosticExtractionFailed, Message: err.Error(), FilePath: filePath}},
		})
		return result, err
	}

	root := tree.RootNode()

	// Create file node + emitter. The caller owns the tree after a successful return;
	// all earlier error paths release it through the deferred cleanup below.
	parseTree := NewParseTree(tree, src, p.handler.Language())
	keepParseTree := false
	defer func() {
		if !keepParseTree {
			parseTree.Close()
		}
	}()
	result.Tree = parseTree
	parseElapsed := time.Since(parseStarted)
	parseReport := basetypes.StageReport{Stage: basetypes.StageParse, Status: basetypes.StageStatusSuccess, Duration: parseElapsed}
	if parseErrors := parseTree.CountParseErrors(); parseErrors > 0 {
		parseReport.Status = basetypes.StageStatusPartial
		parseReport.Diagnostics = []basetypes.StageDiagnostic{{
			Code: basetypes.DiagnosticParseError, Message: "syntax tree contains parse errors", FilePath: filePath, Count: parseErrors,
		}}
	}
	result.Timing.Record(basetypes.StageParse, parseElapsed, 0, 0)
	result.Quality.AddStage(parseReport)
	nodesStarted := time.Now()
	beforeNodes, beforeEdges := len(result.Nodes), len(result.Edges)
	pkgName := langutils.DerivePackageName(filePath, p.handler.Language(), root, src)
	fileNode := basetypes.PrepareFileNode(basetypes.FileNodeSpec{
		Name:     filePath,
		FilePath: filePath,
		EndLine:  int(root.EndPoint().Row) + 1,
		Language: p.handler.Language(),
		PkgName:  pkgName,
	}, pc)
	result.AddNode(fileNode)
	em := tsemitter.NewNodeEmitter(root, filePath, fileNode.ID, p.handler.Language(), result)
	em.PkgName = pkgName
	em.Context = pc
	ctx := basetypes.NewHandlerCtx()
	ctx.FullValueFlowMaxCandidates = p.options.MaxFullValueFlowCandidates
	ctx.FullValueFlowMaxComplexity = p.options.MaxFullValueFlowComplexity
	ctx.FullValueFlowMaxLoopDepth = p.options.MaxFullValueFlowLoopDepth
	for index, ownerID := range p.options.FullValueFlowCandidates {
		if p.options.MaxFullValueFlowCandidates > 0 && index >= p.options.MaxFullValueFlowCandidates {
			result.FullValueFlow.CandidateRejectedCount += len(p.options.FullValueFlowCandidates) - index
			result.FullValueFlow.CandidateBudgetHit = true
			break
		}
		if ownerID != "" {
			ctx.FullValueFlowCandidates[ownerID] = true
			if identity := basetypes.CallableIdentityFromID(ownerID); identity != "" {
				ctx.FullValueFlowCandidates[identity] = true
			}
		}
	}

	// Step 2: P0 node extraction (language controls the flow).
	p.handler.ExtractNodes(src, &em, ctx)
	// Build the shared file index after node extraction and before any optional stage.
	ctx.SetFuncRangeIndex(basetypes.BuildFuncRangeIndex(result))
	fileFactBuilder := basetypes.NewFileFactIndexBuilder(result, src, root)
	result.FileFactIndex = fileFactBuilder.View()
	ctx.SetFileFactIndex(result.FileFactIndex)
	applyFullValueFlowComplexityBudget(result, ctx)
	nodesElapsed := time.Since(nodesStarted)
	result.Timing.Record(basetypes.StageExtractNodes, nodesElapsed, len(result.Nodes), len(result.Edges))
	result.Quality.AddStage(basetypes.StageReport{
		Stage: basetypes.StageExtractNodes, Status: basetypes.StageStatusSuccess, Duration: nodesElapsed,
		NodesEmitted: len(result.Nodes) - beforeNodes, EdgesEmitted: len(result.Edges) - beforeEdges,
	})

	// Step 3: P2 post-processing is assembled once and executed in stage order.
	runStages(p.optionalStages(src, &em, ctx), &result.Timing, result, p.options, ctx)

	finalizeStarted := time.Now()
	finalizeNodes, finalizeEdges := len(result.Nodes), len(result.Edges)
	finalizeFailure := func(failure error) (*basetypes.ExtractionResult, error) {
		elapsed := time.Since(finalizeStarted)
		result.Timing.Record(basetypes.StageFinalize, elapsed, len(result.Nodes), len(result.Edges))
		result.Timing.Total = time.Since(started)
		result.Quality.AddStage(basetypes.StageReport{
			Stage: basetypes.StageFinalize, Status: basetypes.StageStatusFailed, Duration: elapsed,
			NodesEmitted: len(result.Nodes) - finalizeNodes, EdgesEmitted: len(result.Edges) - finalizeEdges,
			Diagnostics: []basetypes.StageDiagnostic{{Code: basetypes.DiagnosticExtractionFailed, Message: failure.Error(), FilePath: filePath}},
		})
		result.Tree = nil
		return result, failure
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
	basetypes.CanonicalizeNodeIDs(result)
	if err := basetypes.ValidateCanonicalNodeIDs(result); err != nil {
		return finalizeFailure(fmt.Errorf("pipeline: canonical node contract: %w", err))
	}
	langutils.MarkResolverOwnedUnresolvedEdges(result)
	graphrelations.NormalizeFrameworkMetadata(result)
	graphrelations.EnsureRouteProvides(result)
	result.DeduplicateEdges()
	if err := graphrelations.ValidateRouteEdgeContracts(result); err != nil {
		return finalizeFailure(fmt.Errorf("pipeline: route edge contract: %w", err))
	}
	if err := basetypes.ValidateEdgeSemanticContracts(result.Edges); err != nil {
		return finalizeFailure(fmt.Errorf("pipeline: edge semantic contract: %w", err))
	}
	var bindingErr error
	result.ImportBindingFacts, bindingErr = basetypes.NormalizeImportBindingFacts(result.ImportBindingFacts)
	if bindingErr != nil {
		return finalizeFailure(bindingErr)
	}
	fileFactBuilder.Rebuild(result, src)
	result.FileFactIndex = fileFactBuilder.Freeze(ctx.GetFlowFactBuilder(), result.ImportBindingFacts)
	ctx.SetFileFactIndex(result.FileFactIndex)
	finalizeElapsed := time.Since(finalizeStarted)
	result.Timing.Record(basetypes.StageFinalize, finalizeElapsed, len(result.Nodes), len(result.Edges))
	result.Quality.AddStage(basetypes.StageReport{
		Stage: basetypes.StageFinalize, Status: basetypes.StageStatusSuccess, Duration: finalizeElapsed,
		NodesEmitted: len(result.Nodes) - finalizeNodes, EdgesEmitted: len(result.Edges) - finalizeEdges,
	})
	result.Timing.Total = time.Since(started)
	result.Quality.Finalize()
	keepParseTree = true
	return result, nil
}

// applyFullValueFlowComplexityBudget removes selected owners that exceed configured limits.
func applyFullValueFlowComplexityBudget(result *basetypes.ExtractionResult, ctx *basetypes.HandlerCtx) {
	if result == nil || ctx == nil {
		return
	}
	if len(ctx.FullValueFlowCandidates) == 0 && (ctx.FullValueFlowMaxCandidates > 0 || ctx.FullValueFlowMaxComplexity > 0 || ctx.FullValueFlowMaxLoopDepth > 0) {
		candidates := result.Nodes
		if result.FileFactIndex != nil {
			candidates = result.FileFactIndex.Functions()
		}
		for _, node := range candidates {
			if node == nil || (node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod) {
				continue
			}
			if ctx.FullValueFlowMaxCandidates > 0 && len(ctx.FullValueFlowCandidates) >= ctx.FullValueFlowMaxCandidates {
				result.FullValueFlow.CandidateRejectedCount++
				result.FullValueFlow.CandidateBudgetHit = true
				continue
			}
			ctx.FullValueFlowCandidates[node.ID] = true
		}
	}
	if len(ctx.FullValueFlowCandidates) == 0 {
		return
	}
	result.FullValueFlow.CandidateCount = len(ctx.FullValueFlowCandidates) + result.FullValueFlow.CandidateRejectedCount
	for _, node := range result.Nodes {
		if node == nil || !ctx.FullValueFlowCandidates[node.ID] || node.Meta == nil {
			continue
		}
		if exceedsComplexityBudget(node.Meta, ctx.FullValueFlowMaxComplexity) || exceedsMetric(node.Meta[basetypes.MetaLoopDepth], ctx.FullValueFlowMaxLoopDepth) {
			delete(ctx.FullValueFlowCandidates, node.ID)
			result.FullValueFlow.ComplexityRejectedCount++
		}
	}
}

// exceedsComplexityBudget accepts both the short and canonical complexity metadata keys.
func exceedsComplexityBudget(meta map[string]any, limit int) bool {
	if len(meta) == 0 {
		return false
	}
	if exceedsMetric(meta[basetypes.MetaComplexity], limit) {
		return true
	}
	return exceedsMetric(meta[basetypes.MetaCyclomaticComplexity], limit)
}

// exceedsMetric reports whether a numeric metric exceeds a positive limit.
func exceedsMetric(value any, limit int) bool {
	if limit <= 0 {
		return false
	}
	switch metric := value.(type) {
	case int:
		return metric > limit
	case int64:
		return metric > int64(limit)
	case float64:
		return metric > float64(limit)
	default:
		return false
	}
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
