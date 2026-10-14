package golang

import "testing"

// TestGoTemporalNonCallsStayUnknown rejects bare callback references as dispatch calls.
func TestGoTemporalNonCallsStayUnknown(t *testing.T) {
	for _, expression := range []string{"Activity", "pkg.Activity", "123"} {
		node, src := exprInFunc(t, expression)
		if goTemporalHandlerName(node, src) != "" || goTemporalRegisterName(node, src) != "" || goTemporalDispatchArg(node) != nil {
			t.Fatalf("non-call %s produced Temporal call evidence", expression)
		}
	}
}

// TestGoTemporalHandlerAndRegisterInputs rejects missing and dynamic handler names.
func TestGoTemporalHandlerAndRegisterInputs(t *testing.T) {
	for _, tc := range []struct{ expression, handler, register string }{
		{`register()`, "", ""},
		{`register(123)`, "", ""},
		{`register(&123)`, "", ""},
		{`register(Activity)`, "", "Activity"},
		{`register(&Activity)`, "", "Activity"},
		{`handler(ctx, dynamic)`, "", "ctx"},
		{`handler(ctx, "Daily\\x2fTask")`, `Daily\x2fTask`, "ctx"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			call, src := callExprInFunc(t, tc.expression)
			if got := goTemporalHandlerName(call, src); got != tc.handler {
				t.Fatalf("handler=%q, want %q", got, tc.handler)
			}
			if got := goTemporalRegisterName(call, src); got != tc.register {
				t.Fatalf("registration=%q, want %q", got, tc.register)
			}
		})
	}
}

// TestGoTemporalNameExpressions preserves decoded literals and supported callable references.
func TestGoTemporalNameExpressions(t *testing.T) {
	for _, tc := range []struct{ expression, want string }{
		{`"Daily\x2fTask"`, "Daily/Task"},
		{"`Daily\\Task`", `Daily\Task`},
		{`"Daily\u002fTask"`, "Daily/Task"},
		{`Activity`, "Activity"},
		{`pkg.Activity`, "Activity"},
		{`&pkg.Activity`, "Activity"},
		{`factory()`, "factory"},
		{`items[0]`, ""},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			node, src := exprInFunc(t, tc.expression)
			if got := goTemporalNameFromExpr(node, src); got != tc.want {
				t.Fatalf("name=%q, want %q", got, tc.want)
			}
		})
	}
}

// TestGoTemporalPositionalNames avoids replacing missing or dynamic names with unrelated arguments.
func TestGoTemporalPositionalNames(t *testing.T) {
	for _, tc := range []struct {
		expression    string
		slot          int
		literal, name string
	}{
		{`dispatch(ctx, "Task")`, 2, "Task", "Task"},
		{`dispatch(ctx, pkg.Task)`, 2, "", "Task"},
		{`dispatch(ctx, dynamic, "Other")`, 2, "", "dynamic"},
		{`dispatch(ctx)`, 2, "", ""},
		{`dispatch()`, 1, "", ""},
		{`dispatch(ctx, 123)`, 2, "", ""},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			call, src := callExprInFunc(t, tc.expression)
			if got := goTemporalNthStringLiteralArg(call, tc.slot, src); got != tc.literal {
				t.Fatalf("literal=%q, want %q", got, tc.literal)
			}
			if got := goTemporalNthArgName(call, tc.slot, src); got != tc.name {
				t.Fatalf("name=%q, want %q", got, tc.name)
			}
		})
	}
}
