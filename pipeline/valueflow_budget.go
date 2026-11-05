package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callable"
)

func applyFullValueFlowComplexityBudget(result *basetypes.ExtractionResult, ctx *basetypes.HandlerCtx) {
	if result == nil || ctx == nil {
		return
	}
	for _, node := range result.Nodes {
		if node != nil && (ctx.FullValueFlowCandidates[node.ID] || ctx.FullValueFlowCandidates[callable.CallableIdentity(node)]) {
			ctx.FullValueFlowCandidates[node.ID] = true
			if canonicalID := fullValueFlowCallableID(node); canonicalID != node.ID {
				ctx.FullValueFlowCandidates[canonicalID] = true
			}
		}
	}
	if len(ctx.FullValueFlowCandidates) == 0 && (ctx.FullValueFlowMaxCandidates > 0 || ctx.FullValueFlowMaxComplexity > 0 || ctx.FullValueFlowMaxLoopDepth > 0) {
		for _, node := range result.Nodes {
			if node == nil || (node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod && node.Kind != basetypes.KindClosure) {
				continue
			}
			candidateID := fullValueFlowCallableID(node)
			if ctx.FullValueFlowCandidates[candidateID] {
				continue
			}
			if ctx.FullValueFlowMaxCandidates > 0 && len(ctx.FullValueFlowCandidates) >= ctx.FullValueFlowMaxCandidates {
				result.FullValueFlow.CandidateRejectedCount++
				result.FullValueFlow.CandidateBudgetHit = true
				continue
			}
			ctx.FullValueFlowCandidates[candidateID] = true
		}
	}
	if len(ctx.FullValueFlowCandidates) == 0 {
		return
	}
	result.FullValueFlow.CandidateCount = selectedFullValueFlowCount(result, ctx) + result.FullValueFlow.CandidateRejectedCount
	for _, node := range result.Nodes {
		if node == nil || !ctx.FullValueFlowCandidates[node.ID] || node.Meta == nil {
			continue
		}
		if exceedsComplexityBudget(node.Meta, ctx.FullValueFlowMaxComplexity) || exceedsMetric(node.Meta[basetypes.MetaLoopDepth], ctx.FullValueFlowMaxLoopDepth) {
			removeFullValueFlowCandidate(node, ctx)
			result.FullValueFlow.ComplexityRejectedCount++
		}
	}
}

// removeFullValueFlowCandidate rejects every scoped serialized alias of the same actual declaration.
func removeFullValueFlowCandidate(node *basetypes.Node, ctx *basetypes.HandlerCtx) {
	identity := callable.CallableIdentity(node)
	canonicalID := fullValueFlowCallableID(node)
	for key := range ctx.FullValueFlowCandidates {
		if key == node.ID || key == canonicalID || key == identity || callable.CallableIdentityFromID(key) == identity {
			delete(ctx.FullValueFlowCandidates, key)
		}
	}
}

// selectedFullValueFlowCount excludes alternate callable-identity lookup keys.
func selectedFullValueFlowCount(result *basetypes.ExtractionResult, ctx *basetypes.HandlerCtx) int {
	if result == nil || ctx == nil {
		return 0
	}
	selected := make(map[string]bool)
	for _, node := range result.Nodes {
		if node != nil && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindClosure) {
			canonicalID := fullValueFlowCallableID(node)
			if ctx.FullValueFlowCandidates[canonicalID] {
				selected[canonicalID] = true
			}
		}
	}
	return len(selected)
}

func fullValueFlowCallableID(node *basetypes.Node) string {
	if node != nil && node.Meta != nil {
		if canonicalID, ok := node.Meta[basetypes.MetaCanonicalCallableID].(string); ok && canonicalID != "" {
			return canonicalID
		}
	}
	if node == nil {
		return ""
	}
	return node.ID
}

// exceedsComplexityBudget checks the canonical complexity metadata key.
func exceedsComplexityBudget(meta map[string]any, limit int) bool {
	return len(meta) > 0 && exceedsMetric(meta[basetypes.MetaComplexity], limit)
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
