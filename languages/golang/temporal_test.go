package golang

import (
	"testing"

	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestGoTemporal_DispatchKind(t *testing.T) {
	tests := []struct {
		receiver string
		method   string
		kind     string
		ok       bool
	}{
		{"workflow", "ExecuteActivity", "activity", true},
		{"workflow", "ExecuteChildWorkflow", "child_workflow", true},
		{"workflow", "ExecuteLocalActivity", "activity", true},
		{"worker", "RegisterActivity", "", false},
	}
	for _, tt := range tests {
		kind, _, ok := goTemporalDispatchKind(tt.receiver, tt.method)
		if ok != tt.ok || (ok && kind != tt.kind) {
			t.Errorf("goTemporalDispatchKind(%q, %q) = (%q, _, %v), want (%q, _, %v)",
				tt.receiver, tt.method, kind, ok, tt.kind, tt.ok)
		}
	}
}

func TestGoTemporal_RegisterKind(t *testing.T) {
	t.Run("RegisterActivity", func(t *testing.T) {
		kind, plural, ok := goTemporalRegisterKind("RegisterActivity")
		if kind != "activity" || plural || !ok {
			t.Errorf("got (%q, %v, %v), want (activity, false, true)", kind, plural, ok)
		}
	})
	t.Run("RegisterWorkflow", func(t *testing.T) {
		kind, plural, ok := goTemporalRegisterKind("RegisterWorkflow")
		if kind != "workflow" || plural || !ok {
			t.Errorf("got (%q, %v, %v), want (workflow, false, true)", kind, plural, ok)
		}
	})
	t.Run("RegisterActivities", func(t *testing.T) {
		kind, plural, ok := goTemporalRegisterKind("RegisterActivities")
		if kind != "activity" || !plural || !ok {
			t.Errorf("got (%q, %v, %v), want (activity, true, true)", kind, plural, ok)
		}
	})
	t.Run("RegisterSomething", func(t *testing.T) {
		_, _, ok := goTemporalRegisterKind("RegisterSomething")
		if ok {
			t.Error("expected false for unknown method")
		}
	})
}

func TestGoTemporal_DispatchKindFull(t *testing.T) {
	tests := []struct {
		recv, method, wantKind string
		wantLocal              bool
		wantOk                 bool
	}{
		{"workflow", "ExecuteActivity", "activity", false, true},
		{"workflow", "ExecuteLocalActivity", "activity", true, true},
		{"workflow", "ExecuteChildWorkflow", "child_workflow", false, true},
		{"workflow", "NewTimer", "timer", false, true},
		{"workflow", "Sleep", "sleep", false, true},
		{"workflow", "Go", "go", true, true},
		{"workflow", "NewSelector", "selector", false, true},
		{"workflow", "NewChannel", "channel", false, true},
		{"workflow", "RegisterActivity", "", false, false},
		{"worker", "RegisterWorkflow", "", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.recv+"."+tt.method, func(t *testing.T) {
			kind, local, ok := goTemporalDispatchKind(tt.recv, tt.method)
			if !tt.wantOk {
				if ok {
					t.Errorf("expected false, got kind=%q", kind)
				}
				return
			}
			if kind != tt.wantKind || !ok {
				t.Errorf("got (%q, _, %v), want (%q, _, true)", kind, ok, tt.wantKind)
			}
			if local != tt.wantLocal {
				t.Errorf("local=%v, want %v", local, tt.wantLocal)
			}
		})
	}
}

func TestGoTemporal_HandlerKindFull(t *testing.T) {
	tests := []struct {
		recv, method, wantKind string
		wantOk                 bool
	}{
		{"workflow", "SetQueryHandler", "query", true},
		{"workflow", "GetSignalChannel", "signal", true},
		{"workflow", "SetUpdateHandler", "update", true},
		{"workflow", "ExecuteActivity", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.recv+"."+tt.method, func(t *testing.T) {
			kind, ok := goTemporalHandlerKind(tt.recv, tt.method)
			if !tt.wantOk {
				if ok {
					t.Errorf("expected false, got kind=%q", kind)
				}
				return
			}
			if kind != tt.wantKind || !ok {
				t.Errorf("got (%q, _, %v), want (%q, _, true)", kind, ok, tt.wantKind)
			}
		})
	}
}

func TestGoTemporal_SignalQueryOutKind(t *testing.T) {
	tests := []struct {
		recv, method string
		wantKind     string
		wantNamePos  int
		wantOk       bool
	}{
		{"workflow", "SignalExternalWorkflow", "signal", 4, true},
		{"workflow", "SignalWorkflow", "signal", 4, true},
		{"workflow", "SignalChildWorkflow", "", 0, false},
		{"workflow", "ExecuteActivity", "", 0, false},
		{"", "SignalWorkflow", "signal", 4, true},
	}
	for _, tt := range tests {
		t.Run(tt.recv+"."+tt.method, func(t *testing.T) {
			kind, namePos, ok := goTemporalSignalQueryOutKind(tt.recv, tt.method)
			if !tt.wantOk {
				if ok {
					t.Errorf("expected false, got kind=%q", kind)
				}
				return
			}
			if kind != tt.wantKind || namePos != tt.wantNamePos || !ok {
				t.Errorf("got (%q, %d, %v), want (%q, %d, true)",
					kind, namePos, ok, tt.wantKind, tt.wantNamePos)
			}
		})
	}
}

func TestGoTemporal_StartKind(t *testing.T) {
	tests := []struct {
		method      string
		wantNamePos int
		wantOk      bool
	}{
		{"ExecuteWorkflow", 3, true},
		{"SignalWithStartWorkflow", 6, true},
		{"ExecuteChildWorkflow", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			namePos, ok := goTemporalStartKind(tt.method)
			if !tt.wantOk {
				if ok {
					t.Errorf("expected false")
				}
				return
			}
			if namePos != tt.wantNamePos || !ok {
				t.Errorf("got (%d, %v), want (%d, true)", namePos, ok, tt.wantNamePos)
			}
		})
	}
}

