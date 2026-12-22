// Package emit provides the NodeEmitter helper for language extractors.
//
// NodeEmitter depends on the tree-sitter AST (tsitter.Node), so it lives in
// this separate package to keep basetypes free of the transitive CGO
// dependency. basetypes remains a pure constants/types package that downstream
// packages (including mgsast's graphprov) can import without requiring a C
// toolchain.
package tsemitter

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
)

// NodeEmitter is a helper for emitting nodes and edges, removing duplicated node
// construction and edge creation code from language extractors.
// Usage: create a NodeEmitter in each language Extract() flow and pass it to emitXxx helpers.
type NodeEmitter struct {
	// missingValueReads belongs to one file extraction shared by its traversal adapters.
	missingValueReads map[string]bool
	FilePath          string // Current file path.
	FileID            string // File node ID.
	Language          string // Language identifier, such as "go", "python", or "csharp".
	PkgName           string // Code-level package name, set by the language extractor in ExtractNodes.
	Result            *basetypes.ExtractionResult
	Seen              map[string]bool // File-local deduplication set.
	Root              *sitter.Node    // Root AST node of the current file.
	context           *basetypes.ParserContext
	valueFlowState    *valueflow.State
	AsyncBindingLimit int
}

// NodeEmitterConfig contains immutable construction inputs for NodeEmitter.
type NodeEmitterConfig struct {
	AsyncBindingLimit int
	ValueFlowState    *valueflow.State
	Root              *sitter.Node
	FilePath          string
	FileID            string
	Language          string
	Result            *basetypes.ExtractionResult
	Context           *basetypes.ParserContext
}

// NodeSpec describes the structured input used to construct a node.
type NodeSpec struct {
	// OwnedByCurrentModule marks an object defined by this module, not a referenced resource.
	OwnedByCurrentModule bool
	// ID preserves a precomputed canonical or unresolved node identity when required.
	ID                string
	Kind              basetypes.NodeKind
	Name              string
	FilePath          string
	Language          string
	PkgName           string
	QualName          string
	StartLine         int
	StartCol          int
	EndLine           int
	EndCol            int
	TypeName          string
	Ecosys            string
	Version           string
	ModuleClass       basetypes.ModuleClass
	ResolutionState   basetypes.ResolutionState
	DeclarationOrigin basetypes.DeclarationOrigin
	CallBoundaryKind  basetypes.CallBoundaryKind
	SystemLayer       basetypes.SystemLayer
	AccessScopes      []basetypes.AccessScopeFact
	AccessScopeState  basetypes.AccessScopeState
	Meta              map[string]any
	ArgCount          *basetypes.ArityRange
}

// EdgeSpec describes the structured input used to construct an edge.
type EdgeSpec struct {
	From string
	To   basetypes.ToNode
	Kind basetypes.EdgeKind
	// Classification carries the complete target classification known before construction.
	Classification basetypes.TargetClassification
	// SourceFile overrides the emitter file path for cross-file derived edges.
	SourceFile string
	// SourceNode identifies the AST occurrence that emitted the relation.
	SourceNode *sitter.Node
	Line       int
	SourceCol  int
	ArgCount   *basetypes.ArityRange
	Origin     string
	CrossRepo  bool
	Vias       []string
	Alias      string
	Meta       map[string]any
}

// NewNodeEmitter creates an emitter and automatically prepares file-level emission state.
func NewNodeEmitter(config NodeEmitterConfig) *NodeEmitter {
	asyncLimit := config.AsyncBindingLimit
	if asyncLimit <= 0 {
		asyncLimit = basetypes.DefaultMaxAsyncBindings
	}
	filePath := basetypes.NormalizePhysicalPath(config.FilePath)
	// FileID is an encoded identity; its namespace and symbol fields are not paths.
	fileID := config.FileID
	return &NodeEmitter{
		missingValueReads: make(map[string]bool),
		Root:              config.Root,
		FilePath:          filePath,
		FileID:            fileID,
		Language:          config.Language,
		Result:            config.Result,
		Seen:              make(map[string]bool),
		context:           basetypes.CloneParserContext(config.Context),
		valueFlowState:    config.ValueFlowState,
		AsyncBindingLimit: asyncLimit,
	}
}

