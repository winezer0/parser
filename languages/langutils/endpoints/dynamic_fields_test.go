package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestResolveFileFieldEndpointsMaterializesDynamicFieldWrite(t *testing.T) {
	const filePath = "config.js"
	methodID := basetypes.ToNode{
		NodeKind:   basetypes.KindMethod,
		Name:       "constructor",
		FilePath:   filePath,
		StartLine:  1,
		StartCol:   1,
		TypeName:   "Config",
		Language:   basetypes.LanguageJavaScript,
		IsResolved: true,
	}.InitToNodeID()
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageJavaScript, Result: result}
	result.AddNode(&basetypes.Node{
		ID:        methodID,
		Kind:      basetypes.KindMethod,
		Name:      "constructor",
		FilePath:  filePath,
		StartLine: 1,
		StartCol:  1,
		TypeName:  "Config",
		Language:  basetypes.LanguageJavaScript,
	})
	writeEdge := &basetypes.Edge{
		From: methodID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindField,
			Name:     "host",
			TypeName: "this",
		}.InitToNodeID(),
		Kind:       basetypes.EdgeWrites,
		SourceFile: filePath,
		Line:       2,
	}
	readEdge := &basetypes.Edge{
		From: methodID,
		To: basetypes.ToNode{
			NodeKind: basetypes.KindField,
			Name:     "host",
			TypeName: "Config",
		}.InitToNodeID(),
		Kind:       basetypes.EdgeReads,
		SourceFile: filePath,
		Line:       4,
		Meta: map[string]any{
			basetypes.MetaReceiverType: "Config",
		},
	}
	result.AddEdge(writeEdge)
	result.AddEdge(readEdge)

	ResolveFileFieldEndpoints(em)

	if !result.EdgeTargetIdentity(writeEdge).IsResolved {
		t.Fatalf("expected resolved dynamic field write, got %s", writeEdge.To)
	}
	if readEdge.To != writeEdge.To {
		t.Fatalf("expected read to reuse materialized field, got read=%s write=%s", readEdge.To, writeEdge.To)
	}
}