func parseGo(t *testing.T, src string) *tsitter.Node {
	t.Helper()
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	parser.SetLanguage(golang.GetLanguage())
	tree, err := parser.ParseCtx(t.Context(), nil, []byte(src))
	if err != nil {
		t.Fatal("parse:", err)
	}
	t.Cleanup(tree.Close)
	return tree.RootNode()
}

func exprInFunc(t *testing.T, expr string) (*tsitter.Node, []byte) {
	t.Helper()
	src := "package p\nfunc f() { x := " + expr + " }"
	root := parseGo(t, src)
	b := []byte(src)
	var target *tsitter.Node
	walkAST(root, func(n *tsitter.Node) bool {
		if n != nil && n.Type() == "short_var_declaration" {
			rhs := n.ChildByFieldName("right")
			if rhs != nil && rhs.NamedChildCount() == 1 {
				target = rhs.NamedChild(0)
				return false
			}
		}
		return true
	})
	if target == nil {
		t.Fatal("could not resolve expression node for:", expr)
	}
	return target, b
}

func callExprInFunc(t *testing.T, stmt string) (*tsitter.Node, []byte) {
	t.Helper()
	src := "package p\nfunc f() { " + stmt + " }"
	root := parseGo(t, src)
	b := []byte(src)
	var found *tsitter.Node
	walkAST(root, func(n *tsitter.Node) bool {
		if found != nil {
			return false
		}
		if n != nil && n.Type() == "call_expression" {
			found = n
			return false
		}
		return true
	})
	if found == nil {
		t.Fatal("could not locate call_expression in", stmt)
	}
	return found, b
}

func TestGoTemporal_NameFromExpr(t *testing.T) {
	tests := []struct {
		name, expr, want string
	}{
		{"string_literal", `"MyActivity"`, "MyActivity"},
		{"identifier_upper", `MyActivity`, "MyActivity"},
		{"selector_expression", `pkg.MyActivity`, "MyActivity"},
		{"call_expression", `someFunc()`, "someFunc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node, src := exprInFunc(t, tt.expr)
			got := goTemporalNameFromExpr(node, src)
			if got != tt.want {
				t.Errorf("goTemporalNameFromExpr(%q) = %q, want %q", tt.expr, got, tt.want)
			}
		})
	}
}

