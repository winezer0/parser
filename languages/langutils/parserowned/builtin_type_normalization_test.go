package parserowned

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestMaterializeParserOwnedEndpointsNormalizesBuiltinArrayType(t *testing.T) {
	const filePath = "Program.cs"
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageCSharp, Result: result}
	fromID := basetypes.ToNode{
		NodeKind:   basetypes.KindParam,
		Name:       "args",
		FilePath:   filePath,
		StartLine:  1,
		StartCol:   1,
		Language:   basetypes.LanguageCSharp,
		IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID:        fromID,
		Kind:      basetypes.KindParam,
		Name:      "args",
		FilePath:  filePath,
		StartLine: 1,
		StartCol:  1,
		Language:  basetypes.LanguageCSharp,
	})
	edge := &basetypes.Edge{
		From: fromID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindFunction,
			Name:     "string[]",
			Language: basetypes.LanguageCSharp,
		}.ToNodeID(),
		Kind:       basetypes.EdgeTypedAs,
		SourceFile: filePath,
		Line:       1,
	}
	result.AddEdge(edge)

	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(edge.To)
	if !target.IsResolved || target.NodeKind != basetypes.KindType || target.Name != "string[]" {
		t.Fatalf("expected resolved builtin array type, got %s", edge.To)
	}
}

func TestMaterializeParserOwnedEndpointsNormalizesNamedGoReturnType(t *testing.T) {
	const filePath = "sample.go"
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	fromID := basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       "Load",
		FilePath:   filePath,
		StartLine:  1,
		StartCol:   1,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()
	result.AddNode(&basetypes.Node{
		ID:        fromID,
		Kind:      basetypes.KindFunction,
		Name:      "Load",
		FilePath:  filePath,
		StartLine: 1,
		StartCol:  1,
		Language:  basetypes.LanguageGo,
	})
	edge := &basetypes.Edge{
		From: fromID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindType,
			Name:     "result string",
			Language: basetypes.LanguageGo,
		}.ToNodeID(),
		Kind:       basetypes.EdgeReturns,
		SourceFile: filePath,
		Line:       1,
	}
	result.AddEdge(edge)

	MaterializeParserOwnedEndpoints(em)

	target := basetypes.ToNodeFromID(edge.To)
	if !target.IsResolved || target.NodeKind != basetypes.KindType || target.Name != "string" {
		t.Fatalf("expected resolved builtin return type, got %s", edge.To)
	}
}