// ToNodeID applies the emitter context and returns the canonical target identity.
func (e *NodeEmitter) ToNodeID(target basetypes.ToNode) string {
	if e == nil {
		return target.ToNodeID()
	}
	basetypes.ApplyParserContextToToNode(&target, e.context)
	return target.ToNodeID()
}

// ScopeID returns the immutable parser scope attached to the emitter.
func (e *NodeEmitter) ScopeID() string {
	if e == nil || e.context == nil || e.context.Workspace == nil {
		return ""
	}
	return e.context.Workspace.ScopeID
}

// ImportName returns the configured local name for an import path.
func (e *NodeEmitter) ImportName(importPath string) (string, bool) {
	if e == nil || e.context == nil {
		return "", false
	}
	return e.context.ImportName(importPath)
}

// RuntimeEnvironment returns the explicit module runtime evidence.
func (e *NodeEmitter) RuntimeEnvironment() basetypes.RuntimeEnvironment {
	if e == nil || e.context == nil || e.context.Module == nil {
		return ""
	}
	return e.context.Module.RuntimeEnvironment
}

// RustCrateName returns the Cargo crate name for the current source file.
func (e *NodeEmitter) RustCrateName() string {
	if e == nil || e.context == nil || e.context.Module == nil {
		return ""
	}
	return e.context.Module.RustCrateName
}

// RustCrateTargetID returns the resolved target identity for the current source file.
func (e *NodeEmitter) RustCrateTargetID() string {
	if e == nil || e.context == nil || e.context.Module == nil {
		return ""
	}
	return e.context.Module.RustCrateTargetID
}

// RustCrateTargetState returns target ownership evidence for the current source file.
func (e *NodeEmitter) RustCrateTargetState() basetypes.RustCrateTargetState {
	if e == nil || e.context == nil || e.context.Module == nil {
		return ""
	}
	return e.context.Module.RustCrateTargetState
}

// Node constructs a node object but does not append it to the result set.
// spec provides the node input fields, and the returned node includes default context and ID values.
func (e *NodeEmitter) Node(spec NodeSpec) *basetypes.Node {
	filePath := e.FilePath
	if spec.FilePath != "" {
		filePath = basetypes.NormalizePhysicalPath(spec.FilePath)
	}
	language := e.Language
	if spec.Language != "" {
		language = spec.Language
	}
	pkgName := e.PkgName
	if spec.PkgName != "" {
		pkgName = spec.PkgName
	}
	node := &basetypes.Node{
		Kind:              spec.Kind,
		Name:              spec.Name,
		FilePath:          filePath,
		StartLine:         spec.StartLine,
		StartCol:          spec.StartCol,
		EndLine:           spec.EndLine,
		EndCol:            spec.EndCol,
		Language:          language,
		Meta:              spec.Meta,
		ArgCount:          spec.ArgCount,
		PkgName:           pkgName,
		QualName:          spec.QualName,
		TypeName:          spec.TypeName,
		Ecosys:            spec.Ecosys,
		Version:           spec.Version,
		ModuleClass:       spec.ModuleClass,
		ResolutionState:   spec.ResolutionState,
		DeclarationOrigin: spec.DeclarationOrigin,
		CallBoundaryKind:  spec.CallBoundaryKind,
		SystemLayer:       spec.SystemLayer,
		AccessScopes:      append([]basetypes.AccessScopeFact(nil), spec.AccessScopes...),
		AccessScopeState:  spec.AccessScopeState,
	}
	if node.Meta == nil {
		node.Meta = make(map[string]any)
	}
	basetypes.ApplyParserContextToNode(node, e.context)
	if spec.OwnedByCurrentModule {
		basetypes.ApplyCurrentModuleOwnership(node, e.context)
	}
	// C++ extractors supply complete native paths, including namespace-qualified owners.
	if node.Language != basetypes.LanguageCpp || spec.QualName == "" {
		node.UpdateQualName(spec.Name, spec.Kind)
	}
	if spec.ID != "" {
		node.ID = spec.ID
	} else {
		node.InitNodeID()
	}
	return node
}

