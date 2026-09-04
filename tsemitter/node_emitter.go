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
	Seen     map[string]bool          // File-local deduplication set.
	Root     *sitter.Node             // Root AST node of the current file.
	Context  *basetypes.ParserContext // Read-only parser context from the caller.
}

// NodeSpec describes the structured input used to construct a node.
type NodeSpec struct {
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
	BoundaryKind      basetypes.CallBoundaryKind
	SystemLayer       basetypes.SystemLayer
	Meta              map[string]any
	ArgCount          *basetypes.ArityRange
}

// EdgeSpec describes the structured input used to construct an edge.
type EdgeSpec struct {
	From               string
	To                 basetypes.ToNode
	Kind               basetypes.EdgeKind
	TargetModuleClass  basetypes.ModuleClass
	ResolutionState    basetypes.ResolutionState
	TargetRelation     basetypes.TargetRelation
	ResolutionEvidence basetypes.ResolutionEvidence
	BoundaryKind       basetypes.CallBoundaryKind
	// SourceFile overrides the emitter file path for cross-file derived edges.
	SourceFile string
	Line       int
	ArgCount   *basetypes.ArityRange
	Origin     string
	CrossRepo  bool
	Vias       []string
	Alias      string
	Meta       map[string]any
}

// NewNodeEmitter creates an emitter and automatically prepares file-level emission state.
func NewNodeEmitter(root *sitter.Node, filePath, fileID, language string, result *basetypes.ExtractionResult) *NodeEmitter {
	filePath = basetypes.NormalizePhysicalPath(filePath)
	fileID = basetypes.NormalizePhysicalPath(fileID)
	return &NodeEmitter{
		Root:     root,
		FilePath: filePath,
		FileID:   fileID,
		Language: language,
		Result:   result,
		Seen:     make(map[string]bool),
	}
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
		BoundaryKind:      spec.BoundaryKind,
		SystemLayer:       spec.SystemLayer,
	}
	promoteImportNodeClassification(node)
	basetypes.ApplyParserContextToNode(node, e.Context)
	if spec.ID != "" {
		node.ID = spec.ID
	} else {
		node.InitNodeID()
	}
	node.UpdateQualName(spec.Name, spec.Kind)
	return node
}

// Edge constructs an edge of any kind but does not append it to the result set.
// spec describes the edge fact, and the returned edge includes the applied parser context.
func (e *NodeEmitter) Edge(spec EdgeSpec) *basetypes.Edge {
	if spec.To.Language == "" {
		spec.To.Language = e.Language
	}
	basetypes.ApplyParserContextToToNode(&spec.To, e.Context)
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
	edge := &basetypes.Edge{
		From:               spec.From,
		To:                 spec.To.ToNodeID(),
		Kind:               spec.Kind,
		TargetModuleClass:  spec.TargetModuleClass,
		ResolutionState:    spec.ResolutionState,
		TargetRelation:     spec.TargetRelation,
		ResolutionEvidence: spec.ResolutionEvidence,
		BoundaryKind:       spec.BoundaryKind,
		SourceFile:         sourceFile,
		Line:               spec.Line,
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
	basetypes.ApplyParserContextToEdge(edge, e.Context)
	return edge
}

// PrepareNode fills default fields on a prebuilt node without appending it to the result set.
// node is updated in place and returned. Nil input returns nil.
func (e *NodeEmitter) PrepareNode(node *basetypes.Node) *basetypes.Node {
	if node == nil {
		return nil
	}
	if node.PkgName == "" {
		node.PkgName = e.PkgName
	}
	if node.Language == "" {
		node.Language = e.Language
	}
	if node.FilePath == "" {
		node.FilePath = e.FilePath
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	promoteImportNodeClassification(node)
	basetypes.ApplyParserContextToNode(node, e.Context)
	node.InitNodeID()
	node.UpdateQualName(node.Name, node.Kind)
	return node
}

// PrepareEdge fills default fields on a prebuilt edge without appending it to the result set.
// edge is updated in place and returned. Nil input returns nil.
func (e *NodeEmitter) PrepareEdge(edge *basetypes.Edge) *basetypes.Edge {
	if edge == nil {
		return nil
	}
	if edge.SourceFile == "" {
		edge.SourceFile = e.FilePath
	}
	if target := basetypes.ToNodeFromID(edge.To); target.NodeKind != "" {
		edge.To = target.ToNodeID()
	}
	basetypes.ApplyParserContextToEdge(edge, e.Context)
	clearImportEdgeClassificationMeta(edge)
	return edge
}

// promoteImportNodeClassification promotes temporary import metadata into typed fields.
// Implemented in basetypes to keep Edge/Node helpers
// in the pure constants package; NodeEmitter calls it here.
func promoteImportNodeClassification(node *basetypes.Node) {
	basetypes.PromoteImportNodeClassification(node)
}

// clearImportEdgeClassificationMeta removes mirrored classification metadata from import edges.
// Implemented in basetypes (ClearImportClassificationMeta).
func clearImportEdgeClassificationMeta(edge *basetypes.Edge) {
	basetypes.ClearImportClassificationMeta(edge)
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
