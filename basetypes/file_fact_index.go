package basetypes

// FileFactIndex is the file-scoped read-only composition point for parser facts.
//
// The first phase reuses FileAnalysisIndex without copying its maps or slices.
// Syntax and flow facts are added as independent read-only views after their
// build lifecycles and package boundaries are settled.
type FileFactIndex struct {
	Analysis *FileAnalysisIndex
}

// BuildFileFactIndex builds the file-scoped fact view without duplicating data.
func BuildFileFactIndex(result *ExtractionResult) *FileFactIndex {
	return BuildFileFactIndexWithSource(result, nil)
}

// BuildFileFactIndexWithSource builds the file-scoped fact view and reuses an
// existing analysis index when the result already owns one.
func BuildFileFactIndexWithSource(result *ExtractionResult, source []byte) *FileFactIndex {
	if result == nil {
		return nil
	}
	analysis := result.FileAnalysisIndex
	if analysis == nil {
		analysis = BuildFileAnalysisIndexWithSource(result, source)
	}
	return &FileFactIndex{Analysis: analysis}
}