// Edge constructs an edge of any kind but does not append it to the result set.
// spec describes the edge fact, and the returned edge includes the applied parser context.
func (e *NodeEmitter) Edge(spec EdgeSpec) *basetypes.Edge {
	if spec.To.Language == "" {
		spec.To.Language = e.Language
	}
	basetypes.ApplyParserContextToToNode(&spec.To, e.context)
	origin := basetypes.OriginASTResolved
	meta := map[string]any(nil)
	if !spec.To.IsResolved {
		origin = basetypes.OriginASTInferredFallback
		meta = map[string]any{
			basetypes.MetaSynthetic:      true,
			basetypes.MetaResolverReason: basetypes.ResolverReasonUnresolvedTarget,
		}
	}
	if len(spec.Meta) > 0 {
		if meta == nil {
			meta = make(map[string]any, len(spec.Meta))
		}
		for key, value := range spec.Meta {
			meta[key] = value
		}
	}
	sourceFile := e.FilePath
	if spec.SourceFile != "" {
		sourceFile = basetypes.NormalizePhysicalPath(spec.SourceFile)
	}
	sourceCol := spec.SourceCol
	line := spec.Line
	if spec.SourceNode != nil {
		line = int(spec.SourceNode.StartPoint().Row) + 1
		sourceCol = basetypes.SourceColumnFromTreeSitterColumn(spec.SourceNode.StartPoint().Column)
	} else if sourceCol == 0 && spec.Kind != basetypes.EdgeCalls && spec.To.FilePath == sourceFile && spec.To.StartLine == line {
		// Declaration relations share the target declaration occurrence. Calls and
		// calls must always provide their independent source occurrence.
		sourceCol = spec.To.StartCol
	}
	edge := &basetypes.Edge{
		From:               spec.From,
		To:                 spec.To.ToNodeID(),
		Kind:               spec.Kind,
		TargetModuleClass:  spec.Classification.ModuleClass,
		ResolutionState:    spec.Classification.State,
		TargetRelation:     spec.Classification.Relation,
		ResolutionEvidence: spec.Classification.Evidence,
		CallBoundaryKind:   spec.Classification.Boundary,
		SourceFile:         sourceFile,
		Line:               line,
		SourceCol:          sourceCol,
		ArgCount:           spec.ArgCount,
		Origin:             origin,
		CrossRepo:          spec.CrossRepo,
		Alias:              spec.Alias,
		Meta:               meta,
	}
	if spec.Origin != "" {
		edge.Origin = spec.Origin
	}
	if edge.ArgCount == nil {
		edge.ArgCount = spec.To.ArgCount
	}
	edge.Vias = append([]string(nil), spec.Vias...)
	applyCallSourceSpan(edge, spec.SourceNode)
	basetypes.ApplyParserContextToEdge(edge, e.context)
	basetypes.EnsureCallSiteIdentity(edge)
	edge.Origin = basetypes.ReturnBindingOrigin(edge)
	return edge
}

