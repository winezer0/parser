package pipeline

import "github.com/winezer0/parser/basetypes"

func applyFullValueFlowComplexityBudget(result *basetypes.ExtractionResult, ctx *basetypes.HandlerCtx) {
	if result == nil || ctx == nil {
		return
	}
	if len(ctx.FullValueFlowCandidates) == 0 && (ctx.FullValueFlowMaxCandidates > 0 || ctx.FullValueFlowMaxComplexity > 0 || ctx.FullValueFlowMaxLoopDepth > 0) {
		candidates := result.Nodes
		if result.FileFactIndex != nil {
			candidates = result.FileFactIndex.Functions()
		}
		for _, node := range candidates {
			if node == nil || (node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod) {
				continue
			}
			if ctx.FullValueFlowMaxCandidates > 0 && len(ctx.FullValueFlowCandidates) >= ctx.FullValueFlowMaxCandidates {
				result.FullValueFlow.CandidateRejectedCount++
				result.FullValueFlow.CandidateBudgetHit = true
				continue
			}
			ctx.FullValueFlowCandidates[node.ID] = true
		}
	}
	if len(ctx.FullValueFlowCandidates) == 0 {
		return
	}
	result.FullValueFlow.CandidateCount = len(ctx.FullValueFlowCandidates) + result.FullValueFlow.CandidateRejectedCount
	for _, node := range result.Nodes {
		if node == nil || !ctx.FullValueFlowCandidates[node.ID] || node.Meta == nil {
			continue
		}
		if exceedsComplexityBudget(node.Meta, ctx.FullValueFlowMaxComplexity) || exceedsMetric(node.Meta[basetypes.MetaLoopDepth], ctx.FullValueFlowMaxLoopDepth) {
			delete(ctx.FullValueFlowCandidates, node.ID)
			result.FullValueFlow.ComplexityRejectedCount++
		}
	}
}

// exceedsComplexityBudget accepts both the short and canonical complexity metadata keys.
func exceedsComplexityBudget(meta map[string]any, limit int) bool {
	if len(meta) == 0 {
		return false
	}
	if exceedsMetric(meta[basetypes.MetaComplexity], limit) {
		return true
	}
	return exceedsMetric(meta[basetypes.MetaCyclomaticComplexity], limit)
}

// exceedsMetric reports whether a numeric metric exceeds a positive limit.
func exceedsMetric(value any, limit int) bool {
	if limit <= 0 {
		return false
	}
	switch metric := value.(type) {
	case int:
		return metric > limit
	case int64:
		return metric > int64(limit)
	case float64:
		return metric > float64(limit)
	default:
		return false
	}
}
