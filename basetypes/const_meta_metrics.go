package basetypes

// Complexity, code metrics, and analysis metadata keys.
const (
	MetaComplexity           = "complexity"            // Cyclomatic complexity numeric value.
	MetaCyclomaticComplexity = "cyclomatic_complexity" // Cyclomatic complexity full name.
	MetaCognitive            = "cognitive"             // Cognitive complexity numeric value.
	MetaCognitiveComplexity  = "cognitive_complexity"  // Cognitive complexity full name.
	MetaLinesOfCode          = "lines_of_code"         // Lines of code.
	MetaLoopDepth            = "loop_depth"            // Loop nesting depth.
	MetaParseErrors          = "parse_errors"          // Parse error count.

	// Analysis and scoring metadata.
	MetaSimilarity   = "similarity"    // Similarity score.
	MetaScore        = "score"         // Generic score.
	MetaCount        = "count"         // Generic count.
	MetaCloneTokens  = "clone_tokens"  // Number of tokens in a clone fragment.
	MetaChurn        = "churn"         // Code change statistics.
	MetaChurnRate    = "churn_rate"    // Code churn rate.
	MetaCoverage     = "coverage"      // Coverage details.
	MetaCoveragePct  = "coverage_pct"  // Coverage percentage.
	MetaLastAuthored = "last_authored" // Last author information.
	MetaRate         = "rate"          // Generic ratio or rate.
	MetaTimestamp    = "timestamp"     // Timestamp.
	MetaTS           = "ts"            // Short timestamp key.
	MetaNotes        = "notes"         // Note list.
)