// InvocationIdentity returns the same callsite and exact occurrence identity
// used by an emitted call edge. Call facts use it before materialization so
// argument and return bindings retain identity even when same-name calls share
// a source start position.
func (e *NodeEmitter) InvocationIdentity(caller string, callee basetypes.ToNode, callNode *sitter.Node) (string, string) {
	if e == nil || callNode == nil {
		return "", ""
	}
	line := basetypes.SourceLineFromTreeSitterRow(callNode.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(callNode.StartPoint().Column)
	call := e.Edge(EdgeSpec{From: caller, To: callee, Kind: basetypes.EdgeCalls, SourceNode: callNode, Line: line, SourceCol: column})
	if call == nil || call.Meta == nil {
		return "", ""
	}
	siteID, _ := call.Meta[basetypes.MetaCallSiteID].(string)
	occurrenceID, _ := call.Meta[basetypes.MetaOccurrenceID].(string)
	return siteID, occurrenceID
}

// NormalizeInvocationBindingOccurrences aligns argument and return bindings with
// exact call occurrences after all parser stages have emitted their call edges.
// Bindings can be emitted before their calls, so matching only in Edge misses
// valid identities; this pass repairs only unambiguous target matches.
func (e *NodeEmitter) NormalizeInvocationBindingOccurrences() {
	if e == nil || e.Result == nil {
		return
	}
	callsBySite := make(map[invocationBindingSite][]*basetypes.Edge)
	for _, call := range e.Result.Edges {
		if call == nil || call.Kind != basetypes.EdgeCalls {
			continue
		}
		siteID, _ := call.Meta[basetypes.MetaCallSiteID].(string)
		if siteID == "" {
			continue
		}
		key := invocationBindingSite{caller: call.From, sourceFile: call.SourceFile, line: call.Line, sourceCol: call.SourceCol, siteID: siteID}
		callsBySite[key] = append(callsBySite[key], call)
	}

	for _, edge := range e.Result.Edges {
		if edge == nil || (edge.Kind != basetypes.EdgeArgOf && edge.Kind != basetypes.EdgeReturnsTo) {
			continue
		}
		siteID, _ := edge.Meta[basetypes.MetaCallSiteID].(string)
		caller, _ := edge.Meta[basetypes.MetaCallerCallable].(string)
		occurrence, _ := edge.Meta[basetypes.MetaOccurrenceID].(string)
		if siteID == "" || caller == "" || occurrence != siteID+"\x00occurrence:0" {
			continue
		}
		key := invocationBindingSite{caller: caller, sourceFile: edge.SourceFile, line: edge.Line, sourceCol: edge.SourceCol, siteID: siteID}
		selected, ordinal := "", 0
		for _, call := range callsBySite[key] {
			if !callMatchesBindingTarget(call, invocationBindingTargets(edge, caller)) {
				continue
			}
			candidate, _ := call.Meta[basetypes.MetaOccurrenceID].(string)
			if candidate == "" || candidate == siteID+"\x00occurrence:0" {
				continue
			}
			if selected != "" && selected != candidate {
				selected = ""
				break
			}
			selected = candidate
			ordinal, _ = call.Meta[basetypes.MetaOccurrenceOrdinal].(int)
		}
		if selected != "" {
			edge.Meta[basetypes.MetaOccurrenceID] = selected
			edge.Meta[basetypes.MetaOccurrenceOrdinal] = ordinal
		}
	}
}

type invocationBindingSite struct {
	caller     string
	sourceFile string
	line       int
	sourceCol  int
	siteID     string
}

// invocationBindingTargets retains both explicit callee metadata and the
// callable endpoint; some extractors encode those identities at different precision.
func invocationBindingTargets(edge *basetypes.Edge, caller string) []string {
	if edge == nil {
		return nil
	}
	targets := make([]string, 0, 2)
	if target, _ := edge.Meta[basetypes.MetaCalleeTarget].(string); target != "" {
		targets = append(targets, target)
	}
	if edge.Kind == basetypes.EdgeArgOf && edge.To != "" {
		targets = append(targets, edge.To)
	}
	if edge.Kind == basetypes.EdgeReturnsTo && edge.From != "" && edge.From != caller {
		targets = append(targets, edge.From)
	}
	return targets
}

func callMatchesBindingTarget(call *basetypes.Edge, targets []string) bool {
	for _, target := range targets {
		if target == call.To || basetypes.UnresolvedCallTargetMatches(target, call.To) ||
			basetypes.UnresolvedCallTargetMatches(call.To, target) || sameUnresolvedInvocationTarget(target, call.To) {
			return true
		}
	}
	return false
}

// sameUnresolvedInvocationTarget correlates two parser placeholders for the
// same callable at one already-matched callsite. It is intentionally limited
// to identities with the same kind and symbol and no conflicting known scope.
func sameUnresolvedInvocationTarget(leftID, rightID string) bool {
	if !basetypes.IsUnresolvedTarget(leftID) {
		return false
	}
	left, right := basetypes.ToNodeFromID(leftID), basetypes.ToNodeFromID(rightID)
	if left.NodeKind == "" || !compatibleInvocationCallableKind(left.NodeKind, right.NodeKind) || left.SymbolName() == "" || left.SymbolName() != right.SymbolName() {
		return false
	}
	return compatibleInvocationField(left.PkgName, right.PkgName) &&
		compatibleInvocationField(left.Language, right.Language) &&
		compatibleInvocationField(left.TypeName, right.TypeName) &&
		compatibleInvocationField(left.ScopeID, right.ScopeID)
}

func compatibleInvocationCallableKind(left, right basetypes.NodeKind) bool {
	if left == right {
		return true
	}
	return left == basetypes.KindFunction && right == basetypes.KindMethod ||
		left == basetypes.KindMethod && right == basetypes.KindFunction
}

func compatibleInvocationField(left, right string) bool {
	return left == "" || right == "" || left == "*" || right == "*" || left == right
}

// applyCallSourceSpan preserves the exact original AST occurrence without changing call identity.
func applyCallSourceSpan(edge *basetypes.Edge, node *sitter.Node) {
	if edge.Kind != basetypes.EdgeCalls || node == nil {
		return
	}
	span := basetypes.SyntaxFact{
		Type: node.Type(), StartByte: node.StartByte(), EndByte: node.EndByte(),
		StartLine: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row),
		StartCol:  basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		EndLine:   basetypes.SourceLineFromTreeSitterRow(node.EndPoint().Row),
		EndCol:    basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column),
	}
	if metadata, ok := basetypes.CallSourceSpanMetadata(span); ok {
		if edge.Meta == nil {
			edge.Meta = make(map[string]any)
		}
		edge.Meta[basetypes.MetaCallSourceSpan] = metadata
	}
}

