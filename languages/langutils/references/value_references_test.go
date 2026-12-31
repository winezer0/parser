package references

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestNativeValueReferenceRebindsBothEndpoints verifies that provisional facts are consumed.
func TestNativeValueReferenceRebindsBothEndpoints(t *testing.T) {
	const file = "value.go"
	result := &basetypes.ExtractionResult{}
	emitter := &tsemitter.NodeEmitter{FilePath: file, Language: basetypes.LanguageGo, Result: result}
	binding := &basetypes.Node{Kind: basetypes.KindLocal, Name: "value", FilePath: file, Language: emitter.Language, StartLine: 3}
	binding.ID = binding.IdentityTarget().NativeNodeID()
	result.AddNode(binding)
	target := basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: binding.Name, Language: emitter.Language}
	target.ID = target.NativeNodeID()
	read := &basetypes.Edge{From: "owner", To: target.ID, UnresolvedTarget: target.Clone(), Kind: basetypes.EdgeReads, Line: 5}
	flow := &basetypes.Edge{From: target.ID, UnresolvedSource: target.Clone(), To: "result", Kind: basetypes.EdgeValueFlow, Line: 5}
	result.AddEdge(read)
	result.AddEdge(flow)

	ResolveFileValueReferenceEndpoints(emitter)
	if read.To != binding.ID || read.UnresolvedTarget != nil || flow.From != binding.ID || flow.UnresolvedSource != nil {
		t.Fatalf("native value reference was not bound to its declaration: read=%+v flow=%+v", read, flow)
	}
}

func TestResolveFileValueReferenceEndpointsUsesNearestBindingForReads(t *testing.T) {
	const filePath = "sample.go"
	firstID := valueBindingNodeID(filePath, "cmd", 3)
	secondID := valueBindingNodeID(filePath, "cmd", 8)
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	result.AddNode(valueBindingNode(firstID, filePath, "cmd", 3))
	result.AddNode(valueBindingNode(secondID, filePath, "cmd", 8))
	edge := &basetypes.Edge{
		From:       secondID,
		To:         unresolvedValueID(basetypes.KindType, "cmd"),
		Kind:       basetypes.EdgeReads,
		SourceFile: filePath,
		Line:       9,
	}
	result.AddEdge(edge)

	ResolveFileValueReferenceEndpoints(em)

	if edge.To != secondID {
		t.Fatalf("expected nearest binding endpoint, got %s", edge.To)
	}
}

func TestResolveFileValueReferenceEndpointsRewritesChannelEndpoints(t *testing.T) {
	const filePath = "sample.go"
	chID := valueBindingNodeID(filePath, "ch", 5)
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	result.AddNode(valueBindingNode(chID, filePath, "ch", 5))
	edge := &basetypes.Edge{
		From:       chID,
		To:         unresolvedValueID(basetypes.KindVariable, "ch"),
		Kind:       basetypes.EdgeSends,
		SourceFile: filePath,
		Line:       7,
	}
	result.AddEdge(edge)

	ResolveFileValueReferenceEndpoints(em)

	if edge.To != chID {
		t.Fatalf("expected channel endpoint, got %s", edge.To)
	}
}

func TestResolveFileValueReferenceEndpointsRewritesFunctionLikeValueSource(t *testing.T) {
	const filePath = "sample.go"
	zeroID := basetypes.ToNode{
		NodeKind:   basetypes.KindVariable,
		Name:       "zero",
		FilePath:   filePath,
		StartLine:  6,
		StartCol:   2,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()
	targetID := valueBindingNodeID(filePath, "out", 8)
	result := &basetypes.ExtractionResult{}
	em := &tsemitter.NodeEmitter{FilePath: filePath, Language: basetypes.LanguageGo, Result: result}
	result.AddNode(&basetypes.Node{
		ID:        zeroID,
		Kind:      basetypes.KindVariable,
		Name:      "zero",
		FilePath:  filePath,
		StartLine: 6,
		StartCol:  2,
		Language:  basetypes.LanguageGo,
	})
	result.AddNode(valueBindingNode(targetID, filePath, "out", 8))
	edge := &basetypes.Edge{
		From:       unresolvedValueID(basetypes.KindFunction, "zero"),
		To:         targetID,
		Kind:       basetypes.EdgeValueFlow,
		SourceFile: filePath,
		Line:       9,
	}
	result.AddEdge(edge)

	ResolveFileValueReferenceEndpoints(em)

	if edge.From != zeroID {
		t.Fatalf("expected function-like value source to resolve to variable, got %s", edge.From)
	}
}

func valueBindingNodeID(filePath, name string, line int) string {
	return basetypes.ToNode{
		NodeKind:   basetypes.KindLocal,
		Name:       name,
		FilePath:   filePath,
		StartLine:  line,
		StartCol:   1,
		Language:   basetypes.LanguageGo,
		IsResolved: true,
	}.ToNodeID()
}

func valueBindingNode(id, filePath, name string, line int) *basetypes.Node {
	return &basetypes.Node{
		ID:        id,
		Kind:      basetypes.KindLocal,
		Name:      name,
		FilePath:  filePath,
		StartLine: line,
		StartCol:  1,
		Language:  basetypes.LanguageGo,
	}
}

func unresolvedValueID(kind basetypes.NodeKind, name string) string {
	return basetypes.ToNode{
		NodeKind: kind,
		Name:     name,
		Language: basetypes.LanguageGo,
	}.ToNodeID()
}
