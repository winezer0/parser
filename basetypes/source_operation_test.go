package basetypes

import "testing"

// TestCloneSourceOperationFact prevents mutable query snapshots from modifying parser facts.
func TestCloneSourceOperationFact(t *testing.T) {
	original := SourceOperationFact{Expressions: []SyntaxFact{{Text: "value"}}, Calls: []SourceCallSyntaxFact{{Call: SyntaxFact{Text: "call(value)"}, Arguments: []SourceArgumentSyntaxFact{{Position: 2}}}}, Results: []SourceResultSyntaxFact{{ReturnPosition: 1}}, Returns: []SyntaxFact{{Text: "value"}}, BindingsAvailable: true}
	copy := CloneSourceOperationFact(original)
	original.ForwardedReturns = []SourceForwardedReturnSyntaxFact{{Call: SyntaxFact{Text: "pair()"}, ResultCount: 2}}
	forwardedCopy := CloneSourceOperationFact(original)
	forwardedCopy.ForwardedReturns[0].Call.Text = "changed"
	forwardedCopy.ForwardedReturns[0].ResultCount = 9
	if original.ForwardedReturns[0].Call.Text != "pair()" || original.ForwardedReturns[0].ResultCount != 2 {
		t.Fatal("forwarded result retained a mutable slice")
	}
	original.NamedReturns = []SourceNamedReturnSyntaxFact{{Declaration: SyntaxFact{Text: "named"}, ReturnPosition: 1}}
	namedCopy := CloneSourceOperationFact(original)
	namedCopy.NamedReturns[0].Declaration.Text = "changed"
	if original.NamedReturns[0].Declaration.Text != "named" {
		t.Fatal("named result retained a mutable slice")
	}
	original.TransparentReturns = []SourceReturnSyntaxFact{{Expression: SyntaxFact{Text: "inner"}, ReturnPosition: 1}}
	transparentCopy := CloneSourceOperationFact(original)
	transparentCopy.TransparentReturns[0].Expression.Text = "changed"
	if original.TransparentReturns[0].Expression.Text != "inner" {
		t.Fatal("transparent result retained a mutable slice")
	}
	copy.Expressions[0].Text, copy.Calls[0].Arguments[0].Position, copy.Results[0].ReturnPosition, copy.Returns[0].Text = "changed", 9, 9, "changed"
	if original.Expressions[0].Text != "value" || original.Calls[0].Arguments[0].Position != 2 || original.Results[0].ReturnPosition != 1 || original.Returns[0].Text != "value" || !copy.BindingsAvailable {
		t.Fatal("clone lost identity or retained mutable slices")
	}
	if empty := CloneSourceOperationFact(SourceOperationFact{}); empty.Expressions != nil || empty.Calls != nil || empty.Results != nil || empty.Returns != nil || empty.NamedReturns != nil || empty.TransparentReturns != nil || empty.ForwardedReturns != nil || empty.ProjectedReturns != nil || empty.Accesses != nil {
		t.Fatal("empty facts changed shape")
	}
}

// TestCloneProjectionPaths isolates nested projection paths and storage occurrences.
func TestCloneProjectionPaths(t *testing.T) {
	original := SourceOperationFact{
		ReceiverUses:     []SyntaxFact{{Text: "this"}},
		BindingGaps:      []string{SourceGapComponentCalls},
		ProjectedReturns: []SourceProjectedReturnSyntaxFact{{Expression: SyntaxFact{Text: "value"}, ValuePath: []int{1, 0}}},
		Results:          []SourceResultSyntaxFact{{ValuePath: []int{1, 0}}},
		Accesses:         []SourceAccessSyntaxFact{{Expression: SyntaxFact{Text: "box.value"}, Written: true}},
	}
	copy := CloneSourceOperationFact(original)
	copy.ReceiverUses[0].Text = "changed"
	copy.BindingGaps[0] = "changed"
	copy.ProjectedReturns[0].Expression.Text = "changed"
	copy.ProjectedReturns[0].ValuePath[0] = 9
	copy.Results[0].ValuePath[1] = 9
	copy.Accesses[0].Written = false
	if original.ProjectedReturns[0].Expression.Text != "value" || original.ProjectedReturns[0].ValuePath[0] != 1 || original.Results[0].ValuePath[1] != 0 || !original.Accesses[0].Written {
		t.Fatal("clone retained mutable projection or access data")
	}
	if original.ReceiverUses[0].Text != "this" || original.BindingGaps[0] != SourceGapComponentCalls {
		t.Fatal("receiver uses or binding gaps escaped clone boundary")
	}
}
