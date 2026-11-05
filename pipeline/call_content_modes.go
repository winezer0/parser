package pipeline

import "github.com/winezer0/parser/basetypes"

type callContentSite struct {
	caller string
	file   string
	line   int
	column int
}

// filterOutputModeCallResults removes call-return candidates contradicted by exact output-mode facts.
func filterOutputModeCallResults(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	outputCalls := map[callContentSite]struct{}{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaCallContentMode] != basetypes.CallContentModeOutput {
			continue
		}
		outputCalls[callContentSite{caller: edge.From, file: edge.SourceFile, line: edge.Line, column: edge.SourceCol}] = struct{}{}
	}
	if len(outputCalls) == 0 {
		return
	}
	edges := result.Edges[:0]
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeReturnsTo && edge.Meta[basetypes.MetaReturnsToCall] == true {
			caller, _ := edge.Meta[basetypes.MetaCallerCallable].(string)
			if _, exists := outputCalls[callContentSite{caller: caller, file: edge.SourceFile, line: edge.Line, column: edge.SourceCol}]; exists {
				continue
			}
		}
		edges = append(edges, edge)
	}
	result.Edges = edges
}
