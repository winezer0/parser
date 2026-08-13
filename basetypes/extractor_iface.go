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
	// Timing contains the immutable execution report for this extraction.
	Timing ExtractionTiming

	// ConstValues stores the literal values of all constant nodes with KindConstant.
	// It only records constants whose right-hand side is a string or numeric literal.
	// The indexer persists these entries into a queryable constant-value side table rather than the gob metadata block.
	// The key is the constant node ID. If the current language or file has no literal constants, this slice is empty.
	ConstValues []*ConstValue
}

// AddNode appends a prepared node to the result set and returns the node ID.
func (r *ExtractionResult) AddNode(n *Node) string {
	if n == nil {
		return ""
	}
	if n.ID != "" && (n.Kind == KindLocal || n.Kind == KindParam) {
		for _, existing := range r.Nodes {
			if existing != nil && existing.ID == n.ID {
				return existing.ID
			}
		}
	}
	r.Nodes = append(r.Nodes, n)
	return n.ID
}

// AddEdge appends one edge to the result set.
func (r *ExtractionResult) AddEdge(e *Edge) {
	if e == nil {
		return
	}
	e.NormalizeEdge()
	key := StableEdgeSignature(e)
	for _, existing := range r.Edges {
		if StableEdgeSignature(existing) == key {
			mergeDuplicateEdge(existing, e)
			return
		}
	}
	r.Edges = append(r.Edges, e)
}

// AddConstValue appends one constant-value record.
func (r *ExtractionResult) AddConstValue(c *ConstValue) {
	// Keep only records with a non-empty node ID and filter invalid data.
	if c.NodeID == "" {
		return
	}
	r.ConstValues = append(r.ConstValues, c)
}
