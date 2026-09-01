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
