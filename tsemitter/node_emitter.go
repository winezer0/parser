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
	"github.com/winezer0/parser/modelutils/importclassification"
	sitter "github.com/winezer0/parser/tsitter"
)

// NodeEmitter is a helper for emitting nodes and edges, removing duplicated node
// construction and edge creation code from language extractors.
// Usage: create a NodeEmitter in each language Extract() flow and pass it to emitXxx helpers.
type NodeEmitter struct {
	FilePath string // Current file path.
	FileID   string // File node ID.
	Language string // Language identifier, such as "go", "python", or "csharp".
	PkgName  string // Code-level package name, set by the language extractor in ExtractNodes.
	Result   *basetypes.ExtractionResult
	Seen     map[string]bool // File-local deduplication set.
	Root     *sitter.Node    // Root AST node of the current file.
	context  *basetypes.ParserContext
}

// NodeEmitterConfig contains immutable construction inputs for NodeEmitter.
type NodeEmitterConfig struct {
	Root     *sitter.Node
	FilePath string
	FileID   string
	Language string
	Result   *basetypes.ExtractionResult
	Context  *basetypes.ParserContext
}

// NodeSpec describes the structured input used to construct a node.
type NodeSpec struct {
	// ID preserves a precomputed canonical or unresolved node identity when required.
	ID                  string
	Kind                basetypes.NodeKind
	Name                string
	FilePath            string
	Language            string
	PkgName             string
	QualName            string
	StartLine           int
	StartCol            int
	EndLine             int
	EndCol              int
	TypeName            string
	Ecosys              string
	Version             string
	ModuleClass         basetypes.ModuleClass
	ResolutionState     basetypes.ResolutionState
	DeclarationOrigin   basetypes.DeclarationOrigin
	BoundaryKind        basetypes.CallBoundaryKind
	SystemLayer         basetypes.SystemLayer
	AccessBoundaries    []basetypes.AccessBoundaryFact
	AccessBoundaryState basetypes.AccessBoundaryState
	Meta                map[string]any
	ArgCount            *basetypes.ArityRange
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
	filePath := basetypes.NormalizePhysicalPath(config.FilePath)
	fileID := basetypes.NormalizePhysicalPath(config.FileID)
	return &NodeEmitter{
		Root:     config.Root,
		FilePath: filePath,
		FileID:   fileID,
		Language: config.Language,
		Result:   config.Result,
		Seen:     make(map[string]bool),
		context:  basetypes.CloneParserContext(config.Context),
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
	if e == nil || e.context == nil {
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
		Kind:                spec.Kind,
		Name:                spec.Name,
		FilePath:            filePath,
		StartLine:           spec.StartLine,
		StartCol:            spec.StartCol,
		EndLine:             spec.EndLine,
		EndCol:              spec.EndCol,
		Language:            language,
		Meta:                spec.Meta,
		ArgCount:            spec.ArgCount,
		PkgName:             pkgName,
		QualName:            spec.QualName,
		TypeName:            spec.TypeName,
		Ecosys:              spec.Ecosys,
		Version:             spec.Version,
		ModuleClass:         spec.ModuleClass,
		ResolutionState:     spec.ResolutionState,
		DeclarationOrigin:   spec.DeclarationOrigin,
		BoundaryKind:        spec.BoundaryKind,
		SystemLayer:         spec.SystemLayer,
		AccessBoundaries:    append([]basetypes.AccessBoundaryFact(nil), spec.AccessBoundaries...),
		AccessBoundaryState: spec.AccessBoundaryState,
	}
	if node.Meta == nil {
		node.Meta = make(map[string]any)
	}
	promoteImportNodeClassification(node)
	basetypes.ApplyParserContextToNode(node, e.context)
	node.UpdateQualName(spec.Name, spec.Kind)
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
		sourceCol = int(spec.SourceNode.StartPoint().Column)
	} else if sourceCol == 0 && spec.Kind != basetypes.EdgeCalls && spec.Kind != basetypes.EdgeImports && spec.To.FilePath == sourceFile && spec.To.StartLine == line {
		// Declaration relations share the target declaration occurrence. Calls and
		// imports must always provide their independent source occurrence.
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
		BoundaryKind:       spec.Classification.Boundary,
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
	basetypes.ApplyParserContextToEdge(edge, e.context)
	clearImportEdgeClassificationMeta(edge)
	return edge
}

// promoteImportNodeClassification promotes temporary import metadata into typed fields.
// Implemented in basetypes to keep Edge/Node helpers
// in the pure constants package; NodeEmitter calls it here.
func promoteImportNodeClassification(node *basetypes.Node) {
	importclassification.PromoteNode(node)
}

// clearImportEdgeClassificationMeta removes mirrored classification metadata from import edges.
// Import classification metadata is cleared at the emitter boundary.
func clearImportEdgeClassificationMeta(edge *basetypes.Edge) {
	importclassification.ClearMeta(edge)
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