// DupeKey builds a file-local deduplication key in the form filePath::name.
func (e *NodeEmitter) DupeKey(name string) string {
	return e.FilePath + "::" + name
}

// TryAdd attempts to add a key to the dedup set and returns false if it already exists.
// Usage:
//
//	if !em.TryAdd(em.DupeKey(name)) { return }
func (e *NodeEmitter) TryAdd(key string) bool {
	if e.Seen[key] {
		return false
	}
	e.Seen[key] = true
	return true
}

// TryAddID deduplicates by string ID.
func (e *NodeEmitter) TryAddID(id string) bool {
	return e.TryAdd(id)
}

// FindNodeID looks up a matching node ID from nodes already emitted for the current file.
func (e *NodeEmitter) FindNodeID(kind basetypes.NodeKind, name string) string {
	for _, n := range e.Result.Nodes {
		if n.Kind == kind && n.Name == name && n.FilePath == e.FilePath {
			return n.ID
		}
	}
	return ""
}

// HasNode reports whether a node with the given ID already exists.
func (e *NodeEmitter) HasNode(id string) bool {
	for _, n := range e.Result.Nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

// SetFileMeta records a parser-owned fact on the already-emitted file node.
// Facts describe syntax observed in the file; semantic consumers derive their
// own classifications from them later.
func (e *NodeEmitter) SetFileMeta(key string, value any) {
	if e == nil || e.Result == nil || e.FileID == "" || key == "" {
		return
	}
	for _, node := range e.Result.Nodes {
		if node == nil || node.ID != e.FileID {
			continue
		}
		if node.Meta == nil {
			node.Meta = make(map[string]any)
		}
		node.Meta[key] = value
		return
	}
}
