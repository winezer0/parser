package kotlin

import "github.com/winezer0/parser/basetypes"

func (h *KtHandler) emitKotlinTypedAsEdge(fromID string, rawType, filePath string, line int, result *basetypes.ExtractionResult) {
	typeName := normalizeKotlinTypeName(rawType)
	if typeName == "" {
		return
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Language: basetypes.LanguageKotlin, IsResolved: false}
	edge := basetypes.MakeEdge(fromID, toNode, basetypes.EdgeTypedAs, filePath, line)
	edge.ResolutionState = basetypes.ResolutionUnresolved
	edge.Origin = basetypes.OriginASTInferred
	result.AddEdge(edge)
}
