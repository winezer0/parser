package basetypes

import "testing"

// TestCanonicalizeKnownNodeEndpointsPreservesRouteMethod checks same-site HTTP routes.
func TestCanonicalizeKnownNodeEndpointsPreservesRouteMethod(t *testing.T) {
	get := &Node{Kind: KindEvent, Name: "/items", QualName: "route.spring.GET./items", FilePath: "Controller.java", StartLine: 5, Language: LanguageJava}
	post := &Node{Kind: KindEvent, Name: "/items", QualName: "route.spring.POST./items", FilePath: "Controller.java", StartLine: 5, Language: LanguageJava}
	get.InitNodeID()
	post.InitNodeID()
	result := &ExtractionResult{Nodes: []*Node{get, post}, Edges: []*Edge{{From: "handler", To: post.ID, Kind: EdgeProvides, SourceFile: "Controller.java", Line: 5}}}
	CanonicalizeKnownNodeEndpoints(result)
	if result.Edges[0].To != post.ID {
		t.Fatalf("POST provider target=%q, want %q", result.Edges[0].To, post.ID)
	}
}
