package basetypes

import "testing"

func TestBuildFileFactIndexReusesExistingAnalysisIndex(t *testing.T) {
	result := &ExtractionResult{}
	analysis := BuildFileAnalysisIndex(result)
	result.FileAnalysisIndex = analysis

	facts := BuildFileFactIndexWithSource(result, []byte("unused"))
	if facts == nil || facts.Analysis != analysis {
		t.Fatalf("FileFactIndex did not reuse the existing analysis index: %#v", facts)
	}
}

func TestBuildFileFactIndexBuildsAnalysisIndexOnce(t *testing.T) {
	function := &Node{ID: "fn", Kind: KindFunction, Name: "run"}
	result := &ExtractionResult{Nodes: []*Node{function}}

	facts := BuildFileFactIndex(result)
	if facts == nil || facts.Analysis == nil {
		t.Fatal("FileFactIndex did not build its analysis view")
	}
	if got := facts.Analysis.Node("fn"); got != function {
		t.Fatalf("FileFactIndex analysis lookup = %p, want %p", got, function)
	}
}

func TestHandlerCtxFileFactIndexPreservesLegacyAnalysisAccess(t *testing.T) {
	ctx := NewHandlerCtx()
	analysis := &FileAnalysisIndex{}
	facts := &FileFactIndex{Analysis: analysis}

	ctx.SetFileFactIndex(facts)
	if ctx.GetFileFactIndex() != facts {
		t.Fatal("HandlerCtx did not retain the FileFactIndex")
	}
	if ctx.GetFileAnalysisIndex() != analysis {
		t.Fatal("legacy analysis access did not resolve through FileFactIndex")
	}

	legacy := &FileAnalysisIndex{}
	ctx.SetFileAnalysisIndex(legacy)
	if ctx.GetFileFactIndex() == nil || ctx.GetFileFactIndex().Analysis != legacy {
		t.Fatal("legacy setter did not create the unified fact view")
	}
}
