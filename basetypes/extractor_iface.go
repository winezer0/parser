package basetypes

// Extractor defines the code extractor interface for parsing a single source file into graph nodes and related edges.
// Only implement facts that support cross-file linking. Do not guess cross-file relationships.
type Extractor interface {
	// Language returns the programming language handled by the current extractor.
	Language() string
	// Extensions returns the matching rules for the language, such as file suffixes or specific file names.
	Extensions() []string
	// Extract parses a file and returns extracted nodes, edges, and related results.
	Extract(filePath string, src []byte, pc *ParserContext) (*ExtractionResult, error)
}

// ConstValue stores the persisted literal value data for a single constant.
// It includes the constant node ID, the owning file path used for file-level cleanup, and the raw literal text.
type ConstValue struct {
	NodeID   string // Unique constant node ID.
	FilePath string // File path that contains the constant.
	Value    string // Constant literal text.
}

// ImportBindingFact is the parser-owned representation of one import binding.
// It intentionally does not depend on graph storage types; the indexer maps it
// to graph_store.ImportBinding before persistence.
type ImportBindingFact struct {
	ImportPath       string
	LocalName        string
	ImportedName     string
	StartLine        int
	StartCol         int
	BindingOrdinal   int
	BindingKind      string
	ResolutionSource string
	Confidence       string
}

// ExtractionResult is the single-file extraction result container.
// It stores parsed graph nodes, relationship edges, and an optional parse tree handle.
//
// Rule notes:
// When Tree is not nil, the indexer must release the parse tree resource only after all later processing for the file completes.
// If later processing no longer depends on the syntax tree, the extractor may leave Tree nil and close the tree internally.
// In that case, the flow automatically falls back to the regex-based compatibility path.
type ExtractionResult struct {
	Nodes []*Node         // Parsed graph nodes.
	Edges []*Edge         // Relationship edges between nodes.
	Tree  ParseTreeHandle // Associated parse tree handle. Optional interface type with the concrete implementation provided by the pipeline package.
	// FuncRangeIndex caches function and method ranges for this file.
	FuncRangeIndex *FuncRangeIndex
	// FileAnalysisIndex stores the read-only file-level lookup tables built after node extraction.
	FileAnalysisIndex *FileAnalysisIndex
	// FileFactIndex is the unified read-only view over file-scoped parser facts.
	// FileAnalysisIndex remains as the structural-index compatibility field.
	FileFactIndex *FileFactIndex
	// Timing contains the immutable execution report for this extraction.
	Timing ExtractionTiming
	// FullValueFlow contains bounded-work counters for the optional full-flow stage.
	FullValueFlow FullValueFlowStats

	// ConstValues stores the literal values of all constant nodes with KindConstant.
	// It only records constants whose right-hand side is a string or numeric literal.
	// The indexer persists these entries into a queryable constant-value side table rather than the gob metadata block.
	// The key is the constant node ID. If the current language or file has no literal constants, this slice is empty.
	ConstValues []*ConstValue
	// ImportBindingFacts contains structured import bindings for resolver
	// persistence. It is the canonical parser output; Edge.Meta is not used
	// for multi-binding persistence.
	ImportBindingFacts     []ImportBindingFact
	nodeIndex              map[string]*Node
	edgeIndex              map[string]*Edge
	fullValueFlowEdgeLimit int
	fullValueFlowEdgeCount int
	fullValueFlowBudgetHit bool
	fullValueFlowRejected  int
}

// AddImportBindingFact appends one parser-owned import binding fact.
func (r *ExtractionResult) AddImportBindingFact(fact ImportBindingFact) {
	if r == nil {
		return
	}
	r.ImportBindingFacts = append(r.ImportBindingFacts, fact)
}

// AddNode appends a prepared node to the result set and returns the node ID.
func (r *ExtractionResult) AddNode(n *Node) string {
	if r == nil || n == nil {
		return ""
	}
	if n.ID != "" && (n.Kind == KindLocal || n.Kind == KindParam) {
		r.ensureNodeIndex()
		if existing := r.nodeIndex[n.ID]; existing != nil {
			return existing.ID
		}
	}
	r.Nodes = append(r.Nodes, n)
	if n.ID != "" && (n.Kind == KindLocal || n.Kind == KindParam) {
		if r.nodeIndex == nil {
			r.ensureNodeIndex()
		}
		r.nodeIndex[n.ID] = n
	}
	// Only a newly appended function or method can change the cached index.
	if isFunctionNode(n) {
		r.FuncRangeIndex = nil
	}
	return n.ID
}

// AddEdge appends one edge to the result set.
func (r *ExtractionResult) AddEdge(e *Edge) {
	if r == nil || e == nil {
		return
	}
	e.NormalizeEdge()
	r.ensureEdgeIndex()
	key := StableEdgeSignature(e)
	if existing := r.edgeIndex[key]; existing != nil {
		mergeDuplicateEdge(existing, e)
		return
	}
	if e.Kind == EdgeValueFlow && r.fullValueFlowEdgeLimit > 0 {
		if r.fullValueFlowEdgeCount >= r.fullValueFlowEdgeLimit {
			r.fullValueFlowBudgetHit = true
			r.fullValueFlowRejected++
			return
		}
		r.fullValueFlowEdgeCount++
	}
	r.Edges = append(r.Edges, e)
	r.edgeIndex[key] = e
}

// BeginFullValueFlowBudget enables immediate value-flow edge admission control.
func (r *ExtractionResult) BeginFullValueFlowBudget(limit int) {
	if r == nil {
		return
	}
	r.fullValueFlowEdgeLimit = limit
	r.fullValueFlowEdgeCount = 0
	r.fullValueFlowBudgetHit = false
	r.fullValueFlowRejected = 0
}

// EndFullValueFlowBudget disables immediate value-flow edge admission control.
func (r *ExtractionResult) EndFullValueFlowBudget() {
	if r == nil {
		return
	}
	r.fullValueFlowEdgeLimit = 0
}

// FullValueFlowBudgetHit reports whether the active edge budget rejected an edge.
func (r *ExtractionResult) FullValueFlowBudgetHit() bool {
	return r != nil && r.fullValueFlowBudgetHit
}

// FullValueFlowBudgetRejected returns the number of value-flow edges rejected by the active budget.
func (r *ExtractionResult) FullValueFlowBudgetRejected() int {
	if r == nil {
		return 0
	}
	return r.fullValueFlowRejected
}

// AddConstValue appends one constant-value record.
func (r *ExtractionResult) AddConstValue(c *ConstValue) {
	// Keep only records with a non-empty node ID and filter invalid data.
	if c.NodeID == "" {
		return
	}
	r.ConstValues = append(r.ConstValues, c)
}
