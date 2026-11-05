package basetypes

import "testing"

// TestInlineCallResultFact retains only explicit true syntax evidence through pending fact projection.
func TestInlineCallResultFact(t *testing.T) {
	for _, test := range []struct {
		name  string
		value any
		want  bool
	}{{"inline", true, true}, {"ordinary", false, false}, {"missing", nil, false}, {"invalid", "true", false}} {
		t.Run(test.name, func(t *testing.T) {
			edge := &Edge{Kind: EdgeArgOf, Meta: map[string]any{MetaInlineCallResult: test.value}}
			fact := CloneDataflowFact(DataflowFactFromEdge(edge))
			got := fact.ToEdge("source").Meta[MetaInlineCallResult] == true
			if fact.InlineCallResult != test.want || got != test.want {
				t.Fatalf("inline evidence: fact=%v edge=%v want=%v", fact.InlineCallResult, got, test.want)
			}
		})
	}
}
