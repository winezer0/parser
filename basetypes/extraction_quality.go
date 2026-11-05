package basetypes

import "time"

// StageStatus describes whether one extraction stage produced complete evidence.
type StageStatus string

const (
	StageStatusSuccess     StageStatus = "success"
	StageStatusPartial     StageStatus = "partial"
	StageStatusFailed      StageStatus = "failed"
	StageStatusSkipped     StageStatus = "skipped"
	StageStatusUnsupported StageStatus = "unsupported"
)

// Quality diagnostic codes are stable machine-readable explanations.
const (
	DiagnosticParseError             = "parse_error"
	DiagnosticStageDisabled          = "stage_disabled"
	DiagnosticStageUnsupported       = "stage_unsupported"
	DiagnosticCandidateBudget        = "candidate_budget"
	DiagnosticComplexityBudget       = "complexity_budget"
	DiagnosticEdgeBudget             = "edge_budget"
	DiagnosticReadFailed             = "read_failed"
	DiagnosticLanguageUnsupported    = "language_unsupported"
	DiagnosticExtractionFailed       = "extraction_failed"
	DiagnosticParserCrashed          = "parser_crashed"
	DiagnosticParserPanicked         = "parser_panicked"
	DiagnosticParserTimeout          = "parser_timeout"
	DiagnosticGraphWriteFailed       = "graph_write_failed"
	DiagnosticBindingWriteFailed     = "binding_write_failed"
	DiagnosticBindingLookupFailed    = "binding_lookup_failed"
	DiagnosticBuildIdentityMissing   = "build_identity_missing"
	DiagnosticBuildIdentityInvalid   = "build_identity_invalid"
	DiagnosticBuildIdentityAmbiguous = "build_identity_ambiguous"
)

// StageDiagnostic records one stable quality issue and optional source location.
type StageDiagnostic struct {
	NodeID   string `json:"node_id,omitempty"`
	Code     string `json:"code"`
	Message  string `json:"message,omitempty"`
	FilePath string `json:"file_path,omitempty"`
	Symbol   string `json:"symbol,omitempty"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
	Count    int    `json:"count,omitempty"`
}

// StageReport records the quality, output delta, and budget state of one stage.
type StageReport struct {
	Stage                 StageID           `json:"stage"`
	Status                StageStatus       `json:"status"`
	Duration              time.Duration     `json:"duration"`
	NodesEmitted          int               `json:"nodes_emitted"`
	EdgesEmitted          int               `json:"edges_emitted"`
	Diagnostics           []StageDiagnostic `json:"diagnostics,omitempty"`
	BudgetUsed            int               `json:"budget_used,omitempty"`
	BudgetLimit           int               `json:"budget_limit,omitempty"`
	Truncated             bool              `json:"truncated,omitempty"`
	UnsupportedConstructs []string          `json:"unsupported_constructs,omitempty"`
}

// FileQualitySummary records extraction completeness for one source file.
type FileQualitySummary struct {
	FilePath              string            `json:"file_path"`
	Language              string            `json:"language,omitempty"`
	StageReports          []StageReport     `json:"stage_reports,omitempty"`
	OverallStatus         StageStatus       `json:"overall_status"`
	Diagnostics           []StageDiagnostic `json:"diagnostics,omitempty"`
	Truncated             bool              `json:"truncated,omitempty"`
	UnsupportedConstructs []string          `json:"unsupported_constructs,omitempty"`
}

// NewFileQualitySummary creates an empty quality report for one source file.
func NewFileQualitySummary(filePath, language string) FileQualitySummary {
	return FileQualitySummary{FilePath: filePath, Language: language}
}

// AddStage appends one stage report and recomputes the file-level status.
func (q *FileQualitySummary) AddStage(report StageReport) {
	if q == nil {
		return
	}
	if report.Status == "" {
		report.Status = StageStatusSuccess
	}
	q.StageReports = append(q.StageReports, report)
	q.Diagnostics = append(q.Diagnostics, report.Diagnostics...)
	q.UnsupportedConstructs = appendUniqueQualityStrings(q.UnsupportedConstructs, report.UnsupportedConstructs...)
	q.Truncated = q.Truncated || report.Truncated
	q.OverallStatus = mergeStageStatus(q.OverallStatus, report.Status)
}

// AddDiagnostic appends a file-level diagnostic without inventing a stage result.
func (q *FileQualitySummary) AddDiagnostic(diagnostic StageDiagnostic) {
	if q == nil || diagnostic.Code == "" {
		return
	}
	q.Diagnostics = append(q.Diagnostics, diagnostic)
}

// SetOverallStatus merges a file-level terminal status into the summary.
func (q *FileQualitySummary) SetOverallStatus(status StageStatus) {
	if q == nil {
		return
	}
	q.OverallStatus = mergeStageStatus(q.OverallStatus, status)
}

// Finalize assigns success when a producer emitted no explicit status.
func (q *FileQualitySummary) Finalize() {
	if q != nil && q.OverallStatus == "" {
		q.OverallStatus = StageStatusSuccess
	}
}

// DiagnosticCount returns the summed count for one diagnostic code.
func (q FileQualitySummary) DiagnosticCount(code string) int {
	total := 0
	for _, diagnostic := range q.Diagnostics {
		if diagnostic.Code != code {
			continue
		}
		if diagnostic.Count > 0 {
			total += diagnostic.Count
		} else {
			total++
		}
	}
	return total
}

func mergeStageStatus(current, incoming StageStatus) StageStatus {
	if stageStatusPriority(incoming) > stageStatusPriority(current) {
		return incoming
	}
	return current
}

func stageStatusPriority(status StageStatus) int {
	switch status {
	case StageStatusFailed:
		return 5
	case StageStatusPartial:
		return 4
	case StageStatusUnsupported:
		return 3
	case StageStatusSuccess:
		return 2
	case StageStatusSkipped:
		return 1
	default:
		return 0
	}
}

func appendUniqueQualityStrings(values []string, additions ...string) []string {
	seen := make(map[string]struct{}, len(values)+len(additions))
	for _, value := range values {
		seen[value] = struct{}{}
	}
	for _, value := range additions {
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		values = append(values, value)
	}
	return values
}
