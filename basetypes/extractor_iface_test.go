package basetypes

import "testing"

func TestGetTypedHandlesMissingOrMismatchedContextValues(t *testing.T) {
	ctx := NewHandlerCtx()
	ctx.Set("wrong", "value")
	ctx.Set("typed", &struct{ Name string }{Name: "ok"})

	tests := []struct {
		name string
		ctx  *HandlerCtx
		key  string
		want bool
	}{
		{name: "nil context", ctx: nil, key: "typed", want: false},
		{name: "missing key", ctx: ctx, key: "missing", want: false},
		{name: "mismatched type", ctx: ctx, key: "wrong", want: false},
		{name: "matching type", ctx: ctx, key: "typed", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, ok := GetTyped[struct{ Name string }](tt.ctx, tt.key)
			if ok != tt.want {
				t.Fatalf("GetTyped success = %t, want %t", ok, tt.want)
			}
			if !tt.want && value != nil {
				t.Fatalf("GetTyped value = %#v, want nil", value)
			}
		})
	}
}

func TestExtractionResultAddNodeDeduplicatesStableIDs(t *testing.T) {
	result := &ExtractionResult{}
	first := &Node{ID: "local-y", Kind: KindLocal, Name: "y"}
	second := &Node{ID: "local-y", Kind: KindLocal, Name: "y"}

	if got := result.AddNode(first); got != first.ID {
		t.Fatalf("first node ID = %q, want %q", got, first.ID)
	}
	if got := result.AddNode(second); got != first.ID {
		t.Fatalf("duplicate node ID = %q, want %q", got, first.ID)
	}
	if len(result.Nodes) != 1 || result.Nodes[0] != first {
		t.Fatalf("nodes = %#v, want only the first node", result.Nodes)
	}
}

func TestHandlerCtxStoresReadOnlyFuncRangeIndex(t *testing.T) {
	result := &ExtractionResult{Nodes: []*Node{
		{ID: "function", Kind: KindFunction, StartLine: 2, EndLine: 4},
	}}
	index := BuildFuncRangeIndex(result)
	ctx := NewHandlerCtx()
	ctx.SetFuncRangeIndex(index)

	if got := ctx.GetFuncRangeIndex(); got != index {
		t.Fatalf("GetFuncRangeIndex() = %p, want %p", got, index)
	}
	if got := ctx.GetFuncRangeIndex().FindEnclosingFunc(3); got != "function" {
		t.Fatalf("FindEnclosingFunc(3) = %q, want function", got)
	}
}

func TestHandlerCtxFuncRangeIndexNilSafety(t *testing.T) {
	var ctx *HandlerCtx
	ctx.SetFuncRangeIndex(nil)
	if got := ctx.GetFuncRangeIndex(); got != nil {
		t.Fatalf("GetFuncRangeIndex() = %p, want nil", got)
	}
}
