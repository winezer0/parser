package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestResolveFileFieldEndpointsMaterializesGoReceiverField(t *testing.T) {
	const filePath = "user.go"
	methodID := basetypes.ToNode{
		NodeKind:   basetypes.KindMethod,
		Name:       "SetName",
		FilePath:   filePath,
		StartLine:  10,
		StartCol:   1,
		TypeName:   "User",
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.InitToNodeID()
	paramID := basetypes.ToNode{
		NodeKind:   basetypes.KindParam,
		Name:       "name",
		FilePath:   filePath,
		StartLine:  10,
		StartCol:   20,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.InitToNodeID()
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	result.AddNode(&basetypes.Node{
		ID:        methodID,
		Kind:      basetypes.KindMethod,
		Name:      "SetName",
		FilePath:  filePath,
		StartLine: 10,
		StartCol:  1,
		TypeName:  "User",
		Language:  basetypes.LanguageGo,
	})
	result.AddNode(&basetypes.Node{
		ID:        paramID,
		Kind:      basetypes.KindParam,
		Name:      "name",
		FilePath:  filePath,
		StartLine: 10,
		StartCol:  20,
		Language:  basetypes.LanguageGo,
	})
	writeEdge := &basetypes.Edge{
		From: methodID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindField,
			Name:     "Name",
		}.InitToNodeID(),
		Kind:       basetypes.EdgeWrites,
		SourceFile: filePath,
		Line:       11,
		Meta: map[string]any{
			basetypes.MetaReceiverType: "User",
		},
	}
	valueEdge := &basetypes.Edge{
		From: paramID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindField,
			Name:     "Name",
			TypeName: "*",
		}.InitToNodeID(),
		Kind:       basetypes.EdgeValueFlow,
		SourceFile: filePath,
		Line:       11,
	}
	result.AddEdge(writeEdge)
	result.AddEdge(valueEdge)

	ResolveFileFieldEndpoints(em)

	if !result.EdgeTargetIdentity(writeEdge).IsResolved {
		t.Fatalf("expected resolved Go receiver field, got %s", writeEdge.To)
	}
	if valueEdge.To != writeEdge.To {
		t.Fatalf("expected value flow to reuse receiver field, got value=%s write=%s", valueEdge.To, writeEdge.To)
	}
}

func TestResolveFileFieldEndpointsSkipsGoFunctionFieldWithoutReceiver(t *testing.T) {
	const filePath = "time.go"
	functionID := basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       "TimeValue",
		FilePath:   filePath,
		StartLine:  1,
		StartCol:   1,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.InitToNodeID()
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	result.AddNode(&basetypes.Node{
		ID:        functionID,
		Kind:      basetypes.KindFunction,
		Name:      "TimeValue",
		FilePath:  filePath,
		StartLine: 1,
		StartCol:  1,
		Language:  basetypes.LanguageGo,
	})
	edge := &basetypes.Edge{
		From: functionID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindField,
			Name:     "UTC",
		}.InitToNodeID(),
		Kind:       basetypes.EdgeReads,
		SourceFile: filePath,
		Line:       2,
	}
	result.AddEdge(edge)

	ResolveFileFieldEndpoints(em)

	if basetypes.IsResolvedTarget(edge.To) {
		t.Fatalf("expected non-receiver field to remain unresolved, got %s", edge.To)
	}
}