func TestGoTemporal_RegisterStructType(t *testing.T) {
	tests := []struct {
		name, stmt, want string
	}{
		{"unary_composite_literal", `RegisterActivities(&MyWorker{})`, "MyWorker"},
		{"parenthesized_unary_composite_literal", `RegisterActivities((&MyWorker{}))`, "MyWorker"},
		{"composite_literal_no_ptr", `RegisterActivities(MyWorker{})`, "MyWorker"},
		{"qualified_type", `RegisterActivities(&pkg.MyWorker{})`, "MyWorker"},
		{"generic_composite_literal", `RegisterActivities(&MyWorker[string]{})`, "MyWorker"},
		{"qualified_generic_composite_literal", `RegisterActivities(&pkg.MyWorker[string]{})`, "MyWorker"},
		{"missing_argument", `RegisterActivities()`, ""},
		{"literal_argument", `RegisterActivities("worker")`, ""},
		{"non_composite_literal", `RegisterActivities(ctx)`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node, src := callExprInFunc(t, tt.stmt)
			got := goTemporalRegisterStructType(node, src)
			if got != tt.want {
				t.Errorf("goTemporalRegisterStructType = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGoTemporal_RegisterNameOverride(t *testing.T) {
	tests := []struct {
		name, stmt, want string
	}{
		{"with_name", `RegisterActivityWithOptions(&a, RegisterActivityOptions{Name: "customAct"})`, "customAct"},
		{"pointer_raw_name", "RegisterActivityWithOptions(&a, &RegisterActivityOptions{Name: `customAct`})", "customAct"},
		{"no_name", `RegisterActivityWithOptions(&a, RegisterActivityOptions{})`, ""},
		{"missing_options", `RegisterActivityWithOptions(&a)`, ""},
		{"non_composite_options", `RegisterActivityWithOptions(&a, options)`, ""},
		{"other_key", `RegisterActivityWithOptions(&a, RegisterActivityOptions{TaskQueue: "queue"})`, ""},
		{"dynamic_name", `RegisterActivityWithOptions(&a, RegisterActivityOptions{Name: activityName})`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node, src := callExprInFunc(t, tt.stmt)
			got := goTemporalRegisterNameOverride(node, src)
			if got != tt.want {
				t.Errorf("goTemporalRegisterNameOverride = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestGoTemporalFuncReturnNameIgnoresNestedClosureReturns verifies nested literals do not make an outer helper ambiguous.
func TestGoTemporalFuncReturnNameIgnoresNestedClosureReturns(t *testing.T) {
	const source = `package sample
func activityName() string {
	nested := func() string { return "wrong" }
	_ = nested
	return "right"
}
func register() { RegisterActivity(activityName()) }`
	root := parseGo(t, source)
	bytes := []byte(source)
	call := goFindCallByName(root, bytes, "activityName")
	if call == nil {
		t.Fatal("missing activityName call")
	}
	literal, constant, ok := goTemporalFuncReturnName(call, call, bytes)
	if !ok || literal != "right" || constant != "" {
		t.Fatalf("Temporal helper return = (%q, %q, %t), want (right, empty, true)", literal, constant, ok)
	}
}

// goFindCallByName finds the first direct identifier call with a specified name.
func goFindCallByName(root *tsitter.Node, src []byte, name string) *tsitter.Node {
	var found *tsitter.Node
	walkAST(root, func(node *tsitter.Node) bool {
		if node == nil || node.Type() != "call_expression" {
			return true
		}
		function := node.ChildByFieldName("function")
		if function != nil && function.Type() == "identifier" && function.Content(src) == name {
			found = node
			return false
		}
		return true
	})
	return found
}

func TestGoTemporal_HandlerName(t *testing.T) {
	tests := []struct {
		name, stmt, want string
	}{
		{"query_handler", `workflow.SetQueryHandler(ctx, "myQuery", handler)`, "myQuery"},
		{"signal_channel", `workflow.GetSignalChannel(ctx, "sigCh")`, "sigCh"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fullSrc := "package p\nimport \"go.temporal.io/sdk/workflow\"\nfunc f(ctx interface{}) { " + tt.stmt + " }"
			root := parseGo(t, fullSrc)
			b := []byte(fullSrc)
			var callNode *tsitter.Node
			walkAST(root, func(n *tsitter.Node) bool {
				if n != nil && n.Type() == "call_expression" {
					callNode = n
					return false
				}
				return true
			})
			got := goTemporalHandlerName(callNode, b)
			if got != tt.want {
				t.Errorf("goTemporalHandlerName = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGoTemporal_DispatchArgExtract(t *testing.T) {
	tests := []struct {
		name, stmt, want string
	}{
		{"ExecuteActivity", `workflow.ExecuteActivity(ctx, "MyAct")`, "MyAct"},
		{"ExecuteChildWorkflow", `workflow.ExecuteChildWorkflow(ctx, "wf1")`, "wf1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fullSrc := "package p\nimport \"go.temporal.io/sdk/workflow\"\nfunc f(ctx interface{}) { " + tt.stmt + " }"
			root := parseGo(t, fullSrc)
			b := []byte(fullSrc)
			var callNode *tsitter.Node
			walkAST(root, func(n *tsitter.Node) bool {
				if n != nil && n.Type() == "call_expression" {
					callNode = n
					return false
				}
				return true
			})
			argNode := goTemporalDispatchArg(callNode)
			if argNode == nil {
				t.Error("goTemporalDispatchArg returned nil")
				return
			}
			got := goTemporalNameFromExpr(argNode, b)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
