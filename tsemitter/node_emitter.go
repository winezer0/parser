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
	Kind      basetypes.NodeKind
	Name      string
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
	TypeName  string
	Meta      map[string]any
	ArgCount  *basetypes.ArityRange
}

// EdgeSpec describes the structured input used to construct an edge.
type EdgeSpec struct {
	From string
	To   basetypes.ToNode
	Kind basetypes.EdgeKind
	Line int
	Vias []string
}

// NewNodeEmitter creates an emitter and automatically prepares file-level emission state.
func NewNodeEmitter(root *sitter.Node, filePath, fileID, language string, result *basetypes.ExtractionResult) NodeEmitter {
	filePath = basetypes.NormalizePhysicalPath(filePath)
	fileID = basetypes.NormalizePhysicalPath(fileID)
	return NodeEmitter{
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
	toNode := basetypes.ToNode{
		FilePath:   e.FilePath,
		Name:       spec.Name,
		NodeKind:   spec.Kind,
		StartLine:  spec.StartLine,
		StartCol:   spec.StartCol,
		PkgName:    e.PkgName,
		TypeName:   spec.TypeName,
		ArgCount:   spec.ArgCount,
		IsResolved: true,
	}
	id := basetypes.ToNodeIDWithContext(toNode, e.Context)
	node := &basetypes.Node{
		ID:        id,
		Kind:      spec.Kind,
		Name:      spec.Name,
		FilePath:  e.FilePath,
		StartLine: spec.StartLine,
		StartCol:  spec.StartCol,
		EndLine:   spec.EndLine,
		EndCol:    spec.EndCol,
		Language:  e.Language,
		Meta:      spec.Meta,
		ArgCount:  spec.ArgCount,
		PkgName:   e.PkgName,
		TypeName:  spec.TypeName,
	}
	basetypes.ApplyParserContextToNode(node, e.Context)
	node.UpdateQualName(spec.Name, spec.Kind)
	return node
}

// Edge constructs an edge of any kind but does not append it to the result set.
// spec describes the edge fact, and the returned edge includes the applied parser context.
func (e *NodeEmitter) Edge(spec EdgeSpec) *basetypes.Edge {
	basetypes.ApplyParserContextToToNode(&spec.To, e.Context)
	edge := basetypes.MakeEdge(spec.From, spec.To, spec.Kind, e.FilePath, spec.Line)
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
	if node.ID == "" {
		toNode := basetypes.ToNode{
			FilePath:   node.FilePath,
			Name:       node.Name,
			NodeKind:   node.Kind,
			StartLine:  node.StartLine,
			StartCol:   node.StartCol,
			PkgName:    node.PkgName,
			TypeName:   node.TypeName,
			ArgCount:   node.ArgCount,
			Language:   node.Language,
			IsResolved: true,
		}
		node.ID = basetypes.ToNodeIDWithContext(toNode, e.Context)
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	promoteImportNodeSource(node)
	basetypes.ApplyParserContextToNode(node, e.Context)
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
	clearImportEdgeSourceMeta(edge)
	return edge
}

// promoteImportNodeSource promotes temporary import metadata into Node.Source.
// Implemented in basetypes (PromoteImportNodeSource) to keep Edge/Node helpers
// in the pure constants package; NodeEmitter calls it here.
func promoteImportNodeSource(node *basetypes.Node) {
	basetypes.PromoteImportNodeSource(node)
}

// clearImportEdgeSourceMeta removes mirrored source metadata from import edges.
// Implemented in basetypes (ClearImportEdgeSourceMeta).
func clearImportEdgeSourceMeta(edge *basetypes.Edge) {
	basetypes.ClearImportEdgeSourceMeta(edge)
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
	key := id
	if e.Seen[key] {
		return false
	}
	e.Seen[key] = true
	return true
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
