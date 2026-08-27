package basetypes

// FullValueFlowStats describes the bounded full-flow work performed for one file.
type FullValueFlowStats struct {
	CandidateCount          int
	CandidateRejectedCount  int
	ComplexityRejectedCount int
	ExecutedCandidateCount  int
	ValueFlowEdgeCount      int
	BudgetRejectedEdgeCount int
	CandidateBudgetHit      bool
	EdgeBudgetHit           bool
}
